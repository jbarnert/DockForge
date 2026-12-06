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

FROM ubuntu:22.04

ARG DEBIAN_FRONTEND=noninteractive
ARG KASMVNC_VERSION=1.3.3
ARG KASMVNC_DEB=kasmvncserver_jammy_${KASMVNC_VERSION}_amd64.deb

RUN apt-get update && apt-get install -y --no-install-recommends \
      sudo ca-certificates curl wget git nano vim htop locales dbus-x11 procps \
      xfce4 xfce4-terminal \
 && locale-gen en_US.UTF-8 \
 && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL -o /tmp/kasmvnc.deb \
      "https://github.com/kasmtech/KasmVNC/releases/download/v${KASMVNC_VERSION}/${KASMVNC_DEB}" \
 && apt-get update && apt-get install -y /tmp/kasmvnc.deb \
 && rm -rf /tmp/kasmvnc.deb /var/lib/apt/lists/*

RUN useradd -m -u 1000 -s /bin/bash user \
 && echo "user ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/user \
 && chmod 0440 /etc/sudoers.d/user \
 && (getent group ssl-cert >/dev/null && usermod -aG ssl-cert user || true) \
 && mkdir -p /opt/dockforge /etc/skel-dockforge \
 && cp -a /home/user/. /etc/skel-dockforge/

COPY entrypoint.sh /opt/dockforge/entrypoint.sh
RUN chmod +x /opt/dockforge/entrypoint.sh

ENV LANG=en_US.UTF-8 \
    DOCKFORGE_REMOTE_PROVIDER=kasmvnc \
    DOCKFORGE_REMOTE_PORT=6901
EXPOSE 6901
ENTRYPOINT ["/opt/dockforge/entrypoint.sh"]
