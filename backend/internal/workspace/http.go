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
	"errors"
	"net/http"

	"github.com/jbarnert/DockForge/backend/internal/catalog"
	"github.com/jbarnert/DockForge/backend/internal/node"
	"github.com/jbarnert/DockForge/backend/internal/platform/httpx"
	"github.com/jbarnert/DockForge/backend/internal/quota"
)

type Handler struct {
	svc       *Service
	catalog   *catalog.Service
	principal func(*http.Request) (string, bool)
}

func NewHandler(svc *Service, cat *catalog.Service, principal func(*http.Request) (string, bool)) *Handler {
	return &Handler{svc: svc, catalog: cat, principal: principal}
}

func (h *Handler) Register(mux *http.ServeMux, authed, admin httpx.Middleware) {
	route := func(pattern string, fn http.HandlerFunc) {
		mux.Handle(pattern, httpx.Chain(fn, authed))
	}
	route("GET /api/v1/catalog", h.listCatalog)
	route("GET /api/v1/me/quota", h.getQuota)
	route("GET /api/v1/workspaces", h.list)
	route("POST /api/v1/workspaces", h.create)
	route("GET /api/v1/workspaces/{id}", h.get)
	route("POST /api/v1/workspaces/{id}/start", h.start)
	route("POST /api/v1/workspaces/{id}/stop", h.stop)
	route("DELETE /api/v1/workspaces/{id}", h.delete)
	mux.Handle("GET /api/v1/admin/orphans", httpx.Chain(http.HandlerFunc(h.orphans), authed, admin))
}

func (h *Handler) listCatalog(w http.ResponseWriter, _ *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{"items": h.catalog.List()})
}

func (h *Handler) getQuota(w http.ResponseWriter, r *http.Request) {
	owner, _ := h.principal(r)
	limits, usage, err := h.svc.Quota(r.Context(), owner)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"limits": limits, "usage": usage})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	owner, _ := h.principal(r)
	items, err := h.svc.List(r.Context(), owner)
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []Workspace{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	owner, _ := h.principal(r)
	var req CreateRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	ws, err := h.svc.Create(r.Context(), owner, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, ws)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	owner, _ := h.principal(r)
	ws, err := h.svc.Get(r.Context(), owner, r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ws)
}

func (h *Handler) start(w http.ResponseWriter, r *http.Request) {
	owner, _ := h.principal(r)
	ws, err := h.svc.Start(r.Context(), owner, r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ws)
}

func (h *Handler) stop(w http.ResponseWriter, r *http.Request) {
	owner, _ := h.principal(r)
	ws, err := h.svc.Stop(r.Context(), owner, r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, ws)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	owner, _ := h.principal(r)
	purge := r.URL.Query().Get("purge") == "true"
	if err := h.svc.Delete(r.Context(), owner, r.PathValue("id"), purge); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) orphans(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.Orphans(r.Context())
	if err != nil && len(items) == 0 {
		httpx.Error(w, http.StatusBadGateway, "node_unavailable", "could not list containers on all nodes")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func writeErr(w http.ResponseWriter, err error) {
	var exceeded *quota.ExceededError
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", "workspace not found")
	case errors.Is(err, ErrInvalid):
		httpx.Error(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ErrConflict):
		httpx.Error(w, http.StatusConflict, "conflict", "operation not allowed in current state")
	case errors.As(err, &exceeded):
		httpx.Error(w, http.StatusUnprocessableEntity, "quota_exceeded", exceeded.Error())
	case errors.Is(err, node.ErrNoNodes):
		httpx.Error(w, http.StatusServiceUnavailable, "no_nodes", "no node available")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal", "internal error")
	}
}
