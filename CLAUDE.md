# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build
go build ./...

# Run server (requires PostgreSQL)
DATABASE_URL="postgres://localhost:5432/todo" go run ./cmd/server

# Tests
go test ./...                          # all tests
go test ./internal/tasks/...           # single package
go test -run TestCanTransition ./...   # single test

# Generate templ templates (when .templ files exist)
templ generate
```

## Environment Variables

| Variable | Default | Required in prod |
|---|---|---|
| `PORT` | `8080` | — |
| `DATABASE_URL` | `postgres://localhost:5432/todo` | ✅ |
| `SESSION_SECRET` | `dev-secret-change-in-production` | ✅ |
| `ENV` | `development` | — |
| `SHUTDOWN_TIMEOUT` | `10` (seconds) | — |

## Architecture

**Go full-stack** (HTMX + templ), server-rendered, multiuser. No SPA, no separate JS build.

### Layout

```
cmd/server/main.go          # bootstrap: config → db pool → router → graceful shutdown
internal/
  platform/                 # cross-cutting (no business logic)
    config/                 # env var loading
    database/               # pgxpool setup
    session/                # session store (Postgres) + middleware
    web/                    # templ render helpers, CSRF, error handling
  auth/                     # SLICE: signup, login, logout
    identity.go             # Authenticator interface (OIDC seam)
  tasks/                    # SLICE: core domain
    state.go                # ★ pure state machine — no I/O, 100% unit-testable
    task.go                 # Task entity, Status enum, Priority enum
migrations/                 # versioned .sql files
docs/DESIGN.md              # authoritative architecture reference
```

### Key design decisions

- **Vertical slices**: each slice is self-contained (handler → service → store). `platform` has no knowledge of any slice; slices depend on `platform`, never on each other.
- **Append-only**: nothing is deleted. `archived` is the terminal state. Milestones are tracked via nullable timestamps on the task row (`started_at`, `completed_at`, `archived_at`).
- **State machine** (`tasks/state.go`): `CanTransition(from, to Status) error` is pure and has no DB dependency. All transition validation happens in the domain before any write. Allowed transitions: `pending ⇄ in_progress → done → archived`; any non-archived state can archive directly.
- **Concurrency**: transitions use `SELECT … FOR UPDATE` (pessimistic lock). The second concurrent request re-reads the already-changed state and gets a 422 with a friendly message.
- **`ErrNotOwner` returns 404**, never 403 — does not leak existence of other users' tasks.
- **Sessions** persisted in Postgres (no Redis), shared across horizontal instances.
- **HTMX pattern**: `POST /tasks/{id}/transition?to=<status>` is the single transition endpoint. Responses are HTML fragments (`hx-swap="outerHTML"` on the `<li>`).

### Auth extensibility

`auth/identity.go` defines an `Authenticator` interface. Today's implementation is email + argon2id password. A future `OIDCAuthenticator` drops in without touching handlers or session management.

### Testing strategy

1. **Unit** — `tasks/state.go`: full truth table of all `(from, to)` combinations + milestone timestamp effects. No DB needed.
2. **Integration** — stores/services against a real Postgres (testcontainers-go or a test DB). Must cover concurrent transitions and ownership isolation.
3. **HTTP** — `httptest`: invalid transition → 422; missing session → `HX-Redirect`; missing CSRF → rejected.

> Before writing migrations, validate naming, ownership (`brisamaster`), and Brisanet standards with the **dba-partner** agent.
