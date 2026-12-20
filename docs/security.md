# Security

Users have sudo inside their workspace and are treated as untrusted.

| Layer | Measure |
|---|---|
| Runtime | Optional Sysbox runtime (`DOCKFORGE_CONTAINER_RUNTIME=sysbox-runc`) |
| Privileges | No privileged containers, no Docker socket in workspaces, all capabilities dropped except a minimal set |
| Network | One bridge network per user, no published container ports |
| Resources | CPU, memory (no swap), PID and shm limits |
| Control plane | Only the agent talks to Docker; the agent API requires a bearer token |
| Auth | argon2id password hashes, HMAC-signed tokens |
| Remote access | Short-lived tokens bound to user and workspace, never written to logs |

Limitations:

- `no-new-privileges` is not set because sudo needs setuid binaries.
- Disk quotas are not enforced yet.
- State is stored in plain JSON files, including password hashes. The state directory is only accessible to the server user.
- Remote access tokens are passed in the URL path.
