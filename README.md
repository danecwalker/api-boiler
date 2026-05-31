# Go API Boilerplate

Production-oriented Go API starter using vertical slices, clean architecture boundaries, repository pattern, explicit dependency injection, SQLite by default, and server-rendered Go templates.

## Quick start

```bash
cp .env.example .env
go install github.com/go-task/task/v3/cmd/task@latest
go install github.com/pressly/goose/v3/cmd/goose@latest
task migrate:up
task run
```

Open:

- Go-template web UI: <http://localhost:8080/>
- API health: <http://localhost:8080/healthz>
- Readiness: <http://localhost:8080/readyz>

## Architecture

```text
cmd/api                 process entrypoint
internal/app            dependency injection / composition root
internal/features       vertical slices, one folder per business capability
internal/platform       shared infrastructure: config, db, logging, http, web
migrations              database migrations
internal/platform/web   embedded Go templates
```

Each feature should contain its own handlers, DTOs, service/use-cases, repository interface/implementation, and domain model. This keeps changes localized and avoids large horizontal layers.

## Database

SQLite is the default datastore:

```bash
task migrate:up
task run
```

Override `DATABASE_URL` if you want to use a different SQLite database file.

## Example API

```bash
curl -X POST http://localhost:8080/api/users \
  -H 'content-type: application/json' \
  -d '{"email":"ada@example.com","name":"Ada Lovelace"}'

curl http://localhost:8080/api/users
```

## Go templates

Templates live in `internal/platform/web/templates` and are embedded into the Go binary. Add page handlers inside the owning feature package and register them from `internal/app/app.go`.

## Documents

See `docs/architecture.md`, `docs/development.md`, `docs/deployment.md`, and `docs/frontend.md`.
