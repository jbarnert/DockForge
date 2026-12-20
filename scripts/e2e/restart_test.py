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

BASE = os.environ["E2E_BASE"]
PASSWORD = os.environ["E2E_PASSWORD"]
OLD_TOKEN = os.environ["E2E_OLD_TOKEN"]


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


check(call("GET", "/api/v1/me", None, OLD_TOKEN)["username"] == "admin", "session token survives the restart")
token = call("POST", "/api/v1/auth/login", {"username": "admin", "password": PASSWORD})["token"]

items = {w["name"]: w for w in call("GET", "/api/v1/workspaces", None, token)["items"]}
check(set(items) == {"w2", "w3"}, "workspaces are still listed after the restart")
check(items["w3"]["status"] == "running", "container started while the server was down is reported as running")
check(items["w2"]["status"] == "error" and items["w2"]["statusMessage"], "container removed while the server was down is reported as error")

usage = call("GET", "/api/v1/me/quota", None, token)["usage"]
check(usage == {"cpuMilli": 1000, "memoryMiB": 1024, "diskGiB": 30}, "quota usage matches the real state after the restart")

orphans = call("GET", "/api/v1/admin/orphans", None, token)["items"]
check([o["workspaceId"] for o in orphans] == ["ws_orphan"], "container without a workspace is reported as orphan")

connection = call("POST", f"/api/v1/workspaces/{items['w3']['id']}/connect", None, token)
page = urllib.request.urlopen(BASE + connection["url"]).read().decode()
check("fake desktop" in page, "restored workspace can be connected to")

call("POST", f"/api/v1/workspaces/{items['w3']['id']}/stop", None, token)
call("DELETE", f"/api/v1/workspaces/{items['w3']['id']}?purge=true", None, token, 204)
call("DELETE", f"/api/v1/workspaces/{items['w2']['id']}?purge=true", None, token, 204)
left = call("GET", "/api/v1/workspaces", None, token)["items"]
check(left == [], "restored workspaces can be stopped and deleted")
