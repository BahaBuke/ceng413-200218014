# Architecture

> About 1–2 screens. Fill the snapshot from VibeHub context (`vibehub_get_context` /
> `GET /api/v1/agent/context`) — never guess values. Re-check after platform setting
> changes and note the date you verified.

## Purpose

TraceBoard is one stateless Go web server that renders HTML pages for projects, epics,
requirements, test cases, sprints and test runs. All data lives in PostgreSQL. Statuses are not
stored: every page computes test, requirement and sprint status from the latest run of each test
(`LatestRuns`), so a result shows up everywhere on the next request. Full run lists are paged.

## Stack snapshot (code is the source of truth)

- Language / framework: Go 1.26.12 (pinned in the Dockerfile and CI), standard library `net/http` + `html/template`; one module, `github.com/jackc/pgx/v5`
- Entry: `main.go` → `internal/web.New`; templates and static files are embedded
- Listen port: `PORT`, default `8080` · probes `GET /healthz` (always 200), `GET /readyz` (200 when the database answers a ping within 800 ms, under the 1 s probe timeout)
- Image: `golang:1.26.12-alpine` build stage → `alpine:3.21`, `USER 65532`, `EXPOSE 8080`, `HEALTHCHECK /healthz`
- Shutdown: `SIGTERM`/`SIGINT` → `http.Server.Shutdown` with 20 s grace, then the pool closes
- Schema: `internal/store/pgstore/schema.sql`, applied at start under `pg_advisory_lock`, so several replicas can start together

## VibeHub snapshot (verified: 2026-12-05, from the VibeHub UI)

| Field | Value |
|-------|--------|
| Project | `CENG413 - 200218014 - TraceBoard` · tenant `2026 Fall - CENG413` · namespace `ceng413-26f-200218014` |
| Service slug | `ceng413-200218014-traceboard-web` (Fullstack, route `/*`) |
| Source / Dockerfile | GitHub `BahaBuke/ceng413-200218014`, root `/`, `Dockerfile`, read-only token |
| Branch | `main` |
| Port / probes | `:8080` · startup `/healthz`, liveness `/healthz`, readiness `/readyz` |
| Public web / sign-in | off / off |
| Linked components | `postgres` (PostgreSQL, small) → `DATABASE_URL` |
| Mail / AI gateway | off / off |

## Env keys (names only — never values)

| Key / prefix | Purpose |
|--------------|---------|
| `PORT` | Listen port (default 8080) |
| `DATABASE_URL` | PostgreSQL (platform-injected). Missing → in-memory demo mode |
| `GOMEMLIMIT` | Optional. Unset → the app sets the Go memory limit to 80% of the container limit (cgroup) |
| `DB_POOL_MAX` | Max PostgreSQL connections per instance (1–100, default 5); keep replicas × this under the database limit |
| `TEST_DATABASE_URL` | Tests only: run the PostgreSQL store tests |

## Trust boundaries

- Browser → app: no login yet (roles are optional in the brief). Strict CSP (same-origin only, no
  inline script or style), POSTs must be same-origin and are capped at 64 KB, all output escaped by
  `html/template`, evidence links limited to http(s).
- App → PostgreSQL: parameterised constant queries only, through the platform's `DATABASE_URL`.
- Probes: unauthenticated, on the outer mux before every middleware.

## Deploy model

- Build and deploy are VibeHub platform operations, separate from local file edits. VibeHub
  clones `main` from GitHub, so commit and push first, with the vibe-coder's OK.
- GitHub Actions runs `.github/workflows/ci.yml` (same stages as `pipeline.sh`, with a
  PostgreSQL service) on every push.
