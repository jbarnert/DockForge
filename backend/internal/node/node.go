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

package node

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/jbarnert/DockForge/backend/internal/agentapi"
)

var ErrNoNodes = errors.New("node: no nodes available")

type Client interface {
	Create(ctx context.Context, req agentapi.CreateRequest) (agentapi.WorkspaceInfo, error)
	Start(ctx context.Context, workspaceID string) error
	Stop(ctx context.Context, workspaceID string) error
	Delete(ctx context.Context, workspaceID string, purge bool) error
	Inspect(ctx context.Context, workspaceID string) (agentapi.WorkspaceInfo, error)
	List(ctx context.Context) ([]agentapi.WorkspaceInfo, error)
	ProxyHandler(workspaceID string) http.Handler
}

type Registry struct {
	mu    sync.RWMutex
	order []string
	byID  map[string]Client
}

func NewRegistry() *Registry { return &Registry{byID: map[string]Client{}} }

func (r *Registry) Add(id string, c Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byID[id]; !ok {
		r.order = append(r.order, id)
	}
	r.byID[id] = c
}

func (r *Registry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]string(nil), r.order...)
}

func (r *Registry) Get(id string) (Client, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.byID[id]
	return c, ok
}

func (r *Registry) Pick() (string, Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.order) == 0 {
		return "", nil, ErrNoNodes
	}
	id := r.order[0]
	return id, r.byID[id], nil
}
