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

package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/access"
	"github.com/jbarnert/DockForge/backend/internal/catalog"
	"github.com/jbarnert/DockForge/backend/internal/identity"
	"github.com/jbarnert/DockForge/backend/internal/node"
	"github.com/jbarnert/DockForge/backend/internal/platform/auth"
	"github.com/jbarnert/DockForge/backend/internal/platform/config"
	"github.com/jbarnert/DockForge/backend/internal/platform/httpx"
	"github.com/jbarnert/DockForge/backend/internal/quota"
	"github.com/jbarnert/DockForge/backend/internal/remote"
	"github.com/jbarnert/DockForge/backend/internal/workspace"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server stopped with error", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.LoadServer()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	signer := auth.NewSigner(cfg.SecretKey)

	userStore, err := identity.NewFileStore(filepath.Join(cfg.StateDir, "users.json"))
	if err != nil {
		return err
	}
	workspaceStore, err := workspace.NewFileStore(filepath.Join(cfg.StateDir, "workspaces.json"))
	if err != nil {
		return err
	}
	log.Info("state directory", "path", cfg.StateDir)

	idSvc := identity.NewService(userStore, signer, cfg.SessionTTL)
	if err := idSvc.EnsureAdmin(ctx, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		return err
	}

	nodes := node.NewRegistry()
	agentClient, err := node.NewHTTPClient(cfg.AgentURL, cfg.AgentToken)
	if err != nil {
		return err
	}
	nodes.Add(cfg.NodeID, agentClient)

	cat := catalog.NewService(nil)
	providers := remote.NewProviders(remote.KasmVNC{})
	quotas := quota.NewService(cfg.DefaultLimits)
	wsSvc := workspace.NewService(workspaceStore, cat, quotas, nodes, providers, log)
	accessSvc := access.NewService(signer, cfg.RemoteTTL, wsSvc, cat, providers, nodes)

	reconcileCtx, cancelReconcile := context.WithTimeout(ctx, 15*time.Second)
	if err := wsSvc.Reconcile(reconcileCtx); err != nil {
		log.Warn("initial reconcile incomplete", "err", err)
	}
	cancelReconcile()
	go wsSvc.RunReconciler(ctx, 30*time.Second)

	userID := func(r *http.Request) (string, bool) {
		p, ok := identity.PrincipalFrom(r.Context())
		return p.ID, ok
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	idSvc.Register(mux)
	workspace.NewHandler(wsSvc, cat, userID).Register(mux, idSvc.Authenticated(), idSvc.AdminOnly())
	accessSvc.Register(mux, idSvc.Authenticated(), func(c context.Context) (string, bool) {
		p, ok := identity.PrincipalFrom(c)
		return p.ID, ok
	})

	return httpx.Serve(ctx, cfg.ListenAddr, httpx.Chain(mux, httpx.Logging(log)), log)
}
