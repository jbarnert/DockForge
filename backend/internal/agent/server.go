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

package agent

import (
	"crypto/subtle"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"

	"github.com/jbarnert/DockForge/backend/internal/agent/runtime"
	"github.com/jbarnert/DockForge/backend/internal/agentapi"
	"github.com/jbarnert/DockForge/backend/internal/platform/httpx"
)

type Server struct {
	rt    runtime.Runtime
	token string
	log   *slog.Logger
}

func NewServer(rt runtime.Runtime, token string, log *slog.Logger) *Server {
	return &Server{rt: rt, token: token, log: log}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/workspaces", s.list)
	mux.HandleFunc("POST /v1/workspaces", s.create)
	mux.HandleFunc("GET /v1/workspaces/{id}", s.inspect)
	mux.HandleFunc("POST /v1/workspaces/{id}/start", s.start)
	mux.HandleFunc("POST /v1/workspaces/{id}/stop", s.stop)
	mux.HandleFunc("DELETE /v1/workspaces/{id}", s.remove)
	mux.HandleFunc("/v1/workspaces/{id}/proxy/{rest...}", s.proxy)
	return httpx.Chain(mux, httpx.Logging(s.log), s.requireToken)
}

func (s *Server) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
			httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "invalid agent token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var req agentapi.CreateRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	info, err := s.rt.Create(r.Context(), req)
	if err != nil {
		s.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, info)
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	items, err := s.rt.List(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if items == nil {
		items = []agentapi.WorkspaceInfo{}
	}
	httpx.JSON(w, http.StatusOK, agentapi.ListResponse{Items: items})
}

func (s *Server) inspect(w http.ResponseWriter, r *http.Request) {
	info, err := s.rt.Inspect(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, info)
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	if err := s.rt.Start(r.Context(), r.PathValue("id")); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) stop(w http.ResponseWriter, r *http.Request) {
	if err := s.rt.Stop(r.Context(), r.PathValue("id")); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	purge := r.URL.Query().Get("purge") == "true"
	if err := s.rt.Remove(r.Context(), r.PathValue("id"), purge); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) proxy(w http.ResponseWriter, r *http.Request) {
	info, err := s.rt.Inspect(r.Context(), r.PathValue("id"))
	if err != nil || info.State != "running" || info.IP == "" || info.RemotePort == 0 {
		httpx.Error(w, http.StatusBadGateway, "not_running", "workspace is not reachable")
		return
	}
	target := &url.URL{Scheme: "http", Host: net.JoinHostPort(info.IP, strconv.Itoa(info.RemotePort))}
	rest := "/" + r.PathValue("rest")
	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.URL.Path = rest
			pr.Out.URL.RawPath = ""
			pr.Out.Header.Del("Authorization")
			pr.Out.Header.Del("Cookie")
		},
	}
	rp.ServeHTTP(w, r)
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	if errors.Is(err, runtime.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", "workspace not found")
		return
	}
	s.log.Error("agent operation failed", "err", err)
	httpx.Error(w, http.StatusInternalServerError, "internal", err.Error())
}
