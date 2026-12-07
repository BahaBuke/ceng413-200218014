package memstore

import (
	"context"
	"slices"
	"sort"
	"sync"
	"time"

	"traceboard/internal/store"
	"traceboard/internal/trace"
)

type Store struct {
	mu       sync.Mutex
	nextID   int64
	projects map[int64]trace.Project
	epics    map[int64]trace.Epic
	reqs     map[int64]trace.Requirement
	tests    map[int64]trace.TestCase
	steps    map[int64]trace.Step
	sprints  map[int64]trace.Sprint
	runs     map[int64]trace.TestRun
	now      func() time.Time
}

func New() *Store {
	return &Store{
		projects: map[int64]trace.Project{},
		epics:    map[int64]trace.Epic{},
		reqs:     map[int64]trace.Requirement{},
		tests:    map[int64]trace.TestCase{},
		steps:    map[int64]trace.Step{},
		sprints:  map[int64]trace.Sprint{},
		runs:     map[int64]trace.TestRun{},
		now:      func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) },
	}
}

func (s *Store) id() int64 {
	s.nextID++
	return s.nextID
}

func (s *Store) Ping(context.Context) error { return nil }

func sorted[T any](m map[int64]T, keep func(T) bool) []T {
	ids := make([]int64, 0, len(m))
	for id, v := range m {
		if keep(v) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	out := make([]T, 0, len(ids))
	for _, id := range ids {
		out = append(out, m[id])
	}
	return out
}

func (s *Store) CreateProject(_ context.Context, p trace.Project) (trace.Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID, p.Archived, p.CreatedAt = s.id(), false, s.now()
	s.projects[p.ID] = p
	return p, nil
}

func (s *Store) UpdateProject(_ context.Context, p trace.Project) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.projects[p.ID]
	if !ok {
		return trace.ErrNotFound
	}
	cur.Name, cur.Description = p.Name, p.Description
	s.projects[p.ID] = cur
	return nil
}

func (s *Store) SetProjectArchived(_ context.Context, id int64, archived bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.projects[id]
	if !ok {
		return trace.ErrNotFound
	}
	cur.Archived = archived
	s.projects[id] = cur
	return nil
}

func (s *Store) GetProject(_ context.Context, id int64) (trace.Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.projects[id]
	if !ok {
		return p, trace.ErrNotFound
	}
	return p, nil
}

func (s *Store) ListProjects(context.Context) ([]trace.Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sorted(s.projects, func(trace.Project) bool { return true }), nil
}

func (s *Store) CreateEpic(_ context.Context, e trace.Epic) (trace.Epic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[e.ProjectID]; !ok {
		return e, trace.ErrNotFound
	}
	if !e.Priority.Valid() {
		return e, trace.ErrInvalid
	}
	e.ID, e.CreatedAt = s.id(), s.now()
	s.epics[e.ID] = e
	return e, nil
}

func (s *Store) UpdateEpic(_ context.Context, e trace.Epic) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.epics[e.ID]
	if !ok {
		return trace.ErrNotFound
	}
	if !e.Priority.Valid() {
		return trace.ErrInvalid
	}
	cur.Title, cur.Description, cur.Priority = e.Title, e.Description, e.Priority
	s.epics[e.ID] = cur
	return nil
}

func (s *Store) GetEpic(_ context.Context, id int64) (trace.Epic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.epics[id]
	if !ok {
		return e, trace.ErrNotFound
	}
	return e, nil
}

func (s *Store) ListEpics(_ context.Context, projectID int64) ([]trace.Epic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := sorted(s.epics, func(e trace.Epic) bool { return e.ProjectID == projectID })
	sort.SliceStable(out, func(i, j int) bool { return out[i].Priority > out[j].Priority })
	return out, nil
}

func (s *Store) epicInProject(epicID, projectID int64) bool {
	e, ok := s.epics[epicID]
	return ok && e.ProjectID == projectID
}

func (s *Store) CreateRequirement(_ context.Context, r trace.Requirement) (trace.Requirement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[r.ProjectID]; !ok {
		return r, trace.ErrNotFound
	}
	if !s.epicInProject(r.EpicID, r.ProjectID) {
		return r, trace.ErrInvalid
	}
	r.ID, r.SprintID = s.id(), 0
	r.CreatedAt = s.now()
	r.UpdatedAt = r.CreatedAt
	s.reqs[r.ID] = r
	return r, nil
}

func (s *Store) UpdateRequirement(_ context.Context, r trace.Requirement) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.reqs[r.ID]
	if !ok {
		return trace.ErrNotFound
	}
	if !s.epicInProject(r.EpicID, cur.ProjectID) {
		return trace.ErrInvalid
	}
	cur.EpicID, cur.Title, cur.Description, cur.AcceptanceCriteria = r.EpicID, r.Title, r.Description, r.AcceptanceCriteria
	cur.UpdatedAt = s.now()
	s.reqs[r.ID] = cur
	return nil
}

func (s *Store) GetRequirement(_ context.Context, id int64) (trace.Requirement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.reqs[id]
	if !ok {
		return r, trace.ErrNotFound
	}
	return r, nil
}

func (s *Store) ListRequirements(_ context.Context, projectID int64) ([]trace.Requirement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sorted(s.reqs, func(r trace.Requirement) bool { return r.ProjectID == projectID }), nil
}

func (s *Store) SetRequirementSprint(_ context.Context, requirementID, sprintID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.reqs[requirementID]
	if !ok {
		return trace.ErrNotFound
	}
	if sprintID != 0 {
		sp, ok := s.sprints[sprintID]
		if !ok || sp.ProjectID != r.ProjectID {
			return trace.ErrInvalid
		}
	}
	r.SprintID = sprintID
	s.reqs[requirementID] = r
	return nil
}

func (s *Store) validLinks(projectID int64, ids []int64) ([]int64, bool) {
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		r, ok := s.reqs[id]
		if !ok || r.ProjectID != projectID {
			return nil, false
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, true
}

func (s *Store) CreateTestCase(_ context.Context, t trace.TestCase) (trace.TestCase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[t.ProjectID]; !ok {
		return t, trace.ErrNotFound
	}
	links, ok := s.validLinks(t.ProjectID, t.RequirementIDs)
	if !ok {
		return t, trace.ErrInvalid
	}
	t.ID, t.RequirementIDs = s.id(), links
	t.CreatedAt = s.now()
	t.UpdatedAt = t.CreatedAt
	s.tests[t.ID] = t
	return t, nil
}

func (s *Store) UpdateTestCase(_ context.Context, t trace.TestCase) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.tests[t.ID]
	if !ok {
		return trace.ErrNotFound
	}
	cur.Title, cur.Description, cur.UpdatedAt = t.Title, t.Description, s.now()
	s.tests[t.ID] = cur
	return nil
}

func (s *Store) GetTestCase(_ context.Context, id int64) (trace.TestCase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tests[id]
	if !ok {
		return t, trace.ErrNotFound
	}
	t.RequirementIDs = slices.Clone(t.RequirementIDs)
	return t, nil
}

func (s *Store) ListTestCases(_ context.Context, projectID int64) ([]trace.TestCase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := sorted(s.tests, func(t trace.TestCase) bool { return t.ProjectID == projectID })
	for i := range out {
		out[i].RequirementIDs = slices.Clone(out[i].RequirementIDs)
	}
	return out, nil
}

func (s *Store) SetTestCaseLinks(_ context.Context, testCaseID int64, requirementIDs []int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tests[testCaseID]
	if !ok {
		return trace.ErrNotFound
	}
	links, ok := s.validLinks(t.ProjectID, requirementIDs)
	if !ok {
		return trace.ErrInvalid
	}
	t.RequirementIDs, t.UpdatedAt = links, s.now()
	s.tests[testCaseID] = t
	return nil
}

func (s *Store) CopyTestCase(_ context.Context, id int64) (trace.TestCase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	src, ok := s.tests[id]
	if !ok {
		return src, trace.ErrNotFound
	}
	cp := src
	cp.ID, cp.Title = s.id(), trace.Clean("Copy of "+src.Title, 200)
	cp.RequirementIDs = slices.Clone(src.RequirementIDs)
	cp.CreatedAt = s.now()
	cp.UpdatedAt = cp.CreatedAt
	s.tests[cp.ID] = cp
	for _, st := range s.stepsOf(id) {
		st.ID, st.TestCaseID = s.id(), cp.ID
		s.steps[st.ID] = st
	}
	return cp, nil
}

func (s *Store) stepsOf(testCaseID int64) []trace.Step {
	out := sorted(s.steps, func(st trace.Step) bool { return st.TestCaseID == testCaseID })
	sort.SliceStable(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out
}

func (s *Store) ListSteps(_ context.Context, testCaseID int64) ([]trace.Step, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tests[testCaseID]; !ok {
		return nil, trace.ErrNotFound
	}
	return s.stepsOf(testCaseID), nil
}

func (s *Store) AddStep(_ context.Context, st trace.Step) (trace.Step, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tests[st.TestCaseID]; !ok {
		return st, trace.ErrNotFound
	}
	st.ID, st.Position = s.id(), len(s.stepsOf(st.TestCaseID))+1
	s.steps[st.ID] = st
	return st, nil
}

func (s *Store) UpdateStep(_ context.Context, st trace.Step) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.steps[st.ID]
	if !ok {
		return trace.ErrNotFound
	}
	cur.Action, cur.Expected = st.Action, st.Expected
	s.steps[st.ID] = cur
	return nil
}

func (s *Store) DeleteStep(_ context.Context, stepID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.steps[stepID]
	if !ok {
		return trace.ErrNotFound
	}
	delete(s.steps, stepID)
	for i, rest := range s.stepsOf(st.TestCaseID) {
		rest.Position = i + 1
		s.steps[rest.ID] = rest
	}
	return nil
}

func (s *Store) MoveStep(_ context.Context, stepID int64, delta int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.steps[stepID]
	if !ok {
		return trace.ErrNotFound
	}
	all := s.stepsOf(st.TestCaseID)
	to := st.Position - 1 + delta
	if to < 0 || to >= len(all) || delta == 0 {
		return nil
	}
	other := all[to]
	other.Position, st.Position = st.Position, other.Position
	s.steps[other.ID], s.steps[st.ID] = other, st
	return nil
}

func (s *Store) CreateSprint(_ context.Context, sp trace.Sprint) (trace.Sprint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.projects[sp.ProjectID]; !ok {
		return sp, trace.ErrNotFound
	}
	sp.ID, sp.State, sp.CreatedAt = s.id(), trace.SprintPlanned, s.now()
	s.sprints[sp.ID] = sp
	return sp, nil
}

func (s *Store) UpdateSprint(_ context.Context, sp trace.Sprint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.sprints[sp.ID]
	if !ok {
		return trace.ErrNotFound
	}
	cur.Name, cur.Goal, cur.StartDate, cur.EndDate = sp.Name, sp.Goal, sp.StartDate, sp.EndDate
	s.sprints[sp.ID] = cur
	return nil
}

func (s *Store) SetSprintState(_ context.Context, id int64, state trace.SprintState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.sprints[id]
	if !ok {
		return trace.ErrNotFound
	}
	if !cur.State.CanMoveTo(state) {
		return trace.ErrInvalid
	}
	cur.State = state
	s.sprints[id] = cur
	return nil
}

func (s *Store) GetSprint(_ context.Context, id int64) (trace.Sprint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sp, ok := s.sprints[id]
	if !ok {
		return sp, trace.ErrNotFound
	}
	return sp, nil
}

func (s *Store) ListSprints(_ context.Context, projectID int64) ([]trace.Sprint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sorted(s.sprints, func(sp trace.Sprint) bool { return sp.ProjectID == projectID }), nil
}

func (s *Store) StartRun(_ context.Context, testCaseID, sprintID int64, executedBy string) (trace.TestRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tests[testCaseID]
	if !ok {
		return trace.TestRun{}, trace.ErrNotFound
	}
	if sprintID != 0 {
		sp, ok := s.sprints[sprintID]
		if !ok || sp.ProjectID != t.ProjectID {
			return trace.TestRun{}, trace.ErrInvalid
		}
	}
	steps := s.stepsOf(testCaseID)
	if len(steps) == 0 {
		return trace.TestRun{}, trace.ErrInvalid
	}
	run := trace.TestRun{ID: s.id(), TestCaseID: testCaseID, SprintID: sprintID, ExecutedBy: executedBy, StartedAt: s.now()}
	for _, st := range steps {
		run.Steps = append(run.Steps, trace.StepResult{
			StepID: st.ID, Position: st.Position, Action: st.Action, Expected: st.Expected, Outcome: trace.OutcomeNotRun,
		})
	}
	s.runs[run.ID] = run
	return cloneRun(run), nil
}

func cloneRun(r trace.TestRun) trace.TestRun {
	r.Steps = slices.Clone(r.Steps)
	return r
}

func (s *Store) GetRun(_ context.Context, id int64) (trace.TestRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.runs[id]
	if !ok {
		return r, trace.ErrNotFound
	}
	return cloneRun(r), nil
}

func (s *Store) SetStepOutcome(_ context.Context, runID int64, position int, res trace.StepResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.runs[runID]
	if !ok {
		return trace.ErrNotFound
	}
	if position < 1 || position > len(r.Steps) {
		return trace.ErrNotFound
	}
	if !res.Outcome.Valid() {
		return trace.ErrInvalid
	}
	r.Steps = slices.Clone(r.Steps)
	cur := &r.Steps[position-1]
	cur.Outcome, cur.Actual, cur.Evidence = res.Outcome, res.Actual, res.Evidence
	s.runs[runID] = r
	return nil
}

func (s *Store) projectRuns(projectID int64, keep func(trace.TestRun) bool) []trace.TestRun {
	out := []trace.TestRun{}
	for _, r := range s.runs {
		if t, ok := s.tests[r.TestCaseID]; ok && t.ProjectID == projectID && keep(r) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].StartedAt.After(out[j].StartedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out
}

func (s *Store) ListRuns(_ context.Context, q store.RunQuery) ([]trace.TestRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.projectRuns(q.ProjectID, func(r trace.TestRun) bool {
		return (q.TestCaseID == 0 || r.TestCaseID == q.TestCaseID) && (q.SprintID == 0 || r.SprintID == q.SprintID)
	})
	all = all[min(max(q.Offset, 0), len(all)):]
	if q.Limit > 0 && len(all) > q.Limit {
		all = all[:q.Limit]
	}
	out := make([]trace.TestRun, len(all))
	for i, r := range all {
		out[i] = cloneRun(r)
	}
	return out, nil
}

func (s *Store) LatestRuns(_ context.Context, projectID int64) ([]trace.TestRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := map[int64]bool{}
	out := []trace.TestRun{}
	for _, r := range s.projectRuns(projectID, func(trace.TestRun) bool { return true }) {
		if !seen[r.TestCaseID] {
			seen[r.TestCaseID] = true
			out = append(out, cloneRun(r))
		}
	}
	return out, nil
}

func (s *Store) CountRuns(_ context.Context, projectID int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.projectRuns(projectID, func(trace.TestRun) bool { return true })), nil
}
