CREATE TABLE IF NOT EXISTS projects (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    archived    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS epics (
    id          BIGSERIAL PRIMARY KEY,
    project_id  BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    priority    INT NOT NULL CHECK (priority BETWEEN 1 AND 4),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sprints (
    id         BIGSERIAL PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    goal       TEXT NOT NULL DEFAULT '',
    start_date DATE,
    end_date   DATE,
    state      TEXT NOT NULL DEFAULT 'planned' CHECK (state IN ('planned', 'active', 'closed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS requirements (
    id                  BIGSERIAL PRIMARY KEY,
    project_id          BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    epic_id             BIGINT NOT NULL REFERENCES epics(id) ON DELETE CASCADE,
    sprint_id           BIGINT REFERENCES sprints(id) ON DELETE SET NULL,
    title               TEXT NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    acceptance_criteria TEXT NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS test_cases (
    id          BIGSERIAL PRIMARY KEY,
    project_id  BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS test_case_requirements (
    test_case_id   BIGINT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    requirement_id BIGINT NOT NULL REFERENCES requirements(id) ON DELETE CASCADE,
    PRIMARY KEY (test_case_id, requirement_id)
);

CREATE TABLE IF NOT EXISTS test_steps (
    id           BIGSERIAL PRIMARY KEY,
    test_case_id BIGINT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    position     INT NOT NULL,
    action       TEXT NOT NULL,
    expected     TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS test_runs (
    id           BIGSERIAL PRIMARY KEY,
    test_case_id BIGINT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    sprint_id    BIGINT REFERENCES sprints(id) ON DELETE SET NULL,
    executed_by  TEXT NOT NULL DEFAULT '',
    started_at   TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE IF NOT EXISTS run_steps (
    run_id   BIGINT NOT NULL REFERENCES test_runs(id) ON DELETE CASCADE,
    position INT NOT NULL,
    step_id  BIGINT NOT NULL,
    action   TEXT NOT NULL,
    expected TEXT NOT NULL DEFAULT '',
    outcome  TEXT NOT NULL DEFAULT 'not_run' CHECK (outcome IN ('not_run', 'passed', 'failed')),
    actual   TEXT NOT NULL DEFAULT '',
    evidence TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (run_id, position)
);

CREATE INDEX IF NOT EXISTS epics_project_idx ON epics (project_id);
CREATE INDEX IF NOT EXISTS sprints_project_idx ON sprints (project_id);
CREATE INDEX IF NOT EXISTS requirements_project_idx ON requirements (project_id);
CREATE INDEX IF NOT EXISTS test_cases_project_idx ON test_cases (project_id);
CREATE INDEX IF NOT EXISTS test_steps_case_idx ON test_steps (test_case_id, position);
CREATE INDEX IF NOT EXISTS test_runs_case_idx ON test_runs (test_case_id, started_at DESC);
CREATE INDEX IF NOT EXISTS test_runs_sprint_idx ON test_runs (sprint_id, started_at DESC);
