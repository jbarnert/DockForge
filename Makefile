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

.PHONY: help env deps build test e2e lint headers headers-check run-agent run-server run-web dev-up dev-down images

help:
	@echo "Targets: env deps build test e2e lint headers headers-check run-agent run-server run-web dev-up dev-down images"

env:
	@test ! -f .env || { echo ".env already exists"; exit 1; }
	@mkdir -p data
	@sed -e "s|^DOCKFORGE_SECRET_KEY=.*|DOCKFORGE_SECRET_KEY=$$(openssl rand -hex 32)|" \
	     -e "s|^DOCKFORGE_ADMIN_PASSWORD=.*|DOCKFORGE_ADMIN_PASSWORD=$$(openssl rand -hex 8)|" \
	     -e "s|^DOCKFORGE_AGENT_TOKEN=.*|DOCKFORGE_AGENT_TOKEN=$$(openssl rand -hex 32)|" \
	     -e "s|^DOCKFORGE_DATA_DIR=.*|DOCKFORGE_DATA_DIR=$(CURDIR)/data|" \
	     .env.example > .env
	@echo "Created .env. Admin login:"
	@grep -E '^DOCKFORGE_ADMIN_(USERNAME|PASSWORD)=' .env

deps:
	cd backend && go mod tidy
	cd frontend && npm install

build:
	cd backend && go build -o bin/dockforge-server ./cmd/dockforge-server
	cd backend && go build -o bin/dockforge-agent ./cmd/dockforge-agent
	cd frontend && npm run build

test:
	cd backend && go vet ./... && go test ./...

e2e:
	./scripts/e2e/run.sh

lint:
	cd frontend && npm run lint

headers:
	./scripts/license-headers.sh apply

headers-check:
	./scripts/license-headers.sh check

run-agent:
	set -a; . ./.env; set +a; cd backend && go run ./cmd/dockforge-agent

run-server:
	set -a; . ./.env; set +a; cd backend && go run ./cmd/dockforge-server

run-web:
	cd frontend && npm run dev

dev-up:
	docker compose -f deploy/docker-compose.yml --env-file .env up --build -d

dev-down:
	docker compose -f deploy/docker-compose.yml --env-file .env down

images:
	docker build -t ghcr.io/dockforge/desktop-ubuntu-xfce:latest images/desktop-ubuntu-xfce
