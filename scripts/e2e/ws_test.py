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

import json
import os
import sys
import urllib.error
import urllib.request
from urllib.parse import parse_qs, urlparse

from websockets.sync.client import connect

BASE = os.environ["E2E_BASE"]
PASSWORD = os.environ["E2E_PASSWORD"]


def call(method, path, body=None, token=None, expect=200):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, method=method, data=data)
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        resp = urllib.request.urlopen(req)
    except urllib.error.HTTPError as err:
        resp = err
    assert resp.status == expect, f"{method} {path}: expected {expect}, got {resp.status}"
    raw = resp.read()
    return json.loads(raw) if raw else None


def check(condition, message):
    if not condition:
        print("FAIL:", message)
        sys.exit(1)
    print("ok:", message)


token = call("POST", "/api/v1/auth/login", {"username": "admin", "password": PASSWORD})["token"]
call("POST", "/api/v1/auth/login", {"username": "admin", "password": "wrong"}, expect=401)
call("GET", "/api/v1/workspaces", expect=401)
check(True, "login and authentication")

first = call("POST", "/api/v1/workspaces", {"name": "w1", "imageId": "ubuntu-xfce", "start": True}, token, 201)
check(first["status"] == "running", "workspace starts")
second = call("POST", "/api/v1/workspaces", {"name": "w2", "imageId": "ubuntu-xfce", "start": True}, token, 201)
over = call("POST", "/api/v1/workspaces", {"name": "w3", "imageId": "ubuntu-xfce", "start": True}, token, 422)
check(over["error"]["code"] == "quota_exceeded", "cpu quota is enforced for running workspaces")
small = {"cpuMilli": 1000, "memoryMiB": 1024, "diskGiB": 10}
third = call("POST", "/api/v1/workspaces", {"name": "w3", "imageId": "ubuntu-xfce", "resources": small}, token, 201)
usage = call("GET", "/api/v1/me/quota", None, token)["usage"]
check(usage["cpuMilli"] == 4000 and usage["diskGiB"] == 50, "stopped workspaces only count disk")

connection = call("POST", f"/api/v1/workspaces/{first['id']}/connect", None, token)
parsed = urlparse(connection["url"])
ws_path = parse_qs(parsed.query)["path"][0]
check(ws_path == parsed.path.strip("/") + "/websockify", "connect url carries the websocket path")

page = urllib.request.urlopen(BASE + connection["url"]).read().decode()
check("fake desktop" in page, "gateway serves the desktop page")

with connect("ws://" + urlparse(BASE).netloc + "/" + ws_path) as sock:
    sock.send(b"ping")
    check(sock.recv() == b"echo:ping", "websocket is proxied through server and agent")

try:
    connect("ws://" + urlparse(BASE).netloc + "/websockify", open_timeout=3)
    check(False, "websocket at the server root must be rejected")
except Exception:
    check(True, "websocket at the server root is rejected")

try:
    urllib.request.urlopen(BASE + "/remote/invalid.token/")
    check(False, "invalid token must be rejected")
except urllib.error.HTTPError as err:
    check(err.code == 401, "invalid access token is rejected")

call("POST", f"/api/v1/workspaces/{first['id']}/stop", None, token)
call("POST", f"/api/v1/workspaces/{first['id']}/connect", None, token, 409)
check(True, "connect is rejected for stopped workspaces")

call("DELETE", f"/api/v1/workspaces/{first['id']}?purge=true", None, token, 204)
home = os.path.join(os.environ["E2E_DATA_DIR"], "homes", first["id"])
check(not os.path.exists(home), "delete with purge removes the home directory")

with open(os.environ["E2E_IDS_FILE"], "w") as handle:
    json.dump({"running": second["id"], "stopped": third["id"]}, handle)
