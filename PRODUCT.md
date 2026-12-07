# Product

> Team-owned product intent. Written in English (the vibe-coder's choice).
> Agents: record business rules the vibe-coder states in chat here, and
> update the matching `docs/FEATURES.md` row in the same change-set.

## What this is

**TraceBoard** is a web application that tracks requirements, sprints and tests in one place
(CENG413 term project). The manager opens projects and epics, the business analyst writes
functional requirements with acceptance criteria, and the QA analyst writes and runs test cases
linked to those requirements. As soon as a test result is entered, the status of the
requirement and the sprint updates.

Traceability: epic → requirement → test case → step → result.

## Who it is for

- Manager / PM: projects, epics (with priority), sprints and sprint scope
- Business analyst: functional requirements and acceptance criteria
- QA analyst: test cases, steps, test runs and results (with an evidence link when needed)

## Rules (agreed with the vibe-coder)

- **Status rules (from the course brief):** If any step fails, the test fails; if all steps pass, the test passes. A requirement is "verified" when all its tests pass, "failed" when any of them fails, and "waiting for tests" while a test has not run yet (or the requirement has no tests).
- **Latest run counts:** A test's status comes from its most recent run.
- **Live status:** When QA enters a result, the requirement and the sprint board change right away; the board refreshes itself every 5 seconds.
- **History:** Every run keeps the steps as they were at that moment; editing steps later does not change past runs. History is kept forever and shown 50 runs per page.
- **Archive:** An archived project is hidden from the list and becomes read-only; it can be reopened.
- **Closed sprint:** The scope of a closed sprint cannot change; the sprint can be reopened.
- **UI language:** English.
- **Technical:** The app is stateless; data lives in PostgreSQL on VibeHub. Without `DATABASE_URL` it runs in in-memory demo mode (data is lost on restart).
- **Approval:** Every commit, push, build and deploy needs the vibe-coder's approval.

## Out of scope (for now)

- Sign-in and per-project roles (optional in the brief; not planned)
- Uploading evidence files (evidence is a link for now)
- AI features (optional)
