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
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestRuntime(t *testing.T, script string, removeAll func(string) error) (*DockerCLI, string) {
	t.Helper()
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls.log")
	bin := filepath.Join(dir, "docker")
	body := "#!/bin/sh\necho \"$@\" >> " + calls + "\n" + script + "\nexit 0\n"
	if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	d := &DockerCLI{
		Bin:       bin,
		DataDir:   dir,
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		removeAll: removeAll,
	}
	return d, calls
}

func readCalls(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRemoveUsesHelperContainerOnPermissionError(t *testing.T) {
	d, calls := newTestRuntime(t, "", func(string) error { return fs.ErrPermission })

	if err := d.Remove(context.Background(), "ws_abc", true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := readCalls(t, calls)
	for _, want := range []string{
		"rm -f df-ws_abc",
		"run --rm --network none --user 0",
		filepath.Join(d.DataDir, "homes") + ":/homes",
		"busybox:stable rm -rf /homes/ws_abc",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("docker calls do not contain %q:\n%s", want, got)
		}
	}
}

func TestRemoveDoesNotUseHelperContainerOnOtherErrors(t *testing.T) {
	boom := errors.New("boom")
	d, calls := newTestRuntime(t, "", func(string) error { return boom })

	if err := d.Remove(context.Background(), "ws_abc", true); !errors.Is(err, boom) {
		t.Fatalf("got %v, want %v", err, boom)
	}
	if strings.Contains(readCalls(t, calls), "run --rm") {
		t.Fatal("helper container must not run for non-permission errors")
	}
}

func TestRemoveWithoutPurgeKeepsHome(t *testing.T) {
	called := false
	d, _ := newTestRuntime(t, "", func(string) error { called = true; return nil })

	if err := d.Remove(context.Background(), "ws_abc", false); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("home directory must not be removed without purge")
	}
}

func TestRemoveToleratesMissingContainer(t *testing.T) {
	script := `case "$1" in rm) echo "Error response from daemon: No such container: x" >&2; exit 1;; esac`
	purged := false
	d, _ := newTestRuntime(t, script, func(string) error { purged = true; return nil })

	if err := d.Remove(context.Background(), "ws_abc", true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !purged {
		t.Fatal("home directory must still be purged when the container is already gone")
	}
}

func TestRemoveRejectsUnsafeIDs(t *testing.T) {
	d, _ := newTestRuntime(t, "", nil)
	if err := d.Remove(context.Background(), "../etc", true); err == nil {
		t.Fatal("unsafe id must be rejected")
	}
}
