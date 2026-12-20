# Architecture

## Components

| Component | Location | Responsibility |
|---|---|---|
| Web UI | `frontend/` | Single page app, talks to the HTTP API only |
| Edge proxy | `deploy/Caddyfile` | TLS, static files, forwards `/api` and `/remote` |
| identity | `backend/internal/identity` | Users, login, session tokens |
| catalog | `backend/internal/catalog` | Available images and their defaults |
| quota | `backend/internal/quota` | Limits, usage, admission checks |
| workspace | `backend/internal/workspace` | Workspace lifecycle |
| remote | `backend/internal/remote` | Remote desktop providers |
| access | `backend/internal/access` | Connect tokens and gateway |
| node | `backend/internal/node` | Agent client and node registry |
| agent | `backend/internal/agent` | Runs container operations on one host |

The control plane is one binary with separate packages per module. Modules use each other only through their
exported services. The agent is a separate binary because it needs access to the Docker daemon.

## Workspace states

```
creating -> stopped <-> starting -> running -> stopping -> stopped
stopped -> deleting -> removed
any -> error
```

## Quota

- CPU and RAM count while a workspace is starting, running or stopping.
- Disk counts for every existing workspace.
- Creating checks disk, and CPU and RAM if the workspace starts immediately. Starting checks CPU and RAM.
- Checks run under a per-user lock.

## Remote access

1. The UI calls `POST /api/v1/workspaces/{id}/connect`.
2. The server checks ownership and state and returns a short-lived signed URL under `/remote/`.
3. The gateway validates the token and proxies HTTP and WebSocket traffic through the node agent into the
   container over its private network.

Container ports are never published on the host.

## Multiple nodes

Every workspace stores its node. The server reaches nodes only through the `node.Client` interface.
Home directories are node-local.

## Persistence

`/home/user` is a host directory per workspace. The container filesystem survives stop and start.
Recreating a container keeps only the home directory.

## Server state and reconciliation

Users and workspaces are written to JSON files in the state directory (`users.json`, `workspaces.json`). Files are
replaced atomically and are only readable by the server user. Both stores sit behind the `identity.Store` and
`workspace.Store` interfaces, so a database can replace them.

The server reconciles its state with the node agents on startup and every 30 seconds:

- a container that is running or stopped sets the workspace to that state
- a missing container sets the workspace to `error`, unless it was being deleted, in which case the record is removed
- an unreachable node leaves all states unchanged
- containers without a workspace are reported as orphans and are never removed automatically
