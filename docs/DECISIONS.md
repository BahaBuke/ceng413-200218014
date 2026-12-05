# Decisions

> Lasting tradeoffs only — newest first. Record one when you choose an auth approach,
> a storage model, a library over the platform default, or anything a later session
> could undo by accident. Supersede old entries instead of stacking essays.

### 2026-12-05 — Scanner tools are installed at their latest version

- **Context:** `gosec` and `govulncheck` run in `pipeline.sh` and CI. Pinning them freezes their rules and vulnerability data.
- **Decision:** Install with `@latest` (same choice as the Week 8 lab's dev tools). Application dependencies stay pinned in `go.mod`/`go.sum`, and GitHub Actions are pinned to major versions.
- **Consequences:** A scan can turn red without a code change; that is intended.
- **Status:** accepted

### 2026-12-05 — Session in a signed cookie, no server-side store

- **Context:** The app must be stateless and has no linked Redis/Postgres.
- **Decision:** After the login proxy exchange, keep `{user_key, name, expiry}` in an HMAC-SHA256 signed, HttpOnly cookie (8 h). Key from `SESSION_SECRET`; without it a random per-process key is used (sessions end on restart and do not cross replicas).
- **Consequences:** Set `SESSION_SECRET` as a secret before running more than one replica with SSO. Move to Redis if sessions need server-side revocation.
- **Status:** accepted

### 2026-12-05 — Standard library only, no SDKs

- **Context:** The platform sample uses `go-openai`, `pgx` and `go-redis`. This app only needs one chat call, one mail call and env-presence checks.
- **Decision:** Use `net/http` for the AI gateway (OpenAI-compatible `/chat/completions`) and the mail gateway; `/app` checks env presence instead of connecting.
- **Consequences:** No third-party modules → empty `go.sum`, nothing for SCA to flag. If real Postgres/Redis use is added later, add the client libraries with their `go.sum` entries.
- **Status:** accepted

### 2026-12-05 — `go.mod` declares Go 1.24, image builds with Go 1.26

- **Context:** The required build image is `golang:1.26-alpine`; some local machines have an older Go.
- **Decision:** Declare `go 1.24` (the oldest version the code needs: `ServeMux` patterns, `http.FileServerFS`) and build the image with 1.26.
- **Consequences:** Builds locally on Go ≥ 1.24 without toolchain downloads.
- **Status:** accepted

### 2026-12-05 — No official university logo

- **Context:** The site is an unofficial student demo.
- **Decision:** Use an original seal SVG (three columns in a circle) and an original PCB illustration; always show the "not affiliated" footer.
- **Consequences:** Nothing on the site can be mistaken for an official university page.
- **Status:** accepted
