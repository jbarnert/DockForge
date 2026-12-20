# DockForge

DockForge is a self-hosted orchestrator for Docker-based Linux desktops. Users create workspaces from a small
image catalog, stay within a personal resource budget, and open a remote desktop in the browser with one click.

## Features

- Per-user resource limits (CPU, RAM, disk)
- Image catalog maintained by admins
- Browser-based remote desktop via KasmVNC, replaceable through a provider interface
- Persistent home directory per workspace, sudo inside the workspace
- One Docker network per user, cgroup limits, optional Sysbox runtime
- Control plane and node agents, so more nodes can be added later

CPU and RAM are charged only for running workspaces. Disk is charged for every existing workspace.

## Layout

```
backend/     control plane (dockforge-server) and node agent (dockforge-agent), Go
frontend/    web UI, React + Vite + Tailwind
images/      catalog images
deploy/      docker-compose, Caddy, systemd unit
docs/        architecture and security notes
api/         OpenAPI description
scripts/     tooling
```

## Requirements

- Docker with a running daemon, usable by your user without sudo
- Go 1.24 or newer
- Node.js 20 or newer
- make and openssl

## Run locally

```
make env        # creates .env with generated secrets and prints the admin login
make deps       # npm install
make images     # builds the desktop image, needed for the remote desktop
```

Start each of these in its own terminal:

```
make run-agent
make run-server
make run-web
```

Open http://localhost:5173 and sign in with the admin credentials printed by `make env` (also stored in `.env`).
Create a workspace, start it and click Connect.

The admin password needs at least 10 characters and `DOCKFORGE_SECRET_KEY` at least 32.

## Test

```
make test
```

Smoke test against the running server, using `jq`:

```
PW=$(grep ^DOCKFORGE_ADMIN_PASSWORD .env | cut -d= -f2)
TOKEN=$(curl -s -X POST localhost:8080/api/v1/auth/login \
  -d "{\"username\":\"admin\",\"password\":\"$PW\"}" | jq -r .token)

curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/v1/catalog
curl -s -H "Authorization: Bearer $TOKEN" -X POST localhost:8080/api/v1/workspaces \
  -d '{"name":"test","imageId":"ubuntu-xfce","start":true}'
curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/v1/me/quota
```

Creating more workspaces than the limits allow returns `quota_exceeded`.

## Users

There is no admin UI yet. Create users through the API:

```
curl -s -H "Authorization: Bearer $TOKEN" -X POST localhost:8080/api/v1/admin/users \
  -d '{"username":"alice","password":"a-long-password","role":"user"}'
```

Users and workspaces are stored in `DOCKFORGE_STATE_DIR` (default: `data/server` next to the home directories) and
survive restarts. On startup and every 30 seconds the server compares its state with the containers on the node and
corrects the status of workspaces that changed in the meantime. Containers without a workspace are listed at
`GET /api/v1/admin/orphans`.

## Run with Docker Compose

The control plane and the web UI run in containers, the agent runs on the host.

```
make env
make run-agent      # separate terminal
make dev-up
```

The UI is available at http://localhost:8000. Stop with `make dev-down`.

## Limits and runtime

Default limits per user are set in `.env` (`DOCKFORGE_DEFAULT_*`). To use Sysbox, install it on the host and set
`DOCKFORGE_CONTAINER_RUNTIME=sysbox-runc` before starting the agent.

## Documentation

- [Architecture](docs/architecture.md)
- [Security](docs/security.md)
- [Contributing](CONTRIBUTING.md)

## License

Apache License 2.0, see [LICENSE](LICENSE).
