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

package runtime

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/jbarnert/DockForge/backend/internal/agentapi"
)

var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

// capabilities kept for workspaces, everything else is dropped
var minimalCaps = []string{
	"CHOWN", "DAC_OVERRIDE", "FOWNER", "FSETID", "KILL", "SETGID", "SETUID",
	"SETPCAP", "NET_BIND_SERVICE", "SYS_CHROOT", "AUDIT_WRITE", "SETFCAP",
}

type DockerCLI struct {
	Bin         string
	Runtime     string
	DataDir     string
	HelperImage string
	Log         *slog.Logger
	removeAll   func(string) error
}

func containerName(id string) string  { return "df-" + id }
func networkName(owner string) string { return "dockforge-u-" + owner }

func (d *DockerCLI) docker(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, d.Bin, args...).CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil {
		if strings.Contains(s, "No such") {
			return s, ErrNotFound
		}
		return s, fmt.Errorf("docker %s: %w: %s", args[0], err, s)
	}
	return s, nil
}

func (d *DockerCLI) ensureNetwork(ctx context.Context, owner string) error {
	n := networkName(owner)
	if _, err := d.docker(ctx, "network", "inspect", n); err == nil {
		return nil
	}
	_, err := d.docker(ctx, "network", "create", "--driver", "bridge",
		"--label", "dockforge.managed=true", "--label", "dockforge.owner="+owner, n)
	return err
}

func (d *DockerCLI) homeDir(id string) string { return filepath.Join(d.DataDir, "homes", id) }

func (d *DockerCLI) Create(ctx context.Context, r agentapi.CreateRequest) (agentapi.WorkspaceInfo, error) {
	if !safeID.MatchString(r.WorkspaceID) || !safeID.MatchString(r.OwnerID) {
		return agentapi.WorkspaceInfo{}, errors.New("runtime: invalid id")
	}
	if err := d.ensureNetwork(ctx, r.OwnerID); err != nil {
		return agentapi.WorkspaceInfo{}, err
	}
	home := d.homeDir(r.WorkspaceID)
	if err := os.MkdirAll(home, 0o755); err != nil {
		return agentapi.WorkspaceInfo{}, fmt.Errorf("runtime: create home dir: %w", err)
	}

	d.Log.Warn("disk quota not enforced yet", "workspace", r.WorkspaceID, "diskGiB", r.DiskGiB)

	args := []string{
		"create", "--init",
		"--name", containerName(r.WorkspaceID),
		"--hostname", "forge",
		"--network", networkName(r.OwnerID),
		"--cpus", strconv.FormatFloat(float64(r.CPUMilli)/1000, 'f', 3, 64),
		"--memory", fmt.Sprintf("%dm", r.MemoryMiB),
		"--memory-swap", fmt.Sprintf("%dm", r.MemoryMiB),
		"--pids-limit", "2048",
		"--shm-size", "1g",
		"--restart", "no",
		"--cap-drop", "ALL",
		"--log-driver", "json-file", "--log-opt", "max-size=10m", "--log-opt", "max-file=3",
		"--label", "dockforge.managed=true",
		"--label", "dockforge.workspace=" + r.WorkspaceID,
		"--label", "dockforge.owner=" + r.OwnerID,
		"--label", "dockforge.remote_port=" + strconv.Itoa(r.RemotePort),
		"-v", home + ":/home/user",
	}
	for _, c := range minimalCaps {
		args = append(args, "--cap-add", c)
	}
	if d.Runtime != "" {
		args = append(args, "--runtime", d.Runtime)
	}
	for k, v := range r.Env {
		args = append(args, "-e", k+"="+v)
	}

	// never privileged, never the Docker socket, no published ports
	args = append(args, r.Image)

	if _, err := d.docker(ctx, args...); err != nil {
		return agentapi.WorkspaceInfo{}, err
	}
	return agentapi.WorkspaceInfo{WorkspaceID: r.WorkspaceID, State: "stopped", RemotePort: r.RemotePort}, nil
}

func (d *DockerCLI) Start(ctx context.Context, id string) error {
	if !safeID.MatchString(id) {
		return errors.New("runtime: invalid id")
	}
	_, err := d.docker(ctx, "start", containerName(id))
	return err
}

func (d *DockerCLI) Stop(ctx context.Context, id string) error {
	if !safeID.MatchString(id) {
		return errors.New("runtime: invalid id")
	}
	_, err := d.docker(ctx, "stop", "--time", "20", containerName(id))
	return err
}

func (d *DockerCLI) Remove(ctx context.Context, id string, purge bool) error {
	if !safeID.MatchString(id) {
		return errors.New("runtime: invalid id")
	}
	if _, err := d.docker(ctx, "rm", "-f", containerName(id)); err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if purge {
		return d.purgeHome(ctx, id)
	}
	return nil
}

func (d *DockerCLI) purgeHome(ctx context.Context, id string) error {
	home := d.homeDir(id)
	removeAll := d.removeAll
	if removeAll == nil {
		removeAll = os.RemoveAll
	}
	err := removeAll(home)
	if err == nil || !errors.Is(err, fs.ErrPermission) {
		return err
	}

	d.Log.Warn("home directory is not removable by the agent, using a helper container", "workspace", id)
	image := d.HelperImage
	if image == "" {
		image = "busybox:stable"
	}
	_, err = d.docker(ctx, "run", "--rm", "--network", "none", "--user", "0",
		"--cap-drop", "ALL", "--cap-add", "DAC_OVERRIDE", "--cap-add", "FOWNER",
		"-v", filepath.Dir(home)+":/homes", image, "rm", "-rf", "/homes/"+id)
	return err
}

func (d *DockerCLI) Inspect(ctx context.Context, id string) (agentapi.WorkspaceInfo, error) {
	if !safeID.MatchString(id) {
		return agentapi.WorkspaceInfo{}, errors.New("runtime: invalid id")
	}
	const tmpl = `{{.State.Status}}|{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}|{{index .Config.Labels "dockforge.remote_port"}}`
	out, err := d.docker(ctx, "inspect", "-f", tmpl, containerName(id))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return agentapi.WorkspaceInfo{WorkspaceID: id, State: "missing"}, nil
		}
		return agentapi.WorkspaceInfo{}, err
	}
	parts := strings.Split(out, "|")
	if len(parts) != 3 {
		return agentapi.WorkspaceInfo{}, fmt.Errorf("runtime: unexpected inspect output %q", out)
	}
	port, _ := strconv.Atoi(parts[2])
	return agentapi.WorkspaceInfo{WorkspaceID: id, State: normalizeState(parts[0]), IP: parts[1], RemotePort: port}, nil
}

func normalizeState(state string) string {
	if state == "exited" || state == "created" {
		return "stopped"
	}
	return state
}

func (d *DockerCLI) List(ctx context.Context) ([]agentapi.WorkspaceInfo, error) {
	const tmpl = `{{.Label "dockforge.workspace"}}|{{.State}}|{{.Label "dockforge.owner"}}`
	out, err := d.docker(ctx, "ps", "-a", "--filter", "label=dockforge.managed=true", "--format", tmpl)
	if err != nil {
		return nil, err
	}
	var items []agentapi.WorkspaceInfo
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if len(parts) != 3 || parts[0] == "" {
			continue
		}
		items = append(items, agentapi.WorkspaceInfo{WorkspaceID: parts[0], State: normalizeState(parts[1]), OwnerID: parts[2]})
	}
	return items, nil
}
