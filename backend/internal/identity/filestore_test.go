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

package identity

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/platform/auth"
)

func newService(t *testing.T, path string) *Service {
	t.Helper()
	store, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	return NewService(store, auth.NewSigner([]byte("0123456789abcdef0123456789abcdef")), time.Hour)
}

func TestUsersSurviveRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "users.json")

	first := newService(t, path)
	created, err := first.CreateUser(ctx, "alice", "a-long-password", RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := first.Login(ctx, "alice", "a-long-password")
	if err != nil {
		t.Fatal(err)
	}

	second := newService(t, path)
	p, err := second.Authenticate(ctx, token)
	if err != nil || p.ID != created.ID {
		t.Fatalf("session did not survive restart: %v", err)
	}
	if _, _, err := second.Login(ctx, "alice", "a-long-password"); err != nil {
		t.Fatalf("login after restart failed: %v", err)
	}
	if _, _, err := second.Login(ctx, "alice", "wrong-password"); err == nil {
		t.Fatal("wrong password accepted")
	}
}

func TestEnsureAdmin(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "users.json")

	svc := newService(t, path)
	if err := svc.EnsureAdmin(ctx, "admin", "first-password-1"); err != nil {
		t.Fatal(err)
	}
	_, u, err := svc.Login(ctx, "admin", "first-password-1")
	if err != nil || u.Role != RoleAdmin {
		t.Fatalf("admin login failed: %v", err)
	}

	again := newService(t, path)
	if err := again.EnsureAdmin(ctx, "admin", "first-password-1"); err != nil {
		t.Fatal(err)
	}
	_, same, err := again.Login(ctx, "admin", "first-password-1")
	if err != nil || same.ID != u.ID {
		t.Fatal("admin id must stay stable across restarts")
	}

	if err := again.EnsureAdmin(ctx, "admin", "second-password-2"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := again.Login(ctx, "admin", "first-password-1"); err == nil {
		t.Fatal("old password must stop working")
	}
	if _, _, err := again.Login(ctx, "admin", "second-password-2"); err != nil {
		t.Fatalf("new password rejected: %v", err)
	}
}

func TestEnsureAdminRejectsShortPassword(t *testing.T) {
	svc := newService(t, filepath.Join(t.TempDir(), "users.json"))
	if err := svc.EnsureAdmin(context.Background(), "admin", "short"); err == nil {
		t.Fatal("short password accepted")
	}
}
