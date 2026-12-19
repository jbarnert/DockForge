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
	"errors"
	"net/http"
	"strings"

	"github.com/dockforge/dockforge/backend/internal/platform/httpx"
)

type ctxKey struct{}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

func (s *Service) Authenticated() httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "missing bearer token")
				return
			}
			p, err := s.Authenticate(r.Context(), tok)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "invalid or expired token")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
		})
	}
}

func (s *Service) AdminOnly() httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if p, ok := PrincipalFrom(r.Context()); !ok || p.Role != RoleAdmin {
				httpx.Error(w, http.StatusForbidden, "forbidden", "admin role required")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Service) Register(mux *http.ServeMux) {
	authed := s.Authenticated()
	admin := s.AdminOnly()

	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)
	mux.Handle("GET /api/v1/me", httpx.Chain(http.HandlerFunc(s.handleMe), authed))
	mux.Handle("POST /api/v1/admin/users", httpx.Chain(http.HandlerFunc(s.handleCreateUser), authed, admin))
}

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	tok, u, err := s.Login(r.Context(), in.Username, in.Password)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", "invalid username or password")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"token": tok, "user": u})
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request) {
	p, _ := PrincipalFrom(r.Context())
	httpx.JSON(w, http.StatusOK, map[string]any{"id": p.ID, "username": p.Username, "role": p.Role})
}

func (s *Service) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     Role   `json:"role"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if in.Role == "" {
		in.Role = RoleUser
	}
	u, err := s.CreateUser(r.Context(), in.Username, in.Password, in.Role)
	switch {
	case errors.Is(err, ErrInvalidInput):
		httpx.Error(w, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, ErrUserExists):
		httpx.Error(w, http.StatusConflict, "user_exists", "username already taken")
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "internal", "internal error")
	default:
		httpx.JSON(w, http.StatusCreated, u)
	}
}
