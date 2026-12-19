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

package access

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/dockforge/dockforge/backend/internal/catalog"
	"github.com/dockforge/dockforge/backend/internal/node"
	"github.com/dockforge/dockforge/backend/internal/platform/auth"
	"github.com/dockforge/dockforge/backend/internal/platform/httpx"
	"github.com/dockforge/dockforge/backend/internal/remote"
	"github.com/dockforge/dockforge/backend/internal/workspace"
)

var ErrNotRunning = errors.New("access: workspace is not running")

type Connection struct {
	URL       string    `json:"url"`
	Provider  string    `json:"provider"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Service struct {
	signer     *auth.Signer
	ttl        time.Duration
	workspaces *workspace.Service
	catalog    *catalog.Service
	providers  *remote.Providers
	nodes      *node.Registry
}

func NewService(signer *auth.Signer, ttl time.Duration, ws *workspace.Service, cat *catalog.Service, p *remote.Providers, nodes *node.Registry) *Service {
	return &Service{signer: signer, ttl: ttl, workspaces: ws, catalog: cat, providers: p, nodes: nodes}
}

func (s *Service) Connect(ctx context.Context, ownerID, workspaceID string) (Connection, error) {
	w, err := s.workspaces.Get(ctx, ownerID, workspaceID)
	if err != nil {
		return Connection{}, err
	}
	if w.Status != workspace.StatusRunning {
		return Connection{}, ErrNotRunning
	}
	img, ok := s.catalog.Get(w.ImageID)
	if !ok {
		return Connection{}, workspace.ErrInvalid
	}
	p, ok := s.providers.Get(img.RemoteProvider)
	if !ok {
		return Connection{}, workspace.ErrInvalid
	}
	exp := time.Now().Add(s.ttl)
	tok := s.signer.Sign(auth.Claims{Subject: ownerID, Scope: auth.ScopeRemote, Resource: w.ID, Expires: exp.Unix()})
	return Connection{URL: p.ConnectPath(tok), Provider: p.Name(), ExpiresAt: exp}, nil
}

func (s *Service) Register(mux *http.ServeMux, authed httpx.Middleware, principal func(context.Context) (string, bool)) {
	mux.Handle("POST /api/v1/workspaces/{id}/connect", httpx.Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		owner, _ := principal(r.Context())
		conn, err := s.Connect(r.Context(), owner, r.PathValue("id"))
		switch {
		case errors.Is(err, workspace.ErrNotFound):
			httpx.Error(w, http.StatusNotFound, "not_found", "workspace not found")
		case errors.Is(err, ErrNotRunning):
			httpx.Error(w, http.StatusConflict, "not_running", "workspace is not running")
		case err != nil:
			httpx.Error(w, http.StatusInternalServerError, "internal", "internal error")
		default:
			httpx.JSON(w, http.StatusOK, conn)
		}
	}), authed))

	mux.HandleFunc("/remote/{token}/{rest...}", s.gateway)
}

func (s *Service) gateway(w http.ResponseWriter, r *http.Request) {
	c, err := s.signer.Verify(r.PathValue("token"), auth.ScopeRemote, time.Now())
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "invalid or expired access token")
		return
	}
	ws, err := s.workspaces.Get(r.Context(), c.Subject, c.Resource)
	if err != nil || ws.Status != workspace.StatusRunning {
		httpx.Error(w, http.StatusNotFound, "not_found", "workspace not available")
		return
	}
	client, ok := s.nodes.Get(ws.NodeID)
	if !ok {
		httpx.Error(w, http.StatusBadGateway, "node_unavailable", "node unavailable")
		return
	}
	r2 := r.Clone(r.Context())
	r2.URL.Path = "/" + r.PathValue("rest")
	r2.URL.RawPath = ""
	client.ProxyHandler(ws.ID).ServeHTTP(w, r2)
}
