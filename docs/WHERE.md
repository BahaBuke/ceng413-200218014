# Where to change what

> Placement map for agents. Prefer **extending an existing module**.
> A new top-level module needs the vibe-coder's OK, a FEATURES row, and an update here.

## Decision tree

1. **UI text (both languages)** → `i18n.go` (`messages`); never hardcode copy in templates
2. **Page markup** → `web/templates/<page>.html`; shared header/strip/footer → `web/templates/layout.html`
3. **Styles, fonts, images, browser JS** → `web/static/` (embedded into the binary; CSP allows only same-origin files, no inline script/style)
4. **HTTP routes, probes, middleware order** → `server.go` (`newServer`); probes stay on the outer mux
5. **Env var names and defaults** → `config.go`, then `docs/ARCHITECTURE.md`
6. **Dependencies** → `go.mod` + `go.sum` in the same change (currently standard library only)
7. **Container image** → `Dockerfile` (+ `.dockerignore`) at the repo root
8. **Tests** → `server_test.go` (package `main`, `httptest`); keep coverage ≥ 80%
9. **Quality gate** → `pipeline.sh` and `.github/workflows/ci.yml` (keep stages identical)
10. **Product / business rule text** → `PRODUCT.md` (then the code that enforces it)

## Path map

| Area | Path | Notes |
|------|------|--------|
| App entry | `main.go` | HTTP server, timeouts, SIGTERM drain (20 s) |
| HTTP / API routes | `server.go` | Probes before auth; security headers; same-origin check on POST |
| Config / secrets | environment only (`config.go`) | Key names in `docs/ARCHITECTURE.md`; values live in VibeHub service settings, never in git |
| AI chat | `chat.go`, `web/templates/chat.html`, `web/static/js/chat.js` | OpenAI-compatible `/chat/completions` |
| Contact form | `mail.go`, `web/templates/mail.html` | Platform mail gateway |
| Control panel | `components.go`, `web/templates/app.html` | Env presence only |
| Sign-in | `auth.go` | Platform login proxy, HMAC-signed cookie |
| Rate limits | `ratelimit.go` | In-memory, per replica (budget guard only) |
| Tests | `server_test.go` | |
| Platform samples | `.vibehub/samples/` | Reference only — not the deployable app |
| Agent maps | `AGENTS.md`, `PRODUCT.md`, `docs/` | Thin indexes — same change-set as code |

## Do not put here

| Temptation | Put it instead in |
|------------|-------------------|
| Uploads, sessions or job state on local disk | a linked component (object storage, Redis, Postgres) |
| Secrets or URLs as constants | environment variables / platform-mounted config |
| Fonts or scripts from a CDN | `web/static/` |
