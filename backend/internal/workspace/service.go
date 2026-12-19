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
	"fmt"
	"log/slog"
	"regexp"
	"sync"
	"time"

	"github.com/dockforge/dockforge/backend/internal/agentapi"
	"github.com/dockforge/dockforge/backend/internal/catalog"
	"github.com/dockforge/dockforge/backend/internal/node"
	"github.com/dockforge/dockforge/backend/internal/platform/ids"
	"github.com/dockforge/dockforge/backend/internal/quota"
	"github.com/dockforge/dockforge/backend/internal/remote"
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _.-]{0,62}$`)

type CreateRequest struct {
	Name      string          `json:"name"`
	ImageID   string          `json:"imageId"`
	Resources quota.Resources `json:"resources"`
	Start     bool            `json:"start"`
}

type Service struct {
	store     Store
	catalog   *catalog.Service
	quota     *quota.Service
	nodes     *node.Registry
	providers *remote.Providers
	log       *slog.Logger
	locks     sync.Map
}

func NewService(store Store, cat *catalog.Service, q *quota.Service, nodes *node.Registry, providers *remote.Providers, log *slog.Logger) *Service {
	return &Service{store: store, catalog: cat, quota: q, nodes: nodes, providers: providers, log: log}
}

// lock serializes quota-relevant operations per user
func (s *Service) lock(ownerID string) func() {
	v, _ := s.locks.LoadOrStore(ownerID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func entries(ws []Workspace) []quota.Entry {
	out := make([]quota.Entry, 0, len(ws))
	for _, w := range ws {
		out = append(out, quota.Entry{Resources: w.Resources, HoldsCompute: w.HoldsCompute()})
	}
	return out
}

func (s *Service) List(ctx context.Context, ownerID string) ([]Workspace, error) {
	return s.store.ListByOwner(ctx, ownerID)
}

func (s *Service) Get(ctx context.Context, ownerID, id string) (Workspace, error) {
	w, err := s.store.Get(ctx, id)
	if err != nil || w.OwnerID != ownerID {
		return Workspace{}, ErrNotFound
	}
	return w, nil
}

func (s *Service) Quota(ctx context.Context, ownerID string) (limits, usage quota.Resources, err error) {
	ws, err := s.store.ListByOwner(ctx, ownerID)
	if err != nil {
		return limits, usage, err
	}
	return s.quota.LimitsFor(ownerID), quota.Compute(entries(ws)), nil
}

func (s *Service) Create(ctx context.Context, ownerID string, req CreateRequest) (Workspace, error) {
	unlock := s.lock(ownerID)
	defer unlock()

	if !nameRe.MatchString(req.Name) {
		return Workspace{}, fmt.Errorf("%w: invalid name", ErrInvalid)
	}
	img, ok := s.catalog.Get(req.ImageID)
	if !ok {
		return Workspace{}, fmt.Errorf("%w: unknown image", ErrInvalid)
	}
	res := req.Resources
	if res.IsZero() {
		res = img.Defaults
	}
	if !res.Valid() {
		return Workspace{}, fmt.Errorf("%w: resources must be positive", ErrInvalid)
	}
	provider, ok := s.providers.Get(img.RemoteProvider)
	if !ok {
		return Workspace{}, fmt.Errorf("%w: image has no remote provider", ErrInvalid)
	}

	existing, err := s.store.ListByOwner(ctx, ownerID)
	if err != nil {
		return Workspace{}, err
	}
	if err := quota.CheckCreate(s.quota.LimitsFor(ownerID), entries(existing), res, req.Start); err != nil {
		return Workspace{}, err
	}

	nodeID, client, err := s.nodes.Pick()
	if err != nil {
		return Workspace{}, err
	}

	now := time.Now().UTC()
	w := Workspace{
		ID: ids.New("ws"), OwnerID: ownerID, Name: req.Name, ImageID: img.ID, NodeID: nodeID,
		Resources: res, Status: StatusCreating, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.store.Create(ctx, w); err != nil {
		return Workspace{}, err
	}

	_, err = client.Create(ctx, agentapi.CreateRequest{
		WorkspaceID: w.ID, OwnerID: ownerID, Name: w.Name, Image: img.Ref,
		CPUMilli: res.CPUMilli, MemoryMiB: res.MemoryMiB, DiskGiB: res.DiskGiB,
		RemotePort: provider.Port(), Env: provider.Env(),
	})
	if err != nil {
		s.log.Error("agent create failed", "workspace", w.ID, "err", err)
		return s.fail(ctx, w, "creating the container failed"), nil
	}
	w.Status = StatusStopped
	_ = s.store.Update(ctx, w)

	if req.Start {
		return s.startLocked(ctx, w, client)
	}
	return w, nil
}

func (s *Service) Start(ctx context.Context, ownerID, id string) (Workspace, error) {
	unlock := s.lock(ownerID)
	defer unlock()

	w, err := s.Get(ctx, ownerID, id)
	if err != nil {
		return w, err
	}
	if w.Status == StatusRunning {
		return w, nil
	}
	if w.Status != StatusStopped && w.Status != StatusError {
		return w, ErrConflict
	}
	existing, err := s.store.ListByOwner(ctx, ownerID)
	if err != nil {
		return w, err
	}
	if err := quota.CheckStart(s.quota.LimitsFor(ownerID), entries(existing), w.Resources); err != nil {
		return w, err
	}
	client, ok := s.nodes.Get(w.NodeID)
	if !ok {
		return w, node.ErrNoNodes
	}
	return s.startLocked(ctx, w, client)
}

func (s *Service) startLocked(ctx context.Context, w Workspace, client node.Client) (Workspace, error) {
	w.Status, w.StatusMessage, w.UpdatedAt = StatusStarting, "", time.Now().UTC()
	_ = s.store.Update(ctx, w)
	if err := client.Start(ctx, w.ID); err != nil {
		s.log.Error("agent start failed", "workspace", w.ID, "err", err)
		return s.fail(ctx, w, "starting the container failed"), nil
	}
	w.Status, w.UpdatedAt = StatusRunning, time.Now().UTC()
	_ = s.store.Update(ctx, w)
	return w, nil
}

func (s *Service) Stop(ctx context.Context, ownerID, id string) (Workspace, error) {
	unlock := s.lock(ownerID)
	defer unlock()

	w, err := s.Get(ctx, ownerID, id)
	if err != nil {
		return w, err
	}
	if w.Status == StatusStopped {
		return w, nil
	}
	if w.Status != StatusRunning && w.Status != StatusError {
		return w, ErrConflict
	}
	client, ok := s.nodes.Get(w.NodeID)
	if !ok {
		return w, node.ErrNoNodes
	}
	w.Status, w.UpdatedAt = StatusStopping, time.Now().UTC()
	_ = s.store.Update(ctx, w)
	if err := client.Stop(ctx, w.ID); err != nil {
		s.log.Error("agent stop failed", "workspace", w.ID, "err", err)
		return s.fail(ctx, w, "stopping the container failed"), nil
	}
	w.Status, w.UpdatedAt = StatusStopped, time.Now().UTC()
	_ = s.store.Update(ctx, w)
	return w, nil
}

func (s *Service) Delete(ctx context.Context, ownerID, id string, purge bool) error {
	unlock := s.lock(ownerID)
	defer unlock()

	w, err := s.Get(ctx, ownerID, id)
	if err != nil {
		return err
	}
	client, ok := s.nodes.Get(w.NodeID)
	if !ok {
		return node.ErrNoNodes
	}
	w.Status, w.UpdatedAt = StatusDeleting, time.Now().UTC()
	_ = s.store.Update(ctx, w)
	if err := client.Delete(ctx, w.ID, purge); err != nil {
		s.log.Error("agent delete failed", "workspace", w.ID, "err", err)
		s.fail(ctx, w, "deleting the container failed")
		return fmt.Errorf("delete workspace: %w", err)
	}
	return s.store.Delete(ctx, w.ID)
}

func (s *Service) fail(ctx context.Context, w Workspace, msg string) Workspace {
	w.Status, w.StatusMessage, w.UpdatedAt = StatusError, msg, time.Now().UTC()
	_ = s.store.Update(ctx, w)
	return w
}
