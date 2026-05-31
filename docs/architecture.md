# Architecture

## Goals

- Keep business features isolated with vertical slices.
- Depend on interfaces at the service boundary, not concrete persistence details.
- Put process wiring in one composition root (`internal/app`).
- Keep infrastructure reusable but boring: config, logging, database, HTTP server, embedded Go templates.

## Request flow

1. `cmd/api/main.go` starts the process and handles graceful shutdown.
2. `internal/app` loads config, opens the configured database, creates the router, and wires features.
3. A feature handler decodes/validates HTTP input or renders a Go template.
4. The service executes use-case logic against a repository interface.
5. The repository persists data in SQLite.
6. The handler maps domain models back to response DTOs or template data.

## Adding a feature

Create `internal/features/<feature>` with:

- `model.go` for domain types.
- `dto.go` for request/response shapes.
- `service.go` for use cases.
- `repository.go` for ports and adapters.
- `handler.go` for JSON API routing.
- Optional page handlers for server-rendered Go templates.

Then register it in `internal/app/app.go` and expose a repository factory like `NewRepository(db *database.DB)` so handlers and services stay independent from persistence details.
