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
	"sort"
	"sync"
)

type MemoryStore struct {
	mu sync.RWMutex
	m  map[string]Workspace
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{m: map[string]Workspace{}} }

func (s *MemoryStore) Create(_ context.Context, w Workspace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[w.ID] = w
	return nil
}

func (s *MemoryStore) Get(_ context.Context, id string) (Workspace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.m[id]
	if !ok {
		return Workspace{}, ErrNotFound
	}
	return w, nil
}

func (s *MemoryStore) Update(_ context.Context, w Workspace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[w.ID]; !ok {
		return ErrNotFound
	}
	s.m[w.ID] = w
	return nil
}

func (s *MemoryStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, id)
	return nil
}

func (s *MemoryStore) ListByOwner(_ context.Context, ownerID string) ([]Workspace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Workspace
	for _, w := range s.m {
		if w.OwnerID == ownerID {
			out = append(out, w)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *MemoryStore) List(_ context.Context) ([]Workspace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Workspace, 0, len(s.m))
	for _, w := range s.m {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
