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
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/platform/jsonfile"
)

type userRecord struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Role         Role      `json:"role"`
	PasswordHash string    `json:"passwordHash"`
	CreatedAt    time.Time `json:"createdAt"`
}

type FileStore struct {
	mu     sync.RWMutex
	path   string
	byID   map[string]User
	byName map[string]string
}

func NewFileStore(path string) (*FileStore, error) {
	s := &FileStore{path: path, byID: map[string]User{}, byName: map[string]string{}}
	var records []userRecord
	if err := jsonfile.Load(path, &records); err != nil {
		return nil, err
	}
	for _, r := range records {
		u := User{ID: r.ID, Username: r.Username, Role: r.Role, PasswordHash: r.PasswordHash, CreatedAt: r.CreatedAt}
		s.byID[u.ID] = u
		s.byName[strings.ToLower(u.Username)] = u.ID
	}
	return s, nil
}

func (s *FileStore) persistLocked() error {
	records := make([]userRecord, 0, len(s.byID))
	for _, u := range s.byID {
		records = append(records, userRecord{ID: u.ID, Username: u.Username, Role: u.Role, PasswordHash: u.PasswordHash, CreatedAt: u.CreatedAt})
	}
	sort.Slice(records, func(i, j int) bool { return records[i].CreatedAt.Before(records[j].CreatedAt) })
	return jsonfile.Save(s.path, records)
}

func (s *FileStore) Create(_ context.Context, u User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(u.Username)
	if _, ok := s.byName[key]; ok {
		return ErrUserExists
	}
	s.byID[u.ID] = u
	s.byName[key] = u.ID
	if err := s.persistLocked(); err != nil {
		delete(s.byID, u.ID)
		delete(s.byName, key)
		return err
	}
	return nil
}

func (s *FileStore) ByUsername(_ context.Context, name string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.byName[strings.ToLower(name)]
	if !ok {
		return User{}, ErrNotFound
	}
	return s.byID[id], nil
}

func (s *FileStore) ByID(_ context.Context, id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (s *FileStore) Update(_ context.Context, u User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.byID[u.ID]
	if !ok {
		return ErrNotFound
	}
	s.byID[u.ID] = u
	if err := s.persistLocked(); err != nil {
		s.byID[u.ID] = old
		return err
	}
	return nil
}
