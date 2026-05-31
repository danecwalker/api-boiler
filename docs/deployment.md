# Deployment

## Build

```bash
task build
```

The binary is written to `bin/api-boilerplate` and includes embedded Go templates from `internal/platform/web/templates`.

## Runtime requirements

- A writable SQLite database path configured through `DATABASE_URL`.
- Environment variables from `.env.example` configured for the target environment.
- Run migrations before rolling out a version that depends on schema changes.

## Health checks

- `/healthz` verifies the process is alive.
- `/readyz` verifies the process can reach the configured database.

Use `/readyz` for orchestrator readiness checks.
