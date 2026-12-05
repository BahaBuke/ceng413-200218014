# Architecture

> About 1–2 screens. Fill the snapshot from VibeHub context (`vibehub_get_context` /
> `GET /api/v1/agent/context`) — never guess values. Re-check after platform setting
> changes and note the date you verified.

## Purpose

A single stateless Go web server that renders the showcase pages (Turkish by default,
English optional), proxies chat questions to the platform AI gateway, sends contact-form
mail through the platform mail gateway, and reports which components are linked. It stores
nothing: sessions live in an HMAC-signed cookie, rate-limit counters in memory.

## Stack snapshot (code is the source of truth)

- Language / framework: Go (standard library `net/http`, `html/template`, `embed`); no third-party modules
- Entry: `main.go` → `newServer` in `server.go`; templates and static files are embedded with `go:embed`
- Listen port: `PORT` env, default `8080` · probes `GET /healthz`, `GET /readyz` (always 200, outer mux, no middleware)
- Image: `golang:1.26-alpine` build stage → `alpine:3.21` runtime, `USER 65532`, `EXPOSE 8080`, `HEALTHCHECK /healthz`
- Shutdown: `SIGTERM`/`SIGINT` → `http.Server.Shutdown` with a 20 s grace period

## VibeHub snapshot (verified: 2026-12-05, from the project creation form — re-check with `GET /api/v1/agent/context` once the project is active)

| Field | Value |
|-------|--------|
| Project | `CENG413-200218014` · tenant `2026 Fall - CENG413` · namespace `ceng413-26f-ceng413-200218014` |
| Service slug | `ceng413-200218014-web` (Fullstack, route `/*`) |
| Source / Dockerfile | platform repo `2026-fall-ceng413/ceng413-200218014`, root `/`, `Dockerfile` |
| Branch | `main` |
| Port / probes | auto-discover from `EXPOSE 8080` · startup `/healthz`, liveness `/healthz`, readiness `/readyz` |
| Public web / sign-in | off / off (no `VK_AUTH_*` yet) |
| Linked components | none |
| Mail / AI gateway | mail off · AI gateway on, budget $5/month |
| Pod size | Standard (CPU 10m/300m, memory 175Mi/350Mi), 1 replica |

## Env keys (names only — never values)

| Key / prefix | Purpose |
|--------------|---------|
| `PORT` | Listen port (default 8080) |
| `VK_LLM_API_KEY`, `VK_LLM_BASE_URL` | AI gateway (platform-injected); both needed for `/chat` |
| `VK_LLM_MODEL`, `VK_AVAILABLE_LLM_MODELS` | Optional model choice / JSON list of allowed models |
| `VK_MAIL_API_URL`, `VK_MAIL_TOKEN`, `VK_MAIL_USER` | Mail gateway (platform-injected) |
| `CONTACT_TO` | Contact form recipient (user-set on the service) |
| `VK_AUTH_URL`, `VK_AUTH_PATH`, `VK_APP_URL` | Login proxy (platform-injected when login is required) |
| `SESSION_SECRET` | Optional (secret); signs session cookies so they survive restarts and work across replicas |
| `DATABASE_URL`, `REDIS_URL`, `RUSTFS_*` | Linked components — only their presence is shown on `/app` |

## Trust boundaries

- Browser → app: public pages; strict CSP (same-origin only, no inline script/style); POSTs
  must be same-origin (`Origin` / `Sec-Fetch-Site`) and are capped at 16 KB; chat and mail are rate-limited per IP.
- App → AI gateway / mail gateway / login proxy: server-to-server HTTPS with platform-injected
  credentials and timeouts; credentials are never rendered, logged or sent to the browser.
- `/app` requires a session only when SSO is configured; users are keyed on `user_key`.
- Probes: unauthenticated, outside all middleware.

## Deploy model

- Build and deploy are VibeHub platform operations, separate from local or AI Workspace
  file edits. Builds clone the configured branch from the git remote — commit and push
  first, with the vibe-coder's OK.
- The same code is also pushed to a GitHub repository for course submission; GitHub Actions
  runs `.github/workflows/ci.yml` (same stages as `pipeline.sh`).
