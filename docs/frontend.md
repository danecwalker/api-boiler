# Web UI

The web UI is rendered server-side with Go templates from `internal/platform/web/templates`.

There is no React, Svelte, Vite, or static frontend build step. Template files are embedded directly into the Go binary by `internal/platform/web/web.go`.

## Add a page

1. Add a `*.gohtml` template under `internal/platform/web/templates`.
2. Add a page handler in the relevant vertical slice.
3. Register the route from `internal/app/app.go`.

The current home page lives in `internal/features/users/page_handler.go` and renders `home.gohtml`.
