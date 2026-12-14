# Features

> Thin capability index for agents — **one line per capability**.
> New or changed capability → add/update one row in the same change-set as the code.
> `ssot` = the code path that is the source of truth (not a doc essay).
> Everything in this file is English.

The FR numbering follows the five blocks on slide 5 of the term project briefing (FR-01–04 project
and epic, 05–08 requirements, 09–13 test cases, 14–17 sprint, 18–24 execution and live status).
The course gives no separate FR text; checked against the slides on 2026-12-14.

| id | status | summary | path | depends_on | conflicts_with | ssot |
|----|--------|---------|------|------------|----------------|------|
| FR-01 | shipped | Create a project | `POST /projects` | — | — | `internal/web/handlers.go` |
| FR-02 | shipped | Edit a project | `POST /projects/{id}` | FR-01 | — | `internal/web/handlers.go` |
| FR-03 | shipped | Archive / reopen a project; archived projects are read-only | `POST /projects/{id}/archive` | FR-01 | — | `internal/web/handlers.go` `writableProject` |
| FR-04 | shipped | Create/edit epics with priority (Low–Critical), sorted by priority | `/projects/{id}#epics`, `/epics/{id}` | FR-01 | — | `internal/trace/model.go` `Priority` |
| FR-05 | shipped | Requirement under an epic, with acceptance criteria | `POST /projects/{id}/requirements` | FR-04 | — | `internal/web/handlers.go` |
| FR-06 | shipped | Edit a requirement (including moving it to another epic) | `POST /requirements/{id}` | FR-05 | — | `internal/web/handlers.go` |
| FR-07 | shipped | Filter requirements by epic, sprint, status and text | `GET /projects/{id}/requirements` | FR-05 | — | `internal/web/views.go` `Filter` |
| FR-08 | shipped | See the tests linked to a requirement and their latest results | `GET /requirements/{id}` | FR-09 | — | `internal/web/views.go` `TestsFor` |
| FR-09 | shipped | Create a test case and link it to requirements | `POST /projects/{id}/tests` | FR-05 | — | `internal/store/store.go` |
| FR-10 | shipped | Ordered test steps: add, edit, move up/down, delete | `/tests/{id}#steps`, `/steps/{id}` | FR-09 | — | `internal/store/*/` `MoveStep`, `DeleteStep` |
| FR-11 | shipped | Edit a test case | `POST /tests/{id}` | FR-09 | — | `internal/web/handlers.go` |
| FR-12 | shipped | Change test–requirement links | `POST /tests/{id}/links` | FR-09 | — | `SetTestCaseLinks` |
| FR-13 | shipped | Copy a test case (steps and links, not history) | `POST /tests/{id}/copy` | FR-10 | — | `CopyTestCase` |
| FR-14 | shipped | Create/edit a sprint (name, goal, dates) | `/projects/{id}/sprints`, `/sprints/{id}` | FR-01 | — | `internal/web/handlers.go` `readSprint` |
| FR-15 | shipped | Add a requirement to a sprint (including moving it from another sprint) | `POST /sprints/{id}/requirements` | FR-14 | — | `changeScope` |
| FR-16 | shipped | Remove a requirement from a sprint | `POST /sprints/{id}/requirements/{rid}/remove` | FR-15 | — | `changeScope` |
| FR-17 | shipped | Sprint states: planned → active → closed (can reopen); a closed sprint's scope is frozen | `POST /sprints/{id}/state` | FR-14 | — | `internal/trace/model.go` `CanMoveTo` |
| FR-18 | shipped | Start a test run (with sprint and executor); snapshot of the steps | `POST /tests/{id}/runs` | FR-10 | — | `StartRun` |
| FR-19 | shipped | Step result: passed / failed / not run, actual result, evidence link | `POST /runs/{id}/steps/{pos}` | FR-18 | — | `SetStepOutcome` |
| FR-20 | shipped | Derived test result (a step fails → test fails; all pass → test passes) | everywhere | FR-19 | — | `internal/trace/status.go` `RunStatus` |
| FR-21 | shipped | Derived requirement status: verified / failed / waiting for tests | everywhere | FR-20 | — | `internal/trace/status.go` `RequirementStatusOf` |
| FR-22 | shipped | Live status: requirement and sprint progress change as soon as a result is entered | `/requirements/{id}`, `/sprints/{id}` | FR-21 | — | `internal/trace/status.go` `Evaluate` |
| FR-23 | shipped | Sprint board (3 columns), refreshes itself every 5 s | `GET /sprints/{id}` | FR-22 | — | `internal/web/templates/sprint.html`, `static/js/live.js` |
| FR-24 | shipped | History: all runs of a project, newest first, 50 per page; test and sprint pages show the latest 50 | `/projects/{id}/history?page=N`, `/tests/{id}` | FR-18 | — | `ListRuns(RunQuery)` |
| probes | shipped | `/healthz` always 200; `/readyz` pings the database (800 ms) | `/healthz`, `/readyz` | — | — | `internal/web/server.go` |
| pipeline | shipped | Quality gate: lint, test (≥80%, including PostgreSQL), sast, secrets, deps, docker | `pipeline.sh`, `.github/workflows/ci.yml` | — | — | `pipeline.sh` |

## Status values

`planned` · `wip` · `shipped` · `deprecated`
