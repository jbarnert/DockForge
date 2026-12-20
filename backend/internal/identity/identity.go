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
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/platform/auth"
	"github.com/jbarnert/DockForge/backend/internal/platform/ids"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

var (
	ErrInvalidCredentials = errors.New("identity: invalid credentials")
	ErrUserExists         = errors.New("identity: user already exists")
	ErrNotFound           = errors.New("identity: user not found")
	ErrInvalidInput       = errors.New("identity: invalid input")
)

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Role         Role      `json:"role"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Principal struct {
	ID       string
	Username string
	Role     Role
}

type Store interface {
	Create(ctx context.Context, u User) error
	ByUsername(ctx context.Context, username string) (User, error)
	ByID(ctx context.Context, id string) (User, error)
	Update(ctx context.Context, u User) error
}

type Service struct {
	store  Store
	signer *auth.Signer
	ttl    time.Duration
}

func NewService(store Store, signer *auth.Signer, sessionTTL time.Duration) *Service {
	return &Service{store: store, signer: signer, ttl: sessionTTL}
}

func (s *Service) CreateUser(ctx context.Context, username, password string, role Role) (User, error) {
	username = strings.TrimSpace(username)
	if len(username) < 3 || len(username) > 32 || len(password) < 10 {
		return User{}, fmt.Errorf("%w: username 3-32 chars, password min 10 chars", ErrInvalidInput)
	}
	if role != RoleAdmin && role != RoleUser {
		return User{}, fmt.Errorf("%w: unknown role", ErrInvalidInput)
	}
	u := User{ID: ids.New("usr"), Username: username, Role: role, PasswordHash: hashPassword(password), CreatedAt: time.Now().UTC()}
	if err := s.store.Create(ctx, u); err != nil {
		return User{}, err
	}
	return u, nil
}

func (s *Service) EnsureAdmin(ctx context.Context, username, password string) error {
	u, err := s.store.ByUsername(ctx, username)
	if errors.Is(err, ErrNotFound) {
		_, err = s.CreateUser(ctx, username, password, RoleAdmin)
		return err
	}
	if err != nil {
		return err
	}
	if len(password) < 10 {
		return fmt.Errorf("%w: password min 10 chars", ErrInvalidInput)
	}
	changed := false
	if u.Role != RoleAdmin {
		u.Role = RoleAdmin
		changed = true
	}
	if !verifyPassword(password, u.PasswordHash) {
		u.PasswordHash = hashPassword(password)
		changed = true
	}
	if !changed {
		return nil
	}
	return s.store.Update(ctx, u)
}

func (s *Service) Login(ctx context.Context, username, password string) (string, User, error) {
	u, err := s.store.ByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		verifyPassword(password, dummyHash)
		return "", User{}, ErrInvalidCredentials
	}
	if !verifyPassword(password, u.PasswordHash) {
		return "", User{}, ErrInvalidCredentials
	}
	tok := s.signer.Sign(auth.Claims{Subject: u.ID, Scope: auth.ScopeSession, Expires: time.Now().Add(s.ttl).Unix()})
	return tok, u, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	c, err := s.signer.Verify(token, auth.ScopeSession, time.Now())
	if err != nil {
		return Principal{}, err
	}
	u, err := s.store.ByID(ctx, c.Subject)
	if err != nil {
		return Principal{}, err
	}
	return Principal{ID: u.ID, Username: u.Username, Role: u.Role}, nil
}

const (
	pbkdf2Iterations = 600000
	pbkdf2KeyLen     = 32
	hashScheme       = "pbkdf2-sha256"
)

var dummyHash = hashPassword("dockforge-dummy-password")

func derive(pw string, salt []byte, iter, keyLen int) []byte {
	key, err := pbkdf2.Key(sha256.New, pw, salt, iter, keyLen)
	if err != nil {
		panic(err)
	}
	return key
}

func hashPassword(pw string) string {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		panic(err)
	}
	h := derive(pw, salt, pbkdf2Iterations, pbkdf2KeyLen)
	return fmt.Sprintf("%s$%d$%s$%s", hashScheme, pbkdf2Iterations,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(h))
}

func verifyPassword(pw, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != hashScheme {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 1 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[2])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil {
		return false
	}
	return subtle.ConstantTimeCompare(derive(pw, salt, iter, len(want)), want) == 1
}

type MemoryStore struct {
	mu    sync.RWMutex
	byID  map[string]User
	byNam map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{byID: map[string]User{}, byNam: map[string]string{}}
}

func (m *MemoryStore) Create(_ context.Context, u User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := strings.ToLower(u.Username)
	if _, ok := m.byNam[key]; ok {
		return ErrUserExists
	}
	m.byID[u.ID] = u
	m.byNam[key] = u.ID
	return nil
}

func (m *MemoryStore) ByUsername(_ context.Context, name string) (User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.byNam[strings.ToLower(name)]
	if !ok {
		return User{}, ErrNotFound
	}
	return m.byID[id], nil
}

func (m *MemoryStore) ByID(_ context.Context, id string) (User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (m *MemoryStore) Update(_ context.Context, u User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byID[u.ID]; !ok {
		return ErrNotFound
	}
	m.byID[u.ID] = u
	return nil
}
