# Catalog images

Requirements for every image:

- user `user` (uid 1000) with passwordless sudo
- persistent home at `/home/user`, possibly mounted empty
- starts the remote desktop server named by `DOCKFORGE_REMOTE_PROVIDER` on `DOCKFORGE_REMOTE_PORT`,
  without its own authentication (the gateway authenticates)
- runs in the foreground

Images are registered in `backend/internal/catalog/catalog.go`.
