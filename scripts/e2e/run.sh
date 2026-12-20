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

export DOCKFORGE_SECRET_KEY="$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')"
export DOCKFORGE_ADMIN_PASSWORD=e2e-admin-password
export DOCKFORGE_AGENT_TOKEN=e2e-agent-token
export DOCKFORGE_AGENT_URL=http://127.0.0.1:19090
export DOCKFORGE_LISTEN_ADDR=127.0.0.1:18080
export DOCKFORGE_STATE_DIR="$WORK/server-state"

start_server() {
  "$WORK/server" >>"$WORK/server.log" 2>&1 &
  SERVER_PID=$!
  PIDS+=("$SERVER_PID")
  for _ in $(seq 1 30); do
    if curl -sf http://127.0.0.1:18080/healthz >/dev/null; then
      return 0
    fi
    sleep 1
  done
  return 1
}

for _ in $(seq 1 30); do
  if curl -sf http://127.0.0.1:19090/v1/healthz >/dev/null; then
    break
  fi
  sleep 1
done

start_server

export E2E_BASE=http://127.0.0.1:18080
export E2E_PASSWORD=e2e-admin-password
export E2E_DATA_DIR="$WORK/data"
export E2E_IDS_FILE="$WORK/ids.json"

fail() {
  tail -n 20 "$WORK/server.log" "$WORK/agent.log"
  exit 1
}

python3 "$ROOT/scripts/e2e/ws_test.py" || fail

E2E_OLD_TOKEN="$(curl -s -X POST "$E2E_BASE/api/v1/auth/login" \
  -d '{"username":"admin","password":"e2e-admin-password"}' | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])')"
export E2E_OLD_TOKEN

ID_RUNNING="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["running"])' "$E2E_IDS_FILE")"
ID_STOPPED="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["stopped"])' "$E2E_IDS_FILE")"

kill "$SERVER_PID"
wait "$SERVER_PID" 2>/dev/null || true

export STUB_STATE="$WORK/state"
"$WORK/docker" start "df-$ID_STOPPED"
"$WORK/docker" rm -f "df-$ID_RUNNING"
"$WORK/docker" create --name df-ws_orphan \
  --label dockforge.workspace=ws_orphan --label dockforge.owner=usr_gone \
  --label dockforge.remote_port=6901 example/image

start_server || fail
python3 "$ROOT/scripts/e2e/restart_test.py" || fail
