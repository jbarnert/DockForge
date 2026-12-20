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

	"github.com/jbarnert/DockForge/backend/internal/platform/jsonfile"
)

type FileStore struct {
	mu   sync.RWMutex
	path string
	m    map[string]Workspace
}

func NewFileStore(path string) (*FileStore, error) {
	s := &FileStore{path: path, m: map[string]Workspace{}}
	var items []Workspace
	if err := jsonfile.Load(path, &items); err != nil {
		return nil, err
	}
	for _, w := range items {
		s.m[w.ID] = w
	}
	return s, nil
}

func (s *FileStore) persistLocked() error {
	items := make([]Workspace, 0, len(s.m))
	for _, w := range s.m {
		items = append(items, w)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return jsonfile.Save(s.path, items)
}

func (s *FileStore) Create(_ context.Context, w Workspace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[w.ID] = w
	if err := s.persistLocked(); err != nil {
		delete(s.m, w.ID)
		return err
	}
	return nil
}

func (s *FileStore) Get(_ context.Context, id string) (Workspace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.m[id]
	if !ok {
		return Workspace{}, ErrNotFound
	}
	return w, nil
}

func (s *FileStore) Update(_ context.Context, w Workspace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.m[w.ID]
	if !ok {
		return ErrNotFound
	}
	s.m[w.ID] = w
	if err := s.persistLocked(); err != nil {
		s.m[w.ID] = old
		return err
	}
	return nil
}

func (s *FileStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.m[id]
	if !ok {
		return nil
	}
	delete(s.m, id)
	if err := s.persistLocked(); err != nil {
		s.m[id] = old
		return err
	}
	return nil
}

func (s *FileStore) List(_ context.Context) ([]Workspace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Workspace, 0, len(s.m))
	for _, w := range s.m {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *FileStore) ListByOwner(_ context.Context, ownerID string) ([]Workspace, error) {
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
