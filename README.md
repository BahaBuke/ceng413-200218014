# TraceBoard

A tracker for requirements, sprints and tests, built as the CENG413 term project.

**Student:** Baha Büke (200218014) · **Repository:** https://github.com/BahaBuke/ceng413-200218014
**Deployed on:** VibeHub (Okan University) · https://ceng413-200218014-traceboard.okan-uni.atptech.services

TraceBoard follows a piece of work from the plan to the test result:

```
project → epic → requirement → test case → step → run → result
```

A manager plans epics and sprints, a business analyst writes requirements with acceptance
criteria, and a QA analyst writes test cases, runs them and records each step's result. The
requirement's status and the sprint board update as soon as a result is entered.

## Features

| Area | What you can do |
|------|-----------------|
| Projects | Create, edit, archive (read-only) and reopen projects |
| Epics | Create and edit epics with a priority (Low, Medium, High, Critical) |
| Requirements | Write requirements with acceptance criteria; filter by epic, sprint, status and text |
| Test cases | Link tests to requirements; add, edit, reorder and delete steps; copy a test case |
| Sprints | Plan a sprint (goal, dates), add or remove requirements, move it planned → active → closed |
| Test runs | Start a run, mark each step passed / failed / not run, add the actual result and an evidence link |
| Live board | The sprint board has three columns and refreshes itself every 5 seconds |
| History | Every run of a project, newest first, 50 per page; each run keeps its steps as they were |

The full list, numbered FR-01 to FR-24, is in [`docs/FEATURES.md`](docs/FEATURES.md).

### Status rules

- **Test:** failed if any step failed; passed when every step passed; otherwise in progress or not run.
- **Requirement:** verified when all its tests passed; failed when any test failed; otherwise waiting for tests.
- The **latest run** of a test decides its status. Statuses are computed on every request, never stored.

## Run locally

Without a database the app starts in **demo mode** with an in-memory store (data is lost on restart).

With Docker (no Go installation needed):

```bash
docker build -t traceboard .
docker run --rm -p 8080:8080 traceboard
```

With Go 1.26.12 or newer:

```bash
go run .
```

Then open http://localhost:8080.

To keep data, point it at PostgreSQL. The tables are created on the first start:

```bash
DATABASE_URL=postgres://user:password@localhost:5432/traceboard go run .
```

### Configuration

All settings come from environment variables:

| Variable | Default | Meaning |
|----------|---------|---------|
| `PORT` | `8080` | Port the server listens on |
| `DATABASE_URL` | empty | PostgreSQL connection string; empty means demo mode |
| `DB_POOL_MAX` | `5` | Database connections per instance (1–100) |
| `GOMEMLIMIT` | 80% of the container limit | Go memory limit |

## Demo scenario

1. Create a project, an epic and a requirement.
2. Create a test case linked to the requirement and add two steps.
3. Create a sprint, add the requirement and set the sprint to **active**.
4. Open the sprint board: the requirement is in **Waiting for tests**.
5. Start a run of the test, pass the first step and **fail** the second.
6. Watch the board: the requirement moves to **Failed** within 5 seconds.

## Tests and quality gate

```bash
go test ./...                                   # unit and web tests, in-memory store
TEST_DATABASE_URL=postgres://user@localhost/traceboard_test go test ./...   # also against PostgreSQL
./pipeline.sh                                   # full quality gate
```

`pipeline.sh` runs the same stages as GitHub Actions on every push:

| Stage | Tool |
|-------|------|
| lint | `gofmt`, `go vet` |
| test | `go test -race`, coverage must be at least 80% |
| sast | `gosec` |
| secrets | pattern scan of tracked files |
| deps | `govulncheck` |
| docker | Dockerfile rules (pinned base image, non-root user, health check) |

The PostgreSQL and in-memory stores share one conformance test suite
(`internal/store/storetest`), so both behave the same.

## Project structure

```
main.go                     start-up: configuration, database connection, HTTP server, shutdown
internal/trace/             domain model and status rules (status.go)
internal/store/             Store interface
  memstore/                 in-memory implementation (demo mode, tests)
  pgstore/                  PostgreSQL implementation and schema.sql
  storetest/                shared tests for both stores
internal/web/               HTTP handlers, HTML templates, CSS, JavaScript
docs/                       features, architecture, decisions, invariants
pipeline.sh                 local quality gate
.github/workflows/ci.yml    the same gate on GitHub Actions
```

## Deployment

VibeHub builds the `main` branch from GitHub with the `Dockerfile`, scans the image and runs
it next to a PostgreSQL component that provides `DATABASE_URL`. `GET /healthz` is the liveness
check and `GET /readyz` checks the database. Architecture notes are in
[`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) and design decisions in
[`docs/DECISIONS.md`](docs/DECISIONS.md).

## AI use log

I developed TraceBoard with **Claude** (Anthropic) as an AI pair programmer. Claude wrote most of
the code, tests and documentation under my direction. I set the requirements and rules, made the
design and product decisions, set up GitHub and VibeHub, ran and checked the app, and approved
every commit, push, build and deploy. VibeHub's agent access (MCP) let Claude trigger builds,
deploy and read logs only after my approval.

### My role

- Gave the brief: the term project slides, the course's VibeHub sample prompt and my earlier homework (HW-1 to HW-3).
- Decided the product rules: English UI, the status rules from the brief, archive and closed-sprint behaviour, no comment lines in code.
- Set up the GitHub repository and the VibeHub project; after the first project was rejected, I recreated it from the GitHub repository.
- Ran the app on my own computer with Docker and checked the deployed version on VibeHub.
- Chose which findings of VibeHub's "Assess my project" review to fix, and in what order.
- Decided to publish the site without sign-in, because sign-in is optional in the brief and the platform has no SSO provider for this service.

### What I changed in the AI's output

| What the AI produced | What I changed or decided |
|----------------------|---------------------------|
| Code with explanatory comment lines | Asked for code without comment lines; explanations go to me directly |
| The Okan showcase sample (Turkish by default, PCB look) | Replaced it with TraceBoard, the term project; UI in English only |
| `PRODUCT.md` and feature summaries in Turkish | Had them rewritten in English |
| A plan of seven fixes from the VibeHub assessment | Picked six and the order; skipped the optional seventh |
| A proposal to add sign-in through the platform | Dropped it: sign-in is optional and the platform has no SSO; published the site without sign-in |
| An AI use log that only listed what the AI did | Asked for this section and for my role to be described accurately |
| Market listing copy | Reviewed the draft before it was saved |

### Sessions

| Date | Work |
|------|------|
| 2026-12-05 | Quality pipeline (`pipeline.sh`, GitHub Actions) carried over from HW-3; VibeHub project set-up; the Okan sample replaced by TraceBoard; FR-01 to FR-24; PostgreSQL schema; tests; first deploy |
| 2026-12-07 | VibeHub assessment; fixes: only the latest run per test is loaded and history is paged, `DB_POOL_MAX`, `GOMEMLIMIT`, faster `/readyz`; publishing on the web; product docs translated to English |

### Mistakes that were caught

| Problem | How it was caught | Fix |
|---------|-------------------|-----|
| Request data written to the error log (log injection, gosec G706) | `pipeline.sh` sast stage | Log only the error |
| Cookie flags and redirect target (gosec G124, G710) | sast stage | Always-secure cookies, redirects only to fixed paths |
| Vulnerable `golang.org/x/text` (GO-2026-6629) | `govulncheck` (deps stage) | Upgraded to v0.41.0; the module checksums were produced on my computer with Docker, not typed in by the AI |
| Possible integer overflow when reading `DB_POOL_MAX` (gosec G109) | GitHub Actions turned red | Parse the value as a 32-bit integer |
| Go 1.26.11 standard library vulnerabilities GO-2026-7052, -7039, -7037, published after the release | `govulncheck` on GitHub Actions | Go pinned to 1.26.12 in the Dockerfile and CI |
| Every page loaded all test runs (memory grows with history) | VibeHub assessment | Load only the latest run per test; page the history |
| `/readyz` waited 2 s while the platform probe gives up after 1 s | VibeHub assessment | 800 ms timeout |
| Unwanted session link in a commit message | Review of the commit history | History rewritten without it |

### How the AI output was checked

- Tests run against both the in-memory store and a real PostgreSQL database; coverage is about 92%.
- Every push runs gofmt, go vet, the race-detector tests, gosec, a secret scan, govulncheck and the Dockerfile rules on GitHub Actions.
- VibeHub scans each build (secrets, SAST, dependencies, image); the latest build had no findings.
- Every commit, push, build and deploy was made with my approval.
