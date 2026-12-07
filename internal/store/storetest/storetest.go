package storetest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"traceboard/internal/store"
	"traceboard/internal/trace"
)

func Run(t *testing.T, open func(t *testing.T) store.Store) {
	t.Run("projects", func(t *testing.T) { projects(t, open(t)) })
	t.Run("epics", func(t *testing.T) { epics(t, open(t)) })
	t.Run("requirements", func(t *testing.T) { requirements(t, open(t)) })
	t.Run("test cases and steps", func(t *testing.T) { testCases(t, open(t)) })
	t.Run("sprints", func(t *testing.T) { sprints(t, open(t)) })
	t.Run("runs", func(t *testing.T) { runs(t, open(t)) })
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func is(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got error %v, want %v", err, want)
	}
}

type fixture struct {
	project trace.Project
	epic    trace.Epic
	req     trace.Requirement
}

func seed(t *testing.T, s store.Store) fixture {
	t.Helper()
	ctx := context.Background()
	p := must(s.CreateProject(ctx, trace.Project{Name: "Shop", Description: "web shop"}))
	e := must(s.CreateEpic(ctx, trace.Epic{ProjectID: p.ID, Title: "Checkout", Priority: trace.PriorityHigh}))
	r := must(s.CreateRequirement(ctx, trace.Requirement{ProjectID: p.ID, EpicID: e.ID, Title: "Pay by card", AcceptanceCriteria: "card accepted"}))
	return fixture{p, e, r}
}

func projects(t *testing.T, s store.Store) {
	ctx := context.Background()
	ok(t, s.Ping(ctx))
	a := must(s.CreateProject(ctx, trace.Project{Name: "A", Description: "first"}))
	b := must(s.CreateProject(ctx, trace.Project{Name: "B"}))
	if a.ID == 0 || a.Archived || a.CreatedAt.IsZero() {
		t.Fatalf("created project: %+v", a)
	}
	ok(t, s.UpdateProject(ctx, trace.Project{ID: a.ID, Name: "A2", Description: "renamed"}))
	ok(t, s.SetProjectArchived(ctx, b.ID, true))
	got := must(s.GetProject(ctx, a.ID))
	if got.Name != "A2" || got.Description != "renamed" {
		t.Fatalf("update: %+v", got)
	}
	list := must(s.ListProjects(ctx))
	if len(list) != 2 || list[0].ID != a.ID || !list[1].Archived {
		t.Fatalf("list: %+v", list)
	}
	ok(t, s.SetProjectArchived(ctx, b.ID, false))
	if must(s.GetProject(ctx, b.ID)).Archived {
		t.Fatalf("unarchive failed")
	}
	_, err := s.GetProject(ctx, 999999)
	is(t, err, trace.ErrNotFound)
	is(t, s.UpdateProject(ctx, trace.Project{ID: 999999, Name: "x"}), trace.ErrNotFound)
	is(t, s.SetProjectArchived(ctx, 999999, true), trace.ErrNotFound)
}

func epics(t *testing.T, s store.Store) {
	ctx := context.Background()
	p := must(s.CreateProject(ctx, trace.Project{Name: "P"}))
	low := must(s.CreateEpic(ctx, trace.Epic{ProjectID: p.ID, Title: "Low", Priority: trace.PriorityLow}))
	crit := must(s.CreateEpic(ctx, trace.Epic{ProjectID: p.ID, Title: "Crit", Priority: trace.PriorityCritical}))
	list := must(s.ListEpics(ctx, p.ID))
	if len(list) != 2 || list[0].ID != crit.ID || list[1].ID != low.ID {
		t.Fatalf("epics should be ordered by priority: %+v", list)
	}
	ok(t, s.UpdateEpic(ctx, trace.Epic{ID: low.ID, Title: "Now high", Description: "d", Priority: trace.PriorityHigh}))
	got := must(s.GetEpic(ctx, low.ID))
	if got.Title != "Now high" || got.Priority != trace.PriorityHigh || got.ProjectID != p.ID {
		t.Fatalf("update epic: %+v", got)
	}
	_, err := s.CreateEpic(ctx, trace.Epic{ProjectID: 999999, Title: "x", Priority: trace.PriorityLow})
	is(t, err, trace.ErrNotFound)
	_, err = s.CreateEpic(ctx, trace.Epic{ProjectID: p.ID, Title: "x", Priority: 0})
	is(t, err, trace.ErrInvalid)
	is(t, s.UpdateEpic(ctx, trace.Epic{ID: low.ID, Title: "x", Priority: 9}), trace.ErrInvalid)
	is(t, s.UpdateEpic(ctx, trace.Epic{ID: 999999, Title: "x", Priority: trace.PriorityLow}), trace.ErrNotFound)
	_, err = s.GetEpic(ctx, 999999)
	is(t, err, trace.ErrNotFound)
}

func requirements(t *testing.T, s store.Store) {
	ctx := context.Background()
	f := seed(t, s)
	other := must(s.CreateProject(ctx, trace.Project{Name: "Other"}))
	otherEpic := must(s.CreateEpic(ctx, trace.Epic{ProjectID: other.ID, Title: "E", Priority: trace.PriorityLow}))
	e2 := must(s.CreateEpic(ctx, trace.Epic{ProjectID: f.project.ID, Title: "Second", Priority: trace.PriorityLow}))

	if f.req.ID == 0 || f.req.SprintID != 0 || f.req.CreatedAt.IsZero() {
		t.Fatalf("created requirement: %+v", f.req)
	}
	_, err := s.CreateRequirement(ctx, trace.Requirement{ProjectID: f.project.ID, EpicID: otherEpic.ID, Title: "x"})
	is(t, err, trace.ErrInvalid)
	_, err = s.CreateRequirement(ctx, trace.Requirement{ProjectID: 999999, EpicID: f.epic.ID, Title: "x"})
	is(t, err, trace.ErrNotFound)

	ok(t, s.UpdateRequirement(ctx, trace.Requirement{ID: f.req.ID, EpicID: e2.ID, Title: "Pay", Description: "d", AcceptanceCriteria: "ac"}))
	got := must(s.GetRequirement(ctx, f.req.ID))
	if got.EpicID != e2.ID || got.Title != "Pay" || got.AcceptanceCriteria != "ac" || got.UpdatedAt.Before(got.CreatedAt) {
		t.Fatalf("update requirement: %+v", got)
	}
	is(t, s.UpdateRequirement(ctx, trace.Requirement{ID: f.req.ID, EpicID: otherEpic.ID, Title: "x"}), trace.ErrInvalid)
	is(t, s.UpdateRequirement(ctx, trace.Requirement{ID: 999999, EpicID: e2.ID, Title: "x"}), trace.ErrNotFound)

	sp := must(s.CreateSprint(ctx, trace.Sprint{ProjectID: f.project.ID, Name: "S1"}))
	otherSprint := must(s.CreateSprint(ctx, trace.Sprint{ProjectID: other.ID, Name: "S"}))
	ok(t, s.SetRequirementSprint(ctx, f.req.ID, sp.ID))
	if must(s.GetRequirement(ctx, f.req.ID)).SprintID != sp.ID {
		t.Fatalf("sprint not set")
	}
	is(t, s.SetRequirementSprint(ctx, f.req.ID, otherSprint.ID), trace.ErrInvalid)
	is(t, s.SetRequirementSprint(ctx, f.req.ID, 999999), trace.ErrInvalid)
	is(t, s.SetRequirementSprint(ctx, 999999, sp.ID), trace.ErrNotFound)
	ok(t, s.SetRequirementSprint(ctx, f.req.ID, 0))
	if must(s.GetRequirement(ctx, f.req.ID)).SprintID != 0 {
		t.Fatalf("sprint not cleared")
	}

	r2 := must(s.CreateRequirement(ctx, trace.Requirement{ProjectID: f.project.ID, EpicID: f.epic.ID, Title: "Refund"}))
	list := must(s.ListRequirements(ctx, f.project.ID))
	if len(list) != 2 || list[0].ID != f.req.ID || list[1].ID != r2.ID {
		t.Fatalf("list: %+v", list)
	}
	if len(must(s.ListRequirements(ctx, other.ID))) != 0 {
		t.Fatalf("other project should be empty")
	}
	_, err = s.GetRequirement(ctx, 999999)
	is(t, err, trace.ErrNotFound)
}

func testCases(t *testing.T, s store.Store) {
	ctx := context.Background()
	f := seed(t, s)
	r2 := must(s.CreateRequirement(ctx, trace.Requirement{ProjectID: f.project.ID, EpicID: f.epic.ID, Title: "Refund"}))
	other := must(s.CreateProject(ctx, trace.Project{Name: "Other"}))
	oe := must(s.CreateEpic(ctx, trace.Epic{ProjectID: other.ID, Title: "E", Priority: trace.PriorityLow}))
	foreign := must(s.CreateRequirement(ctx, trace.Requirement{ProjectID: other.ID, EpicID: oe.ID, Title: "F"}))

	tc := must(s.CreateTestCase(ctx, trace.TestCase{ProjectID: f.project.ID, Title: "Card ok", RequirementIDs: []int64{r2.ID, f.req.ID, r2.ID}}))
	if !slices.Equal(tc.RequirementIDs, []int64{f.req.ID, r2.ID}) {
		t.Fatalf("links should be unique and sorted: %v", tc.RequirementIDs)
	}
	_, err := s.CreateTestCase(ctx, trace.TestCase{ProjectID: f.project.ID, Title: "x", RequirementIDs: []int64{foreign.ID}})
	is(t, err, trace.ErrInvalid)
	_, err = s.CreateTestCase(ctx, trace.TestCase{ProjectID: 999999, Title: "x"})
	is(t, err, trace.ErrNotFound)

	ok(t, s.UpdateTestCase(ctx, trace.TestCase{ID: tc.ID, Title: "Card accepted", Description: "happy path"}))
	is(t, s.UpdateTestCase(ctx, trace.TestCase{ID: 999999, Title: "x"}), trace.ErrNotFound)
	ok(t, s.SetTestCaseLinks(ctx, tc.ID, []int64{r2.ID}))
	got := must(s.GetTestCase(ctx, tc.ID))
	if got.Title != "Card accepted" || got.Description != "happy path" || !slices.Equal(got.RequirementIDs, []int64{r2.ID}) {
		t.Fatalf("update test case: %+v", got)
	}
	is(t, s.SetTestCaseLinks(ctx, tc.ID, []int64{foreign.ID}), trace.ErrInvalid)
	is(t, s.SetTestCaseLinks(ctx, 999999, nil), trace.ErrNotFound)
	ok(t, s.SetTestCaseLinks(ctx, tc.ID, nil))
	if len(must(s.GetTestCase(ctx, tc.ID)).RequirementIDs) != 0 {
		t.Fatalf("links not cleared")
	}
	ok(t, s.SetTestCaseLinks(ctx, tc.ID, []int64{f.req.ID}))

	a := must(s.AddStep(ctx, trace.Step{TestCaseID: tc.ID, Action: "open cart", Expected: "cart shown"}))
	b := must(s.AddStep(ctx, trace.Step{TestCaseID: tc.ID, Action: "pay", Expected: "paid"}))
	c := must(s.AddStep(ctx, trace.Step{TestCaseID: tc.ID, Action: "receipt", Expected: "mail sent"}))
	if a.Position != 1 || b.Position != 2 || c.Position != 3 {
		t.Fatalf("positions: %d %d %d", a.Position, b.Position, c.Position)
	}
	_, err = s.AddStep(ctx, trace.Step{TestCaseID: 999999, Action: "x"})
	is(t, err, trace.ErrNotFound)

	ok(t, s.MoveStep(ctx, c.ID, -1))
	ok(t, s.MoveStep(ctx, a.ID, -1))
	ok(t, s.MoveStep(ctx, a.ID, 5))
	is(t, s.MoveStep(ctx, 999999, 1), trace.ErrNotFound)
	order := func() []string {
		var out []string
		for _, st := range must(s.ListSteps(ctx, tc.ID)) {
			out = append(out, st.Action)
		}
		return out
	}
	if got := order(); !slices.Equal(got, []string{"open cart", "receipt", "pay"}) {
		t.Fatalf("after move: %v", got)
	}
	ok(t, s.UpdateStep(ctx, trace.Step{ID: b.ID, Action: "pay by card", Expected: "paid"}))
	is(t, s.UpdateStep(ctx, trace.Step{ID: 999999, Action: "x"}), trace.ErrNotFound)
	ok(t, s.DeleteStep(ctx, c.ID))
	is(t, s.DeleteStep(ctx, c.ID), trace.ErrNotFound)
	steps := must(s.ListSteps(ctx, tc.ID))
	if len(steps) != 2 || steps[0].Position != 1 || steps[1].Position != 2 || steps[1].Action != "pay by card" {
		t.Fatalf("after delete: %+v", steps)
	}
	_, err = s.ListSteps(ctx, 999999)
	is(t, err, trace.ErrNotFound)

	cp := must(s.CopyTestCase(ctx, tc.ID))
	if cp.ID == tc.ID || cp.Title != "Copy of Card accepted" || cp.Description != "happy path" || !slices.Equal(cp.RequirementIDs, []int64{f.req.ID}) {
		t.Fatalf("copy: %+v", cp)
	}
	cpSteps := must(s.ListSteps(ctx, cp.ID))
	if len(cpSteps) != 2 || cpSteps[0].Action != "open cart" || cpSteps[0].ID == steps[0].ID {
		t.Fatalf("copied steps: %+v", cpSteps)
	}
	_, err = s.CopyTestCase(ctx, 999999)
	is(t, err, trace.ErrNotFound)

	list := must(s.ListTestCases(ctx, f.project.ID))
	if len(list) != 2 || list[0].ID != tc.ID || list[1].ID != cp.ID {
		t.Fatalf("list: %+v", list)
	}
	_, err = s.GetTestCase(ctx, 999999)
	is(t, err, trace.ErrNotFound)
}

func sprints(t *testing.T, s store.Store) {
	ctx := context.Background()
	p := must(s.CreateProject(ctx, trace.Project{Name: "P"}))
	start := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	sp := must(s.CreateSprint(ctx, trace.Sprint{ProjectID: p.ID, Name: "Sprint 1", Goal: "checkout", StartDate: start, EndDate: start.AddDate(0, 0, 7)}))
	if sp.State != trace.SprintPlanned {
		t.Fatalf("new sprint state: %s", sp.State)
	}
	sp2 := must(s.CreateSprint(ctx, trace.Sprint{ProjectID: p.ID, Name: "Sprint 2"}))
	ok(t, s.UpdateSprint(ctx, trace.Sprint{ID: sp.ID, Name: "Sprint one", Goal: "pay", StartDate: start, EndDate: start.AddDate(0, 0, 14)}))
	got := must(s.GetSprint(ctx, sp.ID))
	if got.Name != "Sprint one" || got.Goal != "pay" || !got.StartDate.Equal(start) || !got.EndDate.Equal(start.AddDate(0, 0, 14)) {
		t.Fatalf("update sprint: %+v", got)
	}
	if g2 := must(s.GetSprint(ctx, sp2.ID)); !g2.StartDate.IsZero() || !g2.EndDate.IsZero() {
		t.Fatalf("empty dates should stay empty: %+v", g2)
	}
	is(t, s.SetSprintState(ctx, sp.ID, trace.SprintClosed), trace.ErrInvalid)
	ok(t, s.SetSprintState(ctx, sp.ID, trace.SprintActive))
	ok(t, s.SetSprintState(ctx, sp.ID, trace.SprintClosed))
	if must(s.GetSprint(ctx, sp.ID)).State != trace.SprintClosed {
		t.Fatalf("state not saved")
	}
	is(t, s.SetSprintState(ctx, 999999, trace.SprintActive), trace.ErrNotFound)
	is(t, s.UpdateSprint(ctx, trace.Sprint{ID: 999999, Name: "x"}), trace.ErrNotFound)
	_, err := s.CreateSprint(ctx, trace.Sprint{ProjectID: 999999, Name: "x"})
	is(t, err, trace.ErrNotFound)
	_, err = s.GetSprint(ctx, 999999)
	is(t, err, trace.ErrNotFound)
	list := must(s.ListSprints(ctx, p.ID))
	if len(list) != 2 || list[0].ID != sp.ID || list[1].ID != sp2.ID {
		t.Fatalf("list: %+v", list)
	}
}

func runs(t *testing.T, s store.Store) {
	ctx := context.Background()
	f := seed(t, s)
	sp := must(s.CreateSprint(ctx, trace.Sprint{ProjectID: f.project.ID, Name: "S"}))
	other := must(s.CreateProject(ctx, trace.Project{Name: "Other"}))
	otherSprint := must(s.CreateSprint(ctx, trace.Sprint{ProjectID: other.ID, Name: "S"}))
	tc := must(s.CreateTestCase(ctx, trace.TestCase{ProjectID: f.project.ID, Title: "T", RequirementIDs: []int64{f.req.ID}}))

	_, err := s.StartRun(ctx, tc.ID, 0, "qa")
	is(t, err, trace.ErrInvalid)
	must(s.AddStep(ctx, trace.Step{TestCaseID: tc.ID, Action: "a1", Expected: "e1"}))
	st2 := must(s.AddStep(ctx, trace.Step{TestCaseID: tc.ID, Action: "a2", Expected: "e2"}))
	_, err = s.StartRun(ctx, tc.ID, otherSprint.ID, "qa")
	is(t, err, trace.ErrInvalid)
	_, err = s.StartRun(ctx, 999999, 0, "qa")
	is(t, err, trace.ErrNotFound)

	run := must(s.StartRun(ctx, tc.ID, sp.ID, "Ayşe"))
	if run.SprintID != sp.ID || run.ExecutedBy != "Ayşe" || len(run.Steps) != 2 || run.Steps[1].Action != "a2" || run.Steps[1].StepID != st2.ID {
		t.Fatalf("run: %+v", run)
	}
	for _, r := range run.Steps {
		if r.Outcome != trace.OutcomeNotRun {
			t.Fatalf("new run steps should be not run: %+v", r)
		}
	}
	ok(t, s.UpdateStep(ctx, trace.Step{ID: st2.ID, Action: "changed", Expected: "changed"}))
	ok(t, s.SetStepOutcome(ctx, run.ID, 1, trace.StepResult{Outcome: trace.OutcomePassed}))
	ok(t, s.SetStepOutcome(ctx, run.ID, 2, trace.StepResult{Outcome: trace.OutcomeFailed, Actual: "declined", Evidence: "https://example.com/shot.png"}))
	is(t, s.SetStepOutcome(ctx, run.ID, 3, trace.StepResult{Outcome: trace.OutcomePassed}), trace.ErrNotFound)
	is(t, s.SetStepOutcome(ctx, run.ID, 1, trace.StepResult{Outcome: "maybe"}), trace.ErrInvalid)
	is(t, s.SetStepOutcome(ctx, 999999, 1, trace.StepResult{Outcome: trace.OutcomePassed}), trace.ErrNotFound)

	got := must(s.GetRun(ctx, run.ID))
	if got.Steps[1].Action != "a2" || got.Steps[1].Actual != "declined" || got.Steps[1].Evidence == "" {
		t.Fatalf("run keeps a snapshot of the steps: %+v", got.Steps[1])
	}
	if trace.RunStatus(got.Steps) != trace.TestFailed {
		t.Fatalf("status: %s", trace.RunStatus(got.Steps))
	}
	_, err = s.GetRun(ctx, 999999)
	is(t, err, trace.ErrNotFound)

	time.Sleep(2 * time.Millisecond)
	run2 := must(s.StartRun(ctx, tc.ID, 0, ""))
	list := must(s.ListRuns(ctx, store.RunQuery{ProjectID: f.project.ID}))
	if len(list) != 2 || list[0].ID != run2.ID || list[1].ID != run.ID || len(list[1].Steps) != 2 {
		t.Fatalf("runs should be newest first: %+v", list)
	}
	if got := must(s.ListRuns(ctx, store.RunQuery{ProjectID: other.ID})); got == nil || len(got) != 0 {
		t.Fatalf("other project should have an empty list: %+v", got)
	}

	tc2 := must(s.CreateTestCase(ctx, trace.TestCase{ProjectID: f.project.ID, Title: "T2"}))
	must(s.AddStep(ctx, trace.Step{TestCaseID: tc2.ID, Action: "b1"}))
	time.Sleep(2 * time.Millisecond)
	run3 := must(s.StartRun(ctx, tc2.ID, sp.ID, "qa"))

	ids := func(runs []trace.TestRun) []int64 {
		out := make([]int64, len(runs))
		for i, r := range runs {
			out[i] = r.ID
		}
		return out
	}
	cases := []struct {
		name string
		q    store.RunQuery
		want []int64
	}{
		{"first page", store.RunQuery{ProjectID: f.project.ID, Limit: 2}, []int64{run3.ID, run2.ID}},
		{"second page", store.RunQuery{ProjectID: f.project.ID, Limit: 2, Offset: 2}, []int64{run.ID}},
		{"past the end", store.RunQuery{ProjectID: f.project.ID, Limit: 2, Offset: 10}, []int64{}},
		{"one test", store.RunQuery{ProjectID: f.project.ID, TestCaseID: tc.ID}, []int64{run2.ID, run.ID}},
		{"one sprint", store.RunQuery{ProjectID: f.project.ID, SprintID: sp.ID}, []int64{run3.ID, run.ID}},
		{"test and sprint", store.RunQuery{ProjectID: f.project.ID, TestCaseID: tc.ID, SprintID: sp.ID}, []int64{run.ID}},
		{"test of another project", store.RunQuery{ProjectID: other.ID, TestCaseID: tc.ID}, []int64{}},
	}
	for _, c := range cases {
		got := must(s.ListRuns(ctx, c.q))
		if !slices.Equal(ids(got), c.want) {
			t.Fatalf("%s: got %v, want %v", c.name, ids(got), c.want)
		}
	}
	if got := must(s.ListRuns(ctx, store.RunQuery{ProjectID: f.project.ID, Limit: 1, Offset: 2})); len(got[0].Steps) != 2 || got[0].Steps[1].Actual != "declined" {
		t.Fatalf("paged runs keep their steps: %+v", got)
	}

	latest := must(s.LatestRuns(ctx, f.project.ID))
	slices.SortFunc(latest, func(a, b trace.TestRun) int { return int(a.TestCaseID - b.TestCaseID) })
	if len(latest) != 2 || latest[0].ID != run2.ID || latest[1].ID != run3.ID || len(latest[1].Steps) != 1 {
		t.Fatalf("latest run per test: %+v", latest)
	}
	if got := must(s.LatestRuns(ctx, other.ID)); got == nil || len(got) != 0 {
		t.Fatalf("other project should have no latest runs: %+v", got)
	}
	if n := must(s.CountRuns(ctx, f.project.ID)); n != 3 {
		t.Fatalf("count: %d", n)
	}
	if n := must(s.CountRuns(ctx, other.ID)); n != 0 {
		t.Fatalf("other count: %d", n)
	}
}
