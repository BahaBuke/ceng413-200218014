# Decisions

> Lasting tradeoffs only — newest first. Record one when you choose an auth approach,
> a storage model, a library over the platform default, or anything a later session
> could undo by accident. Supersede old entries instead of stacking essays.

### 2026-12-07 — Test run history is kept forever; schema changes stay additive

- **Context:** `test_runs` and `run_steps` grow with every run (assessment finding D1). History is a feature (FR-24).
- **Decision:** Keep every run; no retention job. Pages read only the latest run per test, run lists are capped and history is paged by 50. `schema.sql` is applied at every start under an advisory lock and only adds tables, columns and indexes (`IF NOT EXISTS`), so old and new versions can run side by side during a rolling update.
- **Consequences:** Storage grows slowly (a run with five steps is about 1 KB). The first change that renames, drops or rewrites a column must switch to versioned migrations (VibeHub pack `app-database-migrations`) instead of editing `schema.sql`.
- **Status:** accepted

### 2026-12-05 — Statuses are computed, not stored

- **Context:** The brief asks for live status: a QA result must show on the requirement and the sprint at once.
- **Decision:** Store only step outcomes. `internal/trace.Evaluate` derives test, requirement and sprint status on every read. The latest run of a test decides its status.
- **Consequences:** No status can go stale or disagree between pages. Pages read only the latest run per test (`LatestRuns`), so per-request cost does not grow with history; run lists are capped (50 on test and sprint pages) and history is paged by 50.
- **Status:** accepted

### 2026-12-05 — A run keeps a snapshot of its steps

- **Context:** Steps can be edited or deleted after a run.
- **Decision:** `run_steps` copies action and expected result when the run starts.
- **Consequences:** History stays readable and honest. A run started before a step was added does not include it.
- **Status:** accepted

### 2026-12-05 — One store interface, two implementations, one shared test suite

- **Context:** Tests should run without a database, production uses PostgreSQL.
- **Decision:** `store.Store` with `memstore` and `pgstore`; `storetest` runs the same cases against both (PostgreSQL when `TEST_DATABASE_URL` is set; CI always sets it).
- **Consequences:** Every storage change goes into both stores and the shared suite.
- **Status:** accepted

### 2026-12-05 — pgx v5 is the only dependency

- **Context:** The app needs a PostgreSQL driver; everything else is standard library.
- **Decision:** `github.com/jackc/pgx/v5` v5.10.0 (the version in the platform's Go sample, SCA-clean there).
- **Consequences:** Go 1.25+ is required to build; the image uses Go 1.26.
- **Status:** accepted

### 2026-12-05 — English UI, no login yet

- **Context:** Course material is English; roles and login are optional in the brief.
- **Decision:** English-only UI. No authentication (optional in the brief); the executor's name is a free-text field remembered in a cookie. On 2026-12-07 the vibe-coder published the service on the web and chose not to add sign-in.
- **Consequences:** Anyone who has the address can read and edit. Turn off Web traffic in VibeHub when the site should not be reachable.
- **Status:** accepted

### 2026-12-05 — Scanner tools are installed at their latest version

- **Context:** `gosec` and `govulncheck` run in `pipeline.sh` and CI. Pinning them freezes their rules and vulnerability data.
- **Decision:** Install with `@latest` (same choice as the Week 8 lab's dev tools). Application dependencies stay pinned in `go.mod`/`go.sum`, and GitHub Actions are pinned to major versions.
- **Consequences:** A scan can turn red without a code change; that is intended.
- **Status:** accepted

### 2026-12-05 — Superseded: Okan showcase site

- **Context:** The repository first held the instructor's sample prompt (Okan University showcase site).
- **Decision:** Replaced by the term project, TraceBoard. The quality pipeline, Dockerfile rules and probes were kept.
- **Status:** superseded
