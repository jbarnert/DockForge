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
	"strings"
	"testing"
)

func TestListParsesManagedContainers(t *testing.T) {
	script := `case "$1" in ps) printf 'ws_a|running|usr_1\nws_b|exited|usr_2\nws_c|created|usr_2\n\nbroken line\n';; esac`
	d, calls := newTestRuntime(t, script, nil)

	items, err := d.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("got %d items, want 3: %+v", len(items), items)
	}
	want := []struct{ id, state, owner string }{
		{"ws_a", "running", "usr_1"},
		{"ws_b", "stopped", "usr_2"},
		{"ws_c", "stopped", "usr_2"},
	}
	for i, w := range want {
		if items[i].WorkspaceID != w.id || items[i].State != w.state || items[i].OwnerID != w.owner {
			t.Fatalf("item %d: got %+v, want %+v", i, items[i], w)
		}
	}
	if got := readCalls(t, calls); !strings.Contains(got, "label=dockforge.managed=true") {
		t.Fatalf("ps must filter by the managed label:\n%s", got)
	}
}
