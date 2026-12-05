# Invariants

> Must / must-not. Keep about one screen. Read before non-trivial work; if a request
> conflicts with a rule here, ask the vibe-coder.

## Platform (VibeHub — keep this section)

These describe how VibeHub runs every service; breaking them shows up as failed
probes, lost data, or duplicate side effects after a deploy.

- **Health:** unauthenticated `GET /healthz` and `GET /readyz` on the listen port,
  registered before any auth middleware.
- **Config:** settings and secrets come from environment variables or platform-mounted
  files — no secrets, hostnames, public URLs or environment-specific values in source
  or Dockerfile.
- **Port:** listen port, Dockerfile `EXPOSE` and the VibeHub service port agree
  (read `PORT` from env if you like, with the stack's conventional port as fallback).
- **Disk is temporary:** a restart wipes local files. Uploads, sessions and job state
  go to a linked component (object storage, Redis, Postgres).
- **Reconnect:** after a component restart, reconnect through its injected URL — do not
  keep a broken client or a cached IP.
- **Runs on several instances:** scheduled/background work must run once (lock or a
  single worker), not once per instance.
- **Shutdown:** on `SIGTERM`, stop accepting work, finish in-flight requests, close clients.
- **Dependencies:** commit the lock file; the Dockerfile installs exactly what it pins.
  Every build then gets the same versions, and VibeHub can show the full dependency tree
  (direct and transitive) of what runs — without one, versions drift between builds.
- **Login:** browser sign-in goes through the VibeHub login proxy (`VK_*` env) — no
  hand-written OAuth / MSAL flow. Do not set platform-reserved env names yourself.
- **Portability:** drive every integration through env so the app also starts off
  VibeHub (feature off or local fallback when a capability is absent).

## Project — must

- Turkish is the default language; every UI string exists in both `tr` and `en` (`i18n.go`).
- The footer always shows "Unofficial student demo. Not affiliated with Okan University."
- The app starts and every page renders with **no** env vars set (AI, mail and SSO show as off).
- `/app` shows only whether a variable is set — never its value.
- Fonts, scripts, styles and images are served from `web/static/` (CSP `'self'` only).
- Shutdown grace period stays 20 s; image stays `golang:1.26-alpine` → `alpine:3.21`, `USER 65532`.
- Coverage stays ≥ 80% (`pipeline.sh test`).
- Cookies are always `Secure`, `HttpOnly`, `SameSite=Lax`; redirects go only to fixed paths, never to a value taken from the request (gosec G124 / G710).

## Project — must not

- Commit secrets (`.env`, `.local.env`, keys, tokens) or embed them in git remotes or docs
- Print tokens or the contents of `.local.env` in logs, chat or command output
- Treat local or AI Workspace file edits as a platform deploy
- Treat `.vibehub/samples/` as the deployable application, or `COPY` from it in the Dockerfile
- Use the official university logo or present the site as official

## Non-goals (for now)

- Storing user data; accounts; uploads
