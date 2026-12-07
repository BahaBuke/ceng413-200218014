package pgstore

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"traceboard/internal/store"
	"traceboard/internal/trace"
)

//go:embed schema.sql
var schema string

const migrationLock = 413_2026

type Store struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, url string, maxConns int32) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("database url: %w", err)
	}
	cfg.MaxConns = max(maxConns, 1)
	cfg.HealthCheckPeriod = 30 * time.Second
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	s := &Store{pool: pool}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) migrate(ctx context.Context) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrationLock); err != nil {
		return err
	}
	defer func() {
		if _, err := conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", migrationLock); err != nil {
			log.Printf("migrate: unlock: %v", err)
		}
	}()
	if _, err := conn.Exec(ctx, schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return trace.ErrNotFound
	}
	return err
}

func affected(tag interface{ RowsAffected() int64 }, err error) error {
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return trace.ErrNotFound
	}
	return nil
}

func utc(t time.Time) time.Time { return t.UTC() }

func dateOrNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return &d
}

func dateValue(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func idOrNil(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

func idValue(id *int64) int64 {
	if id == nil {
		return 0
	}
	return *id
}

func (s *Store) exists(ctx context.Context, q pgx.Tx, query string, args ...any) (bool, error) {
	var ok bool
	var err error
	if q != nil {
		err = q.QueryRow(ctx, query, args...).Scan(&ok)
	} else {
		err = s.pool.QueryRow(ctx, query, args...).Scan(&ok)
	}
	return ok, err
}

const (
	projectExists    = "SELECT EXISTS (SELECT 1 FROM projects WHERE id = $1)"
	epicInProject    = "SELECT EXISTS (SELECT 1 FROM epics WHERE id = $1 AND project_id = $2)"
	sprintInProject  = "SELECT EXISTS (SELECT 1 FROM sprints WHERE id = $1 AND project_id = $2)"
	testCaseExists   = "SELECT EXISTS (SELECT 1 FROM test_cases WHERE id = $1)"
	testCaseHasSteps = "SELECT EXISTS (SELECT 1 FROM test_steps WHERE test_case_id = $1)"
)

func (s *Store) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, fn)
}

func (s *Store) CreateProject(ctx context.Context, p trace.Project) (trace.Project, error) {
	err := s.pool.QueryRow(ctx,
		"INSERT INTO projects (name, description) VALUES ($1, $2) RETURNING id, archived, created_at",
		p.Name, p.Description).Scan(&p.ID, &p.Archived, &p.CreatedAt)
	p.CreatedAt = utc(p.CreatedAt)
	return p, err
}

func (s *Store) UpdateProject(ctx context.Context, p trace.Project) error {
	return affected(s.pool.Exec(ctx, "UPDATE projects SET name = $2, description = $3 WHERE id = $1", p.ID, p.Name, p.Description))
}

func (s *Store) SetProjectArchived(ctx context.Context, id int64, archived bool) error {
	return affected(s.pool.Exec(ctx, "UPDATE projects SET archived = $2 WHERE id = $1", id, archived))
}

const projectCols = "id, name, description, archived, created_at"

func scanProject(row pgx.Row) (trace.Project, error) {
	var p trace.Project
	err := row.Scan(&p.ID, &p.Name, &p.Description, &p.Archived, &p.CreatedAt)
	p.CreatedAt = utc(p.CreatedAt)
	return p, err
}

func (s *Store) GetProject(ctx context.Context, id int64) (trace.Project, error) {
	p, err := scanProject(s.pool.QueryRow(ctx, "SELECT "+projectCols+" FROM projects WHERE id = $1", id))
	return p, notFound(err)
}

func (s *Store) ListProjects(ctx context.Context) ([]trace.Project, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+projectCols+" FROM projects ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (trace.Project, error) { return scanProject(r) })
}

func (s *Store) CreateEpic(ctx context.Context, e trace.Epic) (trace.Epic, error) {
	ok, err := s.exists(ctx, nil, projectExists, e.ProjectID)
	if err != nil {
		return e, err
	}
	if !ok {
		return e, trace.ErrNotFound
	}
	if !e.Priority.Valid() {
		return e, trace.ErrInvalid
	}
	err = s.pool.QueryRow(ctx,
		"INSERT INTO epics (project_id, title, description, priority) VALUES ($1, $2, $3, $4) RETURNING id, created_at",
		e.ProjectID, e.Title, e.Description, int(e.Priority)).Scan(&e.ID, &e.CreatedAt)
	e.CreatedAt = utc(e.CreatedAt)
	return e, err
}

func (s *Store) UpdateEpic(ctx context.Context, e trace.Epic) error {
	if !e.Priority.Valid() {
		if _, err := s.GetEpic(ctx, e.ID); err != nil {
			return err
		}
		return trace.ErrInvalid
	}
	return affected(s.pool.Exec(ctx, "UPDATE epics SET title = $2, description = $3, priority = $4 WHERE id = $1",
		e.ID, e.Title, e.Description, int(e.Priority)))
}

const epicCols = "id, project_id, title, description, priority, created_at"

func scanEpic(row pgx.Row) (trace.Epic, error) {
	var e trace.Epic
	var prio int
	err := row.Scan(&e.ID, &e.ProjectID, &e.Title, &e.Description, &prio, &e.CreatedAt)
	e.Priority, e.CreatedAt = trace.Priority(prio), utc(e.CreatedAt)
	return e, err
}

func (s *Store) GetEpic(ctx context.Context, id int64) (trace.Epic, error) {
	e, err := scanEpic(s.pool.QueryRow(ctx, "SELECT "+epicCols+" FROM epics WHERE id = $1", id))
	return e, notFound(err)
}

func (s *Store) ListEpics(ctx context.Context, projectID int64) ([]trace.Epic, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+epicCols+" FROM epics WHERE project_id = $1 ORDER BY priority DESC, id", projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (trace.Epic, error) { return scanEpic(r) })
}

func (s *Store) CreateRequirement(ctx context.Context, r trace.Requirement) (trace.Requirement, error) {
	ok, err := s.exists(ctx, nil, projectExists, r.ProjectID)
	if err != nil {
		return r, err
	}
	if !ok {
		return r, trace.ErrNotFound
	}
	if ok, err = s.exists(ctx, nil, epicInProject, r.EpicID, r.ProjectID); err != nil {
		return r, err
	} else if !ok {
		return r, trace.ErrInvalid
	}
	r.SprintID = 0
	err = s.pool.QueryRow(ctx,
		`INSERT INTO requirements (project_id, epic_id, title, description, acceptance_criteria)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at`,
		r.ProjectID, r.EpicID, r.Title, r.Description, r.AcceptanceCriteria).Scan(&r.ID, &r.CreatedAt, &r.UpdatedAt)
	r.CreatedAt, r.UpdatedAt = utc(r.CreatedAt), utc(r.UpdatedAt)
	return r, err
}

func (s *Store) UpdateRequirement(ctx context.Context, r trace.Requirement) error {
	cur, err := s.GetRequirement(ctx, r.ID)
	if err != nil {
		return err
	}
	if ok, err := s.exists(ctx, nil, epicInProject, r.EpicID, cur.ProjectID); err != nil {
		return err
	} else if !ok {
		return trace.ErrInvalid
	}
	return affected(s.pool.Exec(ctx,
		`UPDATE requirements SET epic_id = $2, title = $3, description = $4, acceptance_criteria = $5, updated_at = clock_timestamp()
		 WHERE id = $1`, r.ID, r.EpicID, r.Title, r.Description, r.AcceptanceCriteria))
}

const reqCols = "id, project_id, epic_id, sprint_id, title, description, acceptance_criteria, created_at, updated_at"

func scanRequirement(row pgx.Row) (trace.Requirement, error) {
	var r trace.Requirement
	var sprint *int64
	err := row.Scan(&r.ID, &r.ProjectID, &r.EpicID, &sprint, &r.Title, &r.Description, &r.AcceptanceCriteria, &r.CreatedAt, &r.UpdatedAt)
	r.SprintID, r.CreatedAt, r.UpdatedAt = idValue(sprint), utc(r.CreatedAt), utc(r.UpdatedAt)
	return r, err
}

func (s *Store) GetRequirement(ctx context.Context, id int64) (trace.Requirement, error) {
	r, err := scanRequirement(s.pool.QueryRow(ctx, "SELECT "+reqCols+" FROM requirements WHERE id = $1", id))
	return r, notFound(err)
}

func (s *Store) ListRequirements(ctx context.Context, projectID int64) ([]trace.Requirement, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+reqCols+" FROM requirements WHERE project_id = $1 ORDER BY id", projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (trace.Requirement, error) { return scanRequirement(r) })
}

func (s *Store) SetRequirementSprint(ctx context.Context, requirementID, sprintID int64) error {
	r, err := s.GetRequirement(ctx, requirementID)
	if err != nil {
		return err
	}
	if sprintID != 0 {
		ok, err := s.exists(ctx, nil, sprintInProject, sprintID, r.ProjectID)
		if err != nil {
			return err
		}
		if !ok {
			return trace.ErrInvalid
		}
	}
	return affected(s.pool.Exec(ctx, "UPDATE requirements SET sprint_id = $2 WHERE id = $1", requirementID, idOrNil(sprintID)))
}

func uniqueSorted(ids []int64) []int64 {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}

func (s *Store) linksValid(ctx context.Context, tx pgx.Tx, projectID int64, ids []int64) (bool, error) {
	if len(ids) == 0 {
		return true, nil
	}
	var n int
	err := tx.QueryRow(ctx, "SELECT count(*) FROM requirements WHERE project_id = $1 AND id = ANY($2)", projectID, ids).Scan(&n)
	return n == len(ids), err
}

func replaceLinks(ctx context.Context, tx pgx.Tx, testCaseID int64, ids []int64) error {
	if _, err := tx.Exec(ctx, "DELETE FROM test_case_requirements WHERE test_case_id = $1", testCaseID); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx,
		"INSERT INTO test_case_requirements (test_case_id, requirement_id) SELECT $1, unnest($2::bigint[])", testCaseID, ids)
	return err
}

func (s *Store) CreateTestCase(ctx context.Context, t trace.TestCase) (trace.TestCase, error) {
	t.RequirementIDs = uniqueSorted(t.RequirementIDs)
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		ok, err := s.exists(ctx, tx, projectExists, t.ProjectID)
		if err != nil {
			return err
		}
		if !ok {
			return trace.ErrNotFound
		}
		if ok, err = s.linksValid(ctx, tx, t.ProjectID, t.RequirementIDs); err != nil {
			return err
		} else if !ok {
			return trace.ErrInvalid
		}
		if err := tx.QueryRow(ctx,
			"INSERT INTO test_cases (project_id, title, description) VALUES ($1, $2, $3) RETURNING id, created_at, updated_at",
			t.ProjectID, t.Title, t.Description).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return err
		}
		return replaceLinks(ctx, tx, t.ID, t.RequirementIDs)
	})
	t.CreatedAt, t.UpdatedAt = utc(t.CreatedAt), utc(t.UpdatedAt)
	return t, err
}

func (s *Store) UpdateTestCase(ctx context.Context, t trace.TestCase) error {
	return affected(s.pool.Exec(ctx,
		"UPDATE test_cases SET title = $2, description = $3, updated_at = clock_timestamp() WHERE id = $1", t.ID, t.Title, t.Description))
}

const testCols = `t.id, t.project_id, t.title, t.description, t.created_at, t.updated_at,
	COALESCE(array_agg(l.requirement_id ORDER BY l.requirement_id) FILTER (WHERE l.requirement_id IS NOT NULL), '{}')`

func scanTestCase(row pgx.Row) (trace.TestCase, error) {
	var t trace.TestCase
	err := row.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.CreatedAt, &t.UpdatedAt, &t.RequirementIDs)
	t.CreatedAt, t.UpdatedAt = utc(t.CreatedAt), utc(t.UpdatedAt)
	return t, err
}

func (s *Store) GetTestCase(ctx context.Context, id int64) (trace.TestCase, error) {
	t, err := scanTestCase(s.pool.QueryRow(ctx, "SELECT "+testCols+` FROM test_cases t
		LEFT JOIN test_case_requirements l ON l.test_case_id = t.id WHERE t.id = $1 GROUP BY t.id`, id))
	return t, notFound(err)
}

func (s *Store) ListTestCases(ctx context.Context, projectID int64) ([]trace.TestCase, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+testCols+` FROM test_cases t
		LEFT JOIN test_case_requirements l ON l.test_case_id = t.id WHERE t.project_id = $1 GROUP BY t.id ORDER BY t.id`, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (trace.TestCase, error) { return scanTestCase(r) })
}

func (s *Store) SetTestCaseLinks(ctx context.Context, testCaseID int64, requirementIDs []int64) error {
	ids := uniqueSorted(requirementIDs)
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var projectID int64
		if err := tx.QueryRow(ctx, "SELECT project_id FROM test_cases WHERE id = $1 FOR UPDATE", testCaseID).Scan(&projectID); err != nil {
			return notFound(err)
		}
		if ok, err := s.linksValid(ctx, tx, projectID, ids); err != nil {
			return err
		} else if !ok {
			return trace.ErrInvalid
		}
		if _, err := tx.Exec(ctx, "UPDATE test_cases SET updated_at = clock_timestamp() WHERE id = $1", testCaseID); err != nil {
			return err
		}
		return replaceLinks(ctx, tx, testCaseID, ids)
	})
}

func (s *Store) CopyTestCase(ctx context.Context, id int64) (trace.TestCase, error) {
	var newID int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var title string
		if err := tx.QueryRow(ctx, "SELECT title FROM test_cases WHERE id = $1", id).Scan(&title); err != nil {
			return notFound(err)
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO test_cases (project_id, title, description)
			 SELECT project_id, $2, description FROM test_cases WHERE id = $1 RETURNING id`,
			id, trace.Clean("Copy of "+title, 200)).Scan(&newID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO test_case_requirements (test_case_id, requirement_id)
			 SELECT $2, requirement_id FROM test_case_requirements WHERE test_case_id = $1`, id, newID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO test_steps (test_case_id, position, action, expected)
			 SELECT $2, position, action, expected FROM test_steps WHERE test_case_id = $1 ORDER BY position`, id, newID)
		return err
	})
	if err != nil {
		return trace.TestCase{}, err
	}
	return s.GetTestCase(ctx, newID)
}

func listSteps(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, testCaseID int64) ([]trace.Step, error) {
	rows, err := q.Query(ctx,
		"SELECT id, test_case_id, position, action, expected FROM test_steps WHERE test_case_id = $1 ORDER BY position, id", testCaseID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (trace.Step, error) {
		var st trace.Step
		err := r.Scan(&st.ID, &st.TestCaseID, &st.Position, &st.Action, &st.Expected)
		return st, err
	})
}

func (s *Store) ListSteps(ctx context.Context, testCaseID int64) ([]trace.Step, error) {
	ok, err := s.exists(ctx, nil, testCaseExists, testCaseID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, trace.ErrNotFound
	}
	return listSteps(ctx, s.pool, testCaseID)
}

func lockTestCase(ctx context.Context, tx pgx.Tx, testCaseID int64) error {
	var id int64
	return notFound(tx.QueryRow(ctx, "SELECT id FROM test_cases WHERE id = $1 FOR UPDATE", testCaseID).Scan(&id))
}

func (s *Store) AddStep(ctx context.Context, st trace.Step) (trace.Step, error) {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockTestCase(ctx, tx, st.TestCaseID); err != nil {
			return err
		}
		return tx.QueryRow(ctx,
			`INSERT INTO test_steps (test_case_id, position, action, expected)
			 SELECT $1, COALESCE(max(position), 0) + 1, $2, $3 FROM test_steps WHERE test_case_id = $1
			 RETURNING id, position`, st.TestCaseID, st.Action, st.Expected).Scan(&st.ID, &st.Position)
	})
	return st, err
}

func (s *Store) UpdateStep(ctx context.Context, st trace.Step) error {
	return affected(s.pool.Exec(ctx, "UPDATE test_steps SET action = $2, expected = $3 WHERE id = $1", st.ID, st.Action, st.Expected))
}

func stepCase(ctx context.Context, tx pgx.Tx, stepID int64) (int64, error) {
	var testCaseID int64
	if err := tx.QueryRow(ctx, "SELECT test_case_id FROM test_steps WHERE id = $1", stepID).Scan(&testCaseID); err != nil {
		return 0, notFound(err)
	}
	return testCaseID, lockTestCase(ctx, tx, testCaseID)
}

func (s *Store) DeleteStep(ctx context.Context, stepID int64) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		testCaseID, err := stepCase(ctx, tx, stepID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM test_steps WHERE id = $1", stepID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx,
			`UPDATE test_steps t SET position = n.rn FROM (
			   SELECT id, row_number() OVER (ORDER BY position, id) AS rn FROM test_steps WHERE test_case_id = $1
			 ) n WHERE t.id = n.id`, testCaseID)
		return err
	})
}

func (s *Store) MoveStep(ctx context.Context, stepID int64, delta int) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		testCaseID, err := stepCase(ctx, tx, stepID)
		if err != nil {
			return err
		}
		steps, err := listSteps(ctx, tx, testCaseID)
		if err != nil {
			return err
		}
		from := slices.IndexFunc(steps, func(st trace.Step) bool { return st.ID == stepID })
		to := from + delta
		if delta == 0 || to < 0 || to >= len(steps) {
			return nil
		}
		a, b := steps[from], steps[to]
		if _, err := tx.Exec(ctx, "UPDATE test_steps SET position = $2 WHERE id = $1", a.ID, b.Position); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE test_steps SET position = $2 WHERE id = $1", b.ID, a.Position)
		return err
	})
}

func (s *Store) CreateSprint(ctx context.Context, sp trace.Sprint) (trace.Sprint, error) {
	ok, err := s.exists(ctx, nil, projectExists, sp.ProjectID)
	if err != nil {
		return sp, err
	}
	if !ok {
		return sp, trace.ErrNotFound
	}
	sp.State = trace.SprintPlanned
	err = s.pool.QueryRow(ctx,
		`INSERT INTO sprints (project_id, name, goal, start_date, end_date, state) VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at`, sp.ProjectID, sp.Name, sp.Goal, dateOrNil(sp.StartDate), dateOrNil(sp.EndDate), string(sp.State)).
		Scan(&sp.ID, &sp.CreatedAt)
	sp.CreatedAt = utc(sp.CreatedAt)
	sp.StartDate, sp.EndDate = dateValue(dateOrNil(sp.StartDate)), dateValue(dateOrNil(sp.EndDate))
	return sp, err
}

func (s *Store) UpdateSprint(ctx context.Context, sp trace.Sprint) error {
	return affected(s.pool.Exec(ctx,
		"UPDATE sprints SET name = $2, goal = $3, start_date = $4, end_date = $5 WHERE id = $1",
		sp.ID, sp.Name, sp.Goal, dateOrNil(sp.StartDate), dateOrNil(sp.EndDate)))
}

func (s *Store) SetSprintState(ctx context.Context, id int64, state trace.SprintState) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var cur string
		if err := tx.QueryRow(ctx, "SELECT state FROM sprints WHERE id = $1 FOR UPDATE", id).Scan(&cur); err != nil {
			return notFound(err)
		}
		if !trace.SprintState(cur).CanMoveTo(state) {
			return trace.ErrInvalid
		}
		_, err := tx.Exec(ctx, "UPDATE sprints SET state = $2 WHERE id = $1", id, string(state))
		return err
	})
}

const sprintCols = "id, project_id, name, goal, start_date, end_date, state, created_at"

func scanSprint(row pgx.Row) (trace.Sprint, error) {
	var sp trace.Sprint
	var start, end *time.Time
	var state string
	err := row.Scan(&sp.ID, &sp.ProjectID, &sp.Name, &sp.Goal, &start, &end, &state, &sp.CreatedAt)
	sp.StartDate, sp.EndDate, sp.State, sp.CreatedAt = dateValue(start), dateValue(end), trace.SprintState(state), utc(sp.CreatedAt)
	return sp, err
}

func (s *Store) GetSprint(ctx context.Context, id int64) (trace.Sprint, error) {
	sp, err := scanSprint(s.pool.QueryRow(ctx, "SELECT "+sprintCols+" FROM sprints WHERE id = $1", id))
	return sp, notFound(err)
}

func (s *Store) ListSprints(ctx context.Context, projectID int64) ([]trace.Sprint, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+sprintCols+" FROM sprints WHERE project_id = $1 ORDER BY id", projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (trace.Sprint, error) { return scanSprint(r) })
}

func (s *Store) StartRun(ctx context.Context, testCaseID, sprintID int64, executedBy string) (trace.TestRun, error) {
	var runID int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var projectID int64
		if err := tx.QueryRow(ctx, "SELECT project_id FROM test_cases WHERE id = $1 FOR SHARE", testCaseID).Scan(&projectID); err != nil {
			return notFound(err)
		}
		if sprintID != 0 {
			ok, err := s.exists(ctx, tx, sprintInProject, sprintID, projectID)
			if err != nil {
				return err
			}
			if !ok {
				return trace.ErrInvalid
			}
		}
		if ok, err := s.exists(ctx, tx, testCaseHasSteps, testCaseID); err != nil {
			return err
		} else if !ok {
			return trace.ErrInvalid
		}
		if err := tx.QueryRow(ctx,
			"INSERT INTO test_runs (test_case_id, sprint_id, executed_by) VALUES ($1, $2, $3) RETURNING id",
			testCaseID, idOrNil(sprintID), executedBy).Scan(&runID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO run_steps (run_id, position, step_id, action, expected)
			 SELECT $1, row_number() OVER (ORDER BY position, id), id, action, expected FROM test_steps WHERE test_case_id = $2`,
			runID, testCaseID)
		return err
	})
	if err != nil {
		return trace.TestRun{}, err
	}
	return s.GetRun(ctx, runID)
}

const (
	runsByID = `SELECT r.id, r.test_case_id, r.sprint_id, r.executed_by, r.started_at
		FROM test_runs r WHERE r.id = $1`
	runsByQuery = `SELECT r.id, r.test_case_id, r.sprint_id, r.executed_by, r.started_at
		FROM test_runs r JOIN test_cases t ON t.id = r.test_case_id
		WHERE t.project_id = $1
		  AND ($2::bigint = 0 OR r.test_case_id = $2)
		  AND ($3::bigint = 0 OR r.sprint_id = $3)
		ORDER BY r.started_at DESC, r.id DESC
		LIMIT $4 OFFSET $5`
	latestRuns = `SELECT DISTINCT ON (r.test_case_id) r.id, r.test_case_id, r.sprint_id, r.executed_by, r.started_at
		FROM test_runs r JOIN test_cases t ON t.id = r.test_case_id WHERE t.project_id = $1
		ORDER BY r.test_case_id, r.started_at DESC, r.id DESC`
	countRuns = `SELECT count(*) FROM test_runs r JOIN test_cases t ON t.id = r.test_case_id WHERE t.project_id = $1`
)

func (s *Store) loadRuns(ctx context.Context, query string, args ...any) ([]trace.TestRun, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	runs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (trace.TestRun, error) {
		var run trace.TestRun
		var sprint *int64
		err := r.Scan(&run.ID, &run.TestCaseID, &sprint, &run.ExecutedBy, &run.StartedAt)
		run.SprintID, run.StartedAt = idValue(sprint), utc(run.StartedAt)
		return run, err
	})
	if err != nil || len(runs) == 0 {
		return runs, err
	}
	ids := make([]int64, len(runs))
	index := make(map[int64]int, len(runs))
	for i, r := range runs {
		ids[i], index[r.ID] = r.ID, i
	}
	srows, err := s.pool.Query(ctx, `SELECT run_id, position, step_id, action, expected, outcome, actual, evidence
		FROM run_steps WHERE run_id = ANY($1) ORDER BY run_id, position`, ids)
	if err != nil {
		return nil, err
	}
	defer srows.Close()
	for srows.Next() {
		var runID int64
		var sr trace.StepResult
		var outcome string
		if err := srows.Scan(&runID, &sr.Position, &sr.StepID, &sr.Action, &sr.Expected, &outcome, &sr.Actual, &sr.Evidence); err != nil {
			return nil, err
		}
		sr.Outcome = trace.Outcome(outcome)
		i := index[runID]
		runs[i].Steps = append(runs[i].Steps, sr)
	}
	return runs, srows.Err()
}

func (s *Store) GetRun(ctx context.Context, id int64) (trace.TestRun, error) {
	runs, err := s.loadRuns(ctx, runsByID, id)
	if err != nil {
		return trace.TestRun{}, err
	}
	if len(runs) == 0 {
		return trace.TestRun{}, trace.ErrNotFound
	}
	return runs[0], nil
}

func (s *Store) SetStepOutcome(ctx context.Context, runID int64, position int, r trace.StepResult) error {
	if !r.Outcome.Valid() {
		if _, err := s.GetRun(ctx, runID); err != nil {
			return err
		}
		return trace.ErrInvalid
	}
	return affected(s.pool.Exec(ctx,
		"UPDATE run_steps SET outcome = $3, actual = $4, evidence = $5 WHERE run_id = $1 AND position = $2",
		runID, position, string(r.Outcome), r.Actual, r.Evidence))
}

func (s *Store) ListRuns(ctx context.Context, q store.RunQuery) ([]trace.TestRun, error) {
	var limit *int
	if q.Limit > 0 {
		limit = &q.Limit
	}
	return orEmpty(s.loadRuns(ctx, runsByQuery, q.ProjectID, q.TestCaseID, q.SprintID, limit, max(q.Offset, 0)))
}

func (s *Store) LatestRuns(ctx context.Context, projectID int64) ([]trace.TestRun, error) {
	return orEmpty(s.loadRuns(ctx, latestRuns, projectID))
}

func (s *Store) CountRuns(ctx context.Context, projectID int64) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, countRuns, projectID).Scan(&n)
	return n, err
}

func orEmpty(runs []trace.TestRun, err error) ([]trace.TestRun, error) {
	if runs == nil && err == nil {
		runs = []trace.TestRun{}
	}
	return runs, err
}
