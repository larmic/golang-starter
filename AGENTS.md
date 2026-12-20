# Agent guidelines

Rules for AI coding agents (Claude Code, Copilot, Codex, …) working in this repository.
Humans are welcome to follow them too.

## Project

A small Go HTTP service without third-party dependencies, used as a blueprint for Go tools.

- `main.go`, `config.go`: wiring, configuration from environment variables, graceful shutdown
- `internal/server`: routes, handlers, request logging (stdlib `net/http`)
- `internal/upstream`: HTTP client for the configured external service
- `api/open-api-3.yaml`: the OpenAPI spec, embedded into the binary and served at `/api`

## Before every commit

Run `make check`. It runs exactly what CI runs:

1. `go mod tidy -diff`: go.mod must be tidy
2. `golangci-lint run`: lint and formatting (gofumpt, goimports)
3. `go test -race -shuffle=on` with a total coverage of at least `MIN_COVERAGE` (80 %)

Do not commit if `make check` fails. Fix the cause instead of the symptom.

## Rules

- **Never weaken quality gates to get green.** Do not delete, skip or loosen tests, do not lower `MIN_COVERAGE`,
  do not disable linters, add `//nolint` or change `.golangci.yml`, `.github/`, `Makefile`, `renovate.json` or
  `AGENTS.md` unless the task explicitly asks for it. These paths are protected by CODEOWNERS.
- **Every behaviour change needs a test.** New endpoints, new error cases and bug fixes come with a table-driven
  `httptest` test that fails without the change.
- **Keep the spec in sync.** Every new or changed endpoint is documented in `api/open-api-3.yaml`.
  `TestSpecOperationsAreRouted` fails if the spec documents an operation that is not routed.
- **Standard library first.** Do not add a dependency for something `net/http`, `log/slog`, `encoding/json` or
  `testing` can do. If a dependency is really needed, say why in the commit message.
- **Errors are handled, not ignored.** No `_ =` on errors that matter; wrap with `fmt.Errorf("...: %w", err)`.
  Use `context.Context` for everything that does I/O.
- **Configuration via environment variables** in `config.go`, validated at startup, documented in `README.md`.
- **Small, focused commits** with a message that explains the why.

## Useful commands

```sh
make            # list all targets
make check      # everything CI checks (run before committing)
make go-run     # run locally
make vuln       # govulncheck
```
