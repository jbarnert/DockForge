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
	"os"
	"os/signal"
	"syscall"

	"github.com/dockforge/dockforge/backend/internal/agent"
	"github.com/dockforge/dockforge/backend/internal/agent/runtime"
	"github.com/dockforge/dockforge/backend/internal/platform/config"
	"github.com/dockforge/dockforge/backend/internal/platform/httpx"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.LoadAgent()
	if err != nil {
		log.Error("invalid configuration", "err", err)
		os.Exit(1)
	}
	rt := &runtime.DockerCLI{Bin: cfg.DockerBin, Runtime: cfg.ContainerRuntime, DataDir: cfg.DataDir, HelperImage: cfg.HelperImage, Log: log}
	srv := agent.NewServer(rt, cfg.Token, log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("dockforge-agent starting", "node", cfg.NodeID, "runtime", cfg.ContainerRuntime)
	if err := httpx.Serve(ctx, cfg.ListenAddr, srv.Handler(), log); err != nil {
		log.Error("agent stopped with error", "err", err)
		os.Exit(1)
	}
}
