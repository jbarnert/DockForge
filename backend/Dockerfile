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

FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/dockforge-server ./cmd/dockforge-server \
 && CGO_ENABLED=0 go build -trimpath -o /out/dockforge-agent ./cmd/dockforge-agent

RUN mkdir -p /state

FROM gcr.io/distroless/static-debian12:nonroot AS server
COPY --from=build /out/dockforge-server /dockforge-server
COPY --from=build --chown=65532:65532 /state /var/lib/dockforge-server
ENV DOCKFORGE_STATE_DIR=/var/lib/dockforge-server
EXPOSE 8080
ENTRYPOINT ["/dockforge-server"]

FROM docker:27-cli AS agent
COPY --from=build /out/dockforge-agent /usr/local/bin/dockforge-agent
EXPOSE 9090
ENTRYPOINT ["/usr/local/bin/dockforge-agent"]
