package trace

type Outcome string

const (
	OutcomeNotRun Outcome = "not_run"
	OutcomePassed Outcome = "passed"
	OutcomeFailed Outcome = "failed"
)

func (o Outcome) Valid() bool {
	return o == OutcomeNotRun || o == OutcomePassed || o == OutcomeFailed
}

type TestStatus string

const (
	TestNotRun     TestStatus = "not_run"
	TestInProgress TestStatus = "in_progress"
	TestPassed     TestStatus = "passed"
	TestFailed     TestStatus = "failed"
)

type RequirementStatus string

const (
	RequirementWaiting  RequirementStatus = "waiting"
	RequirementVerified RequirementStatus = "verified"
	RequirementFailed   RequirementStatus = "failed"
)

var RequirementStatuses = []RequirementStatus{RequirementWaiting, RequirementFailed, RequirementVerified}

func (s RequirementStatus) Label() string {
	switch s {
	case RequirementVerified:
		return "Verified"
	case RequirementFailed:
		return "Failed"
	}
	return "Waiting for tests"
}

func (s TestStatus) Label() string {
	switch s {
	case TestPassed:
		return "Passed"
	case TestFailed:
		return "Failed"
	case TestInProgress:
		return "In progress"
	}
	return "Not run"
}

func RunStatus(steps []StepResult) TestStatus {
	if len(steps) == 0 {
		return TestNotRun
	}
	done := 0
	for _, s := range steps {
		switch s.Outcome {
		case OutcomeFailed:
			return TestFailed
		case OutcomePassed:
			done++
		}
	}
	switch done {
	case len(steps):
		return TestPassed
	case 0:
		return TestNotRun
	}
	return TestInProgress
}

func LatestRun(runs []TestRun) (TestRun, bool) {
	if len(runs) == 0 {
		return TestRun{}, false
	}
	latest := runs[0]
	for _, r := range runs[1:] {
		if r.StartedAt.After(latest.StartedAt) || (r.StartedAt.Equal(latest.StartedAt) && r.ID > latest.ID) {
			latest = r
		}
	}
	return latest, true
}

func LatestRunStatus(runs []TestRun) TestStatus {
	latest, ok := LatestRun(runs)
	if !ok {
		return TestNotRun
	}
	return RunStatus(latest.Steps)
}

func RequirementStatusOf(tests []TestStatus) RequirementStatus {
	if len(tests) == 0 {
		return RequirementWaiting
	}
	passed := 0
	for _, t := range tests {
		switch t {
		case TestFailed:
			return RequirementFailed
		case TestPassed:
			passed++
		}
	}
	if passed == len(tests) {
		return RequirementVerified
	}
	return RequirementWaiting
}

type Progress struct {
	Total    int
	Verified int
	Failed   int
	Waiting  int
}

func (p Progress) Percent() int {
	if p.Total == 0 {
		return 0
	}
	return p.Verified * 100 / p.Total
}

func ProgressOf(statuses []RequirementStatus) Progress {
	p := Progress{Total: len(statuses)}
	for _, s := range statuses {
		switch s {
		case RequirementVerified:
			p.Verified++
		case RequirementFailed:
			p.Failed++
		default:
			p.Waiting++
		}
	}
	return p
}

type Snapshot struct {
	Tests        map[int64]TestStatus
	Requirements map[int64]RequirementStatus
	LastRun      map[int64]TestRun
}

func Evaluate(reqs []Requirement, tests []TestCase, runs []TestRun) Snapshot {
	byTest := map[int64][]TestRun{}
	for _, r := range runs {
		byTest[r.TestCaseID] = append(byTest[r.TestCaseID], r)
	}
	snap := Snapshot{
		Tests:        make(map[int64]TestStatus, len(tests)),
		Requirements: make(map[int64]RequirementStatus, len(reqs)),
		LastRun:      map[int64]TestRun{},
	}
	linked := map[int64][]TestStatus{}
	for _, tc := range tests {
		st := LatestRunStatus(byTest[tc.ID])
		snap.Tests[tc.ID] = st
		if last, ok := LatestRun(byTest[tc.ID]); ok {
			snap.LastRun[tc.ID] = last
		}
		for _, rid := range tc.RequirementIDs {
			linked[rid] = append(linked[rid], st)
		}
	}
	for _, r := range reqs {
		snap.Requirements[r.ID] = RequirementStatusOf(linked[r.ID])
	}
	return snap
}
