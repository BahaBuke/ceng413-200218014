# Okan CENG showcase (CENG413 term project)

Unofficial student demo. Not affiliated with Okan University.

```bash
go run .                                                    # http://localhost:8080 (PORT to change)
./pipeline.sh                                               # quality gate: lint, test, sast, secrets, deps, docker
docker build -t okan-showcase . && docker run --rm -p 8080:8080 okan-showcase
```

All settings come from environment variables (names in `docs/ARCHITECTURE.md`); without them
the site still runs and shows AI chat, mail and sign-in as not configured.
