# Development

## Common commands

```bash
task migrate:up
task run
task test
task tidy
```

## Configuration

Copy `.env.example` to `.env`. Environment variables override defaults and are loaded at startup.

## Database migrations

Migrations use Goose and live in dialect-specific folders under `migrations/`.

```bash
go install github.com/go-task/task/v3/cmd/task@latest
go install github.com/pressly/goose/v3/cmd/goose@latest
task migrate:up
task migrate:down

# SQLite is the default. To target a different file:
task migrate:up DATABASE_URL='file:local.db?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)'
```

## Code style

- Keep handlers thin.
- Put business behavior in services.
- Hide persistence behind repository interfaces.
- Do not put JSON tags on domain models; keep transport concerns in DTOs.
- Prefer constructor functions for dependency injection.
