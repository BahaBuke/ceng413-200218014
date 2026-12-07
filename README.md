# TraceBoard

A tracker for requirements, sprints and tests (CENG413 term project). Epics → requirements →
test cases → steps → results, with live requirement and sprint status.

## Run

```bash
go run .                                    # http://localhost:8080, in-memory demo data
DATABASE_URL=postgres://user@host/db go run .   # with PostgreSQL (tables are created at start)
docker build -t traceboard . && docker run --rm -p 8080:8080 -e DATABASE_URL traceboard
```

## Test

```bash
./pipeline.sh                               # lint, test (≥80% coverage), sast, secrets, deps, docker
TEST_DATABASE_URL=postgres://user@host/test ./pipeline.sh test   # also runs the PostgreSQL store tests
```

Settings come only from environment variables: `PORT` (default 8080), `DATABASE_URL` and `DB_POOL_MAX` (connections per instance, 1–100, default 5).
