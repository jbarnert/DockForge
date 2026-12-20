// Copyright 2026 The DockForge Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

package workspace

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/agentapi"
	"github.com/jbarnert/DockForge/backend/internal/catalog"
	"github.com/jbarnert/DockForge/backend/internal/node"
	"github.com/jbarnert/DockForge/backend/internal/quota"
	"github.com/jbarnert/DockForge/backend/internal/remote"
)

type fakeNode struct {
	infos      map[string]agentapi.WorkspaceInfo
	inspectErr error
}

func (f *fakeNode) Create(context.Context, agentapi.CreateRequest) (agentapi.WorkspaceInfo, error) {
	return agentapi.WorkspaceInfo{}, nil
}
func (f *fakeNode) Start(context.Context, string) error        { return nil }
func (f *fakeNode) Stop(context.Context, string) error         { return nil }
func (f *fakeNode) Delete(context.Context, string, bool) error { return nil }
func (f *fakeNode) ProxyHandler(string) http.Handler           { return http.NotFoundHandler() }
func (f *fakeNode) Inspect(_ context.Context, id string) (agentapi.WorkspaceInfo, error) {
	if f.inspectErr != nil {
		return agentapi.WorkspaceInfo{}, f.inspectErr
	}
	if info, ok := f.infos[id]; ok {
		return info, nil
	}
	return agentapi.WorkspaceInfo{WorkspaceID: id, State: "missing"}, nil
}
func (f *fakeNode) List(context.Context) ([]agentapi.WorkspaceInfo, error) {
	if f.inspectErr != nil {
		return nil, f.inspectErr
	}
	var out []agentapi.WorkspaceInfo
	for _, info := range f.infos {
		out = append(out, info)
	}
	return out, nil
}

func newTestService(store Store, fake *fakeNode) *Service {
	nodes := node.NewRegistry()
	nodes.Add("node-1", fake)
	q := quota.NewService(quota.Limits{CPUMilli: 4000, MemoryMiB: 8192, DiskGiB: 50})
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewService(store, catalog.NewService(nil), q, nodes, remote.NewProviders(remote.KasmVNC{}), log)
}

func seed(t *testing.T, store Store, id, owner string, status Status, res quota.Resources) {
	t.Helper()
	now := time.Now().UTC()
	w := Workspace{ID: id, OwnerID: owner, Name: id, ImageID: "ubuntu-xfce", NodeID: "node-1", Resources: res, Status: status, CreatedAt: now, UpdatedAt: now}
	if err := store.Create(context.Background(), w); err != nil {
		t.Fatal(err)
	}
}

func statusOf(t *testing.T, store Store, id string) Workspace {
	t.Helper()
	w, err := store.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

var small = quota.Resources{CPUMilli: 1000, MemoryMiB: 1024, DiskGiB: 10}

func TestReconcileCorrectsStateAfterRestart(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	seed(t, store, "ws_running", "u1", StatusStopped, small)
	seed(t, store, "ws_stopped", "u1", StatusRunning, small)
	seed(t, store, "ws_creating", "u1", StatusCreating, small)
	seed(t, store, "ws_gone", "u1", StatusRunning, small)
	fake := &fakeNode{infos: map[string]agentapi.WorkspaceInfo{
		"ws_running":  {WorkspaceID: "ws_running", State: "running"},
		"ws_stopped":  {WorkspaceID: "ws_stopped", State: "stopped"},
		"ws_creating": {WorkspaceID: "ws_creating", State: "stopped"},
	}}
	svc := newTestService(store, fake)

	if err := svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	cases := map[string]Status{
		"ws_running":  StatusRunning,
		"ws_stopped":  StatusStopped,
		"ws_creating": StatusStopped,
		"ws_gone":     StatusError,
	}
	for id, want := range cases {
		if got := statusOf(t, store, id).Status; got != want {
			t.Errorf("%s: status %s, want %s", id, got, want)
		}
	}
	if msg := statusOf(t, store, "ws_gone").StatusMessage; msg == "" {
		t.Error("missing container must carry a status message")
	}

	_, usage, err := svc.Quota(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if usage.CPUMilli != 1000 || usage.MemoryMiB != 1024 || usage.DiskGiB != 40 {
		t.Fatalf("usage after reconcile: %+v", usage)
	}
}

func TestReconcileFinishesInterruptedDelete(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	seed(t, store, "ws_deleting", "u1", StatusDeleting, small)
	svc := newTestService(store, &fakeNode{})

	if err := svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, "ws_deleting"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("workspace must be removed, got %v", err)
	}
}

func TestReconcileKeepsStateWhenNodeIsUnreachable(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	seed(t, store, "ws_a", "u1", StatusRunning, small)
	svc := newTestService(store, &fakeNode{inspectErr: errors.New("connection refused")})

	if err := svc.Reconcile(ctx); err == nil {
		t.Fatal("expected an error for an unreachable node")
	}
	if got := statusOf(t, store, "ws_a").Status; got != StatusRunning {
		t.Fatalf("status changed to %s although the node was unreachable", got)
	}
}

func TestReconcileKeepsOriginalErrorMessage(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	seed(t, store, "ws_a", "u1", StatusError, small)
	w := statusOf(t, store, "ws_a")
	w.StatusMessage = "creating the container failed"
	if err := store.Update(ctx, w); err != nil {
		t.Fatal(err)
	}
	svc := newTestService(store, &fakeNode{})

	if err := svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if got := statusOf(t, store, "ws_a").StatusMessage; got != "creating the container failed" {
		t.Fatalf("message overwritten: %q", got)
	}
}

func TestOrphansAreListed(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	seed(t, store, "ws_known", "u1", StatusRunning, small)
	fake := &fakeNode{infos: map[string]agentapi.WorkspaceInfo{
		"ws_known":  {WorkspaceID: "ws_known", State: "running", OwnerID: "u1"},
		"ws_orphan": {WorkspaceID: "ws_orphan", State: "running", OwnerID: "u_gone"},
	}}
	svc := newTestService(store, fake)

	orphans, err := svc.Orphans(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(orphans) != 1 || orphans[0].WorkspaceID != "ws_orphan" || orphans[0].OwnerID != "u_gone" || orphans[0].NodeID != "node-1" {
		t.Fatalf("unexpected orphans: %+v", orphans)
	}
}

func TestWorkspacesSurviveRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "workspaces.json")
	fake := &fakeNode{infos: map[string]agentapi.WorkspaceInfo{
		"ws_a": {WorkspaceID: "ws_a", State: "running"},
	}}

	first, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	seed(t, first, "ws_a", "u1", StatusRunning, small)
	seed(t, first, "ws_b", "u1", StatusStopped, small)

	second, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := newTestService(second, fake)
	items, err := svc.List(ctx, "u1")
	if err != nil || len(items) != 2 {
		t.Fatalf("workspaces lost after restart: %v, %d items", err, len(items))
	}
	_, usage, err := svc.Quota(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if usage.CPUMilli != 1000 || usage.DiskGiB != 20 {
		t.Fatalf("quota usage after restart: %+v", usage)
	}

	if err := second.Delete(ctx, "ws_b"); err != nil {
		t.Fatal(err)
	}
	third, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := third.Get(ctx, "ws_b"); !errors.Is(err, ErrNotFound) {
		t.Fatal("deleted workspace reappeared after restart")
	}
}
