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

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/jbarnert/DockForge/backend/internal/quota"
)

type Server struct {
	ListenAddr    string
	SecretKey     []byte
	AdminUsername string
	AdminPassword string
	AgentURL      string
	AgentToken    string
	NodeID        string
	StateDir      string
	DefaultLimits quota.Limits
	SessionTTL    time.Duration
	RemoteTTL     time.Duration
}

type Agent struct {
	ListenAddr       string
	Token            string
	NodeID           string
	DataDir          string
	DockerBin        string
	ContainerRuntime string
	HelperImage      string
}

func LoadServer() (Server, error) {
	c := Server{
		ListenAddr:    str("DOCKFORGE_LISTEN_ADDR", ":8080"),
		SecretKey:     []byte(os.Getenv("DOCKFORGE_SECRET_KEY")),
		AdminUsername: str("DOCKFORGE_ADMIN_USERNAME", "admin"),
		AdminPassword: os.Getenv("DOCKFORGE_ADMIN_PASSWORD"),
		AgentURL:      str("DOCKFORGE_AGENT_URL", "http://127.0.0.1:9090"),
		AgentToken:    os.Getenv("DOCKFORGE_AGENT_TOKEN"),
		NodeID:        str("DOCKFORGE_NODE_ID", "node-1"),
		StateDir:      stateDir(),
		DefaultLimits: quota.Limits{
			CPUMilli:  integer("DOCKFORGE_DEFAULT_CPU_MILLI", 4000),
			MemoryMiB: integer("DOCKFORGE_DEFAULT_MEMORY_MIB", 8192),
			DiskGiB:   integer("DOCKFORGE_DEFAULT_DISK_GIB", 50),
		},
		SessionTTL: 12 * time.Hour,
		RemoteTTL:  60 * time.Second,
	}
	var errs []error
	if len(c.SecretKey) < 32 {
		errs = append(errs, errors.New("DOCKFORGE_SECRET_KEY must be at least 32 bytes"))
	}
	if c.AdminPassword == "" {
		errs = append(errs, errors.New("DOCKFORGE_ADMIN_PASSWORD must be set"))
	}
	if c.AgentToken == "" {
		errs = append(errs, errors.New("DOCKFORGE_AGENT_TOKEN must be set"))
	}
	return c, errors.Join(errs...)
}

func LoadAgent() (Agent, error) {
	c := Agent{
		ListenAddr:       str("DOCKFORGE_AGENT_LISTEN_ADDR", ":9090"),
		Token:            os.Getenv("DOCKFORGE_AGENT_TOKEN"),
		NodeID:           str("DOCKFORGE_NODE_ID", "node-1"),
		DataDir:          str("DOCKFORGE_DATA_DIR", "/var/lib/dockforge"),
		DockerBin:        str("DOCKFORGE_DOCKER_BIN", "docker"),
		ContainerRuntime: os.Getenv("DOCKFORGE_CONTAINER_RUNTIME"),
		HelperImage:      str("DOCKFORGE_HELPER_IMAGE", "busybox:stable"),
	}
	if c.Token == "" {
		return c, errors.New("DOCKFORGE_AGENT_TOKEN must be set")
	}
	return c, nil
}

func stateDir() string {
	if v := os.Getenv("DOCKFORGE_STATE_DIR"); v != "" {
		return v
	}
	if d := os.Getenv("DOCKFORGE_DATA_DIR"); d != "" {
		return filepath.Join(d, "server")
	}
	return "state"
}

func str(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func integer(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: invalid %s=%q, using %d\n", key, v, def)
		return def
	}
	return n
}
