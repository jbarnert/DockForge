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

PORT="${DOCKFORGE_REMOTE_PORT:-6901}"

if [ ! -e /home/user/.dockforge-initialized ]; then
  sudo cp -a /etc/skel-dockforge/. /home/user/ 2>/dev/null || true
  sudo chown -R user:user /home/user
  touch /home/user/.dockforge-initialized
fi

export HOME=/home/user
mkdir -p "$HOME/.vnc"

if [ ! -f "$HOME/.kasmpasswd" ]; then
  PW="$(head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 16)"
  printf '%s\n%s\n' "$PW" "$PW" | kasmvncpasswd -u user -wo
fi

cat > "$HOME/.vnc/kasmvnc.yaml" <<YAML
network:
  protocol: http
  interface: 0.0.0.0
  websocket_port: ${PORT}
  ssl:
    require_ssl: false
YAML

vncserver :1 -select-de xfce -disableBasicAuth -geometry 1920x1080 -depth 24

tail -F "$HOME"/.vnc/*.log 2>/dev/null &

sleep 5
while pgrep -f Xvnc >/dev/null; do sleep 5; done
echo "Xvnc exited" >&2
exit 1
