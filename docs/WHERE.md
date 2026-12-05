# Where to change what

> Placement map for agents. Prefer **extending an existing module**.
> A new top-level module needs the vibe-coder's OK, a FEATURES row, and an update here.

## Decision tree

1. **Status rules, domain types, validation limits** → `internal/trace/` (pure Go, no I/O; tests in `status_test.go`)
2. **Storage behaviour** → `internal/store/store.go` (interface), then BOTH `internal/store/memstore/` and `internal/store/pgstore/`; add the case to `internal/store/storetest/` so both stay identical
3. **Database tables** → `internal/store/pgstore/schema.sql` (idempotent `CREATE … IF NOT EXISTS`, run at start under an advisory lock)
4. **HTTP routes, probes, middleware** → `internal/web/server.go`; handlers → `internal/web/handlers.go`; data a page needs → `internal/web/views.go`
5. **Page markup** → `internal/web/templates/<page>.html` (+ `layout.html`, `partials.html`); styles and browser JS → `internal/web/static/`
6. **Process start, env, shutdown** → `main.go`
7. **Dependencies** → `go.mod` + `go.sum` in the same change
8. **Container image** → `Dockerfile` (+ `.dockerignore`) at the repo root
9. **Quality gate** → `pipeline.sh` and `.github/workflows/ci.yml` (keep stages identical)
10. **Product / business rule text** → `PRODUCT.md` (then the code that enforces it)

## Path map

| Area | Path | Notes |
|------|------|--------|
| App entry | `main.go` | env, store choice, HTTP server, 20 s SIGTERM drain |
| Domain + status rules | `internal/trace/` | 100% unit-tested |
| Store interface | `internal/store/store.go` | |
| PostgreSQL store | `internal/store/pgstore/` | `DATABASE_URL`; pgx pool |
| In-memory store | `internal/store/memstore/` | tests and demo mode only |
| Shared store tests | `internal/store/storetest/` | run against both stores |
| HTTP / pages | `internal/web/` | probes on the outer mux, before everything |
| Config / secrets | environment only | key names in `docs/ARCHITECTURE.md` |
| Tests | `*_test.go` next to the code | PostgreSQL tests need `TEST_DATABASE_URL` |
| Platform samples | `.vibehub/samples/` | Reference only — not the deployable app |
| Agent maps | `AGENTS.md`, `PRODUCT.md`, `docs/` | Thin indexes — same change-set as code |

## Do not put here

| Temptation | Put it instead in |
|------------|-------------------|
| Uploads, sessions or job state on local disk | a linked component (object storage, Redis, Postgres) |
| Secrets or URLs as constants | environment variables / platform-mounted config |
| Status logic inside templates or SQL | `internal/trace/status.go` |
| SQL built from strings | constant queries with `$n` parameters |
