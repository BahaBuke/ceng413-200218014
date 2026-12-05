package trace

import (
	"testing"
	"time"
)

func steps(outcomes ...Outcome) []StepResult {
	out := make([]StepResult, len(outcomes))
	for i, o := range outcomes {
		out[i] = StepResult{Position: i + 1, Outcome: o}
	}
	return out
}

func TestRunStatus(t *testing.T) {
	cases := []struct {
		name  string
		steps []StepResult
		want  TestStatus
	}{
		{"no steps", nil, TestNotRun},
		{"nothing run yet", steps(OutcomeNotRun, OutcomeNotRun), TestNotRun},
		{"all steps passed", steps(OutcomePassed, OutcomePassed, OutcomePassed), TestPassed},
		{"any step failed", steps(OutcomePassed, OutcomeFailed, OutcomePassed), TestFailed},
		{"failed before the rest ran", steps(OutcomeFailed, OutcomeNotRun), TestFailed},
		{"partly run", steps(OutcomePassed, OutcomeNotRun), TestInProgress},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := RunStatus(c.steps); got != c.want {
				t.Fatalf("RunStatus = %s, want %s", got, c.want)
			}
		})
	}
}

func TestLatestRunStatus(t *testing.T) {
	t0 := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	runs := []TestRun{
		{ID: 1, StartedAt: t0, Steps: steps(OutcomeFailed)},
		{ID: 2, StartedAt: t0.Add(time.Hour), Steps: steps(OutcomePassed)},
	}
	if got := LatestRunStatus(runs); got != TestPassed {
		t.Fatalf("latest run should win, got %s", got)
	}
	runs = append(runs, TestRun{ID: 3, StartedAt: t0.Add(time.Hour), Steps: steps(OutcomeFailed)})
	if got := LatestRunStatus(runs); got != TestFailed {
		t.Fatalf("same start time: higher id should win, got %s", got)
	}
	if got := LatestRunStatus(nil); got != TestNotRun {
		t.Fatalf("no runs: got %s", got)
	}
}

func TestRequirementStatusOf(t *testing.T) {
	cases := []struct {
		name  string
		tests []TestStatus
		want  RequirementStatus
	}{
		{"no tests linked", nil, RequirementWaiting},
		{"all tests passed", []TestStatus{TestPassed, TestPassed}, RequirementVerified},
		{"any test failed", []TestStatus{TestPassed, TestFailed}, RequirementFailed},
		{"failed wins over not run", []TestStatus{TestNotRun, TestFailed}, RequirementFailed},
		{"some tests not run yet", []TestStatus{TestPassed, TestNotRun}, RequirementWaiting},
		{"a run in progress", []TestStatus{TestPassed, TestInProgress}, RequirementWaiting},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := RequirementStatusOf(c.tests); got != c.want {
				t.Fatalf("RequirementStatusOf = %s, want %s", got, c.want)
			}
		})
	}
}

func TestProgressOf(t *testing.T) {
	p := ProgressOf([]RequirementStatus{RequirementVerified, RequirementFailed, RequirementWaiting, RequirementVerified})
	if p.Total != 4 || p.Verified != 2 || p.Failed != 1 || p.Waiting != 1 || p.Percent() != 50 {
		t.Fatalf("unexpected progress %+v (%d%%)", p, p.Percent())
	}
	if (Progress{}).Percent() != 0 {
		t.Fatalf("empty sprint should be 0%%")
	}
}

func TestSprintStateTransitions(t *testing.T) {
	allowed := map[[2]SprintState]bool{
		{SprintPlanned, SprintActive}: true,
		{SprintActive, SprintClosed}:  true,
		{SprintActive, SprintPlanned}: true,
		{SprintClosed, SprintActive}:  true,
	}
	for _, from := range SprintStates {
		for _, to := range SprintStates {
			if got := from.CanMoveTo(to); got != allowed[[2]SprintState{from, to}] {
				t.Errorf("%s -> %s: got %t", from, to, got)
			}
		}
	}
	if SprintState("x").Valid() || SprintState("x").CanMoveTo(SprintActive) {
		t.Fatalf("unknown state must be invalid")
	}
}

func TestLabelsAndValidation(t *testing.T) {
	if PriorityCritical.String() != "Critical" || Priority(9).String() != "Unknown" || Priority(0).Valid() {
		t.Fatalf("priority labels")
	}
	for _, p := range Priorities {
		if !p.Valid() || p.String() == "Unknown" {
			t.Fatalf("priority %d", p)
		}
	}
	if RequirementVerified.Label() != "Verified" || RequirementFailed.Label() != "Failed" || RequirementWaiting.Label() != "Waiting for tests" {
		t.Fatalf("requirement labels")
	}
	for _, s := range []TestStatus{TestPassed, TestFailed, TestInProgress, TestNotRun} {
		if s.Label() == "" {
			t.Fatalf("test label %s", s)
		}
	}
	if !OutcomePassed.Valid() || Outcome("maybe").Valid() {
		t.Fatalf("outcome validation")
	}
	if Clean("  héllo  ", 3) != "hél" {
		t.Fatalf("clean: %q", Clean("  héllo  ", 3))
	}
}

func TestEvaluate(t *testing.T) {
	t0 := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	reqs := []Requirement{{ID: 1}, {ID: 2}, {ID: 3}}
	tests := []TestCase{
		{ID: 10, RequirementIDs: []int64{1, 2}},
		{ID: 11, RequirementIDs: []int64{2}},
	}
	runs := []TestRun{
		{ID: 100, TestCaseID: 10, StartedAt: t0, Steps: steps(OutcomeFailed)},
		{ID: 101, TestCaseID: 10, StartedAt: t0.Add(time.Minute), Steps: steps(OutcomePassed, OutcomePassed)},
		{ID: 102, TestCaseID: 11, StartedAt: t0, Steps: steps(OutcomePassed, OutcomeFailed)},
	}
	snap := Evaluate(reqs, tests, runs)
	if snap.Tests[10] != TestPassed || snap.Tests[11] != TestFailed {
		t.Fatalf("tests: %v", snap.Tests)
	}
	if snap.Requirements[1] != RequirementVerified || snap.Requirements[2] != RequirementFailed || snap.Requirements[3] != RequirementWaiting {
		t.Fatalf("requirements: %v", snap.Requirements)
	}
	if snap.LastRun[10].ID != 101 || snap.LastRun[11].ID != 102 {
		t.Fatalf("last runs: %v", snap.LastRun)
	}
	if _, ok := snap.LastRun[99]; ok {
		t.Fatalf("unexpected run")
	}
}
