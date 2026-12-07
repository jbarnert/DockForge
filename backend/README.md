# Backend

Go module `github.com/jbarnert/DockForge/backend`.

- `cmd/dockforge-server`: control plane
- `cmd/dockforge-agent`: node agent

Packages are listed in `../docs/architecture.md`. Configuration is read from environment variables, see
`../.env.example`.

```
go mod tidy
go vet ./...
go test ./...
```
