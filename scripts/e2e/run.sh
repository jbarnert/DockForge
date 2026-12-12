#!/usr/bin/env bash
# Copyright 2026 The DockForge Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
#
# SPDX-License-Identifier: Apache-2.0

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
WORK="$(mktemp -d)"
PIDS=()

cleanup() {
  for pid in "${PIDS[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
  rm -rf "$WORK"
}
trap cleanup EXIT

mkdir -p "$WORK/state" "$WORK/data"
cp "$ROOT/scripts/e2e/docker_stub.sh" "$WORK/docker"
chmod +x "$WORK/docker"

(cd "$ROOT/backend" \
  && go build -o "$WORK/server" ./cmd/dockforge-server \
  && go build -o "$WORK/agent" ./cmd/dockforge-agent)

python3 "$ROOT/scripts/e2e/fake_kasm.py" &
PIDS+=($!)

STUB_STATE="$WORK/state" \
DOCKFORGE_AGENT_TOKEN=e2e-agent-token \
DOCKFORGE_DOCKER_BIN="$WORK/docker" \
DOCKFORGE_DATA_DIR="$WORK/data" \
DOCKFORGE_AGENT_LISTEN_ADDR=127.0.0.1:19090 \
  "$WORK/agent" >"$WORK/agent.log" 2>&1 &
PIDS+=($!)

DOCKFORGE_SECRET_KEY="$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')" \
DOCKFORGE_ADMIN_PASSWORD=e2e-admin-password \
DOCKFORGE_AGENT_TOKEN=e2e-agent-token \
DOCKFORGE_AGENT_URL=http://127.0.0.1:19090 \
DOCKFORGE_LISTEN_ADDR=127.0.0.1:18080 \
  "$WORK/server" >"$WORK/server.log" 2>&1 &
PIDS+=($!)

for _ in $(seq 1 30); do
  if curl -sf http://127.0.0.1:18080/healthz >/dev/null && curl -sf http://127.0.0.1:19090/v1/healthz >/dev/null; then
    break
  fi
  sleep 1
done

E2E_BASE=http://127.0.0.1:18080 \
E2E_PASSWORD=e2e-admin-password \
E2E_DATA_DIR="$WORK/data" \
  python3 "$ROOT/scripts/e2e/ws_test.py" || { tail -n 20 "$WORK/server.log" "$WORK/agent.log"; exit 1; }
