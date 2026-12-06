# Contributing

Contributions are licensed under Apache-2.0.

1. Open an issue before starting larger changes.
2. Create a branch and include tests with your change.
3. Run `make test lint headers-check`.
4. Open a pull request.

Conventions:

- Source files carry the license header, `make headers` adds it.
- Backend modules in `internal/<module>` use each other only through exported services.
- Frontend code is TypeScript in strict mode.
