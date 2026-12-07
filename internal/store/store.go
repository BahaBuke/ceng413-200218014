package store

import (
	"context"

	"traceboard/internal/trace"
)

type Store interface {
	Ping(ctx context.Context) error

	CreateProject(ctx context.Context, p trace.Project) (trace.Project, error)
	UpdateProject(ctx context.Context, p trace.Project) error
	SetProjectArchived(ctx context.Context, id int64, archived bool) error
	GetProject(ctx context.Context, id int64) (trace.Project, error)
	ListProjects(ctx context.Context) ([]trace.Project, error)

	CreateEpic(ctx context.Context, e trace.Epic) (trace.Epic, error)
	UpdateEpic(ctx context.Context, e trace.Epic) error
	GetEpic(ctx context.Context, id int64) (trace.Epic, error)
	ListEpics(ctx context.Context, projectID int64) ([]trace.Epic, error)

	CreateRequirement(ctx context.Context, r trace.Requirement) (trace.Requirement, error)
	UpdateRequirement(ctx context.Context, r trace.Requirement) error
	GetRequirement(ctx context.Context, id int64) (trace.Requirement, error)
	ListRequirements(ctx context.Context, projectID int64) ([]trace.Requirement, error)
	SetRequirementSprint(ctx context.Context, requirementID, sprintID int64) error

	CreateTestCase(ctx context.Context, t trace.TestCase) (trace.TestCase, error)
	UpdateTestCase(ctx context.Context, t trace.TestCase) error
	GetTestCase(ctx context.Context, id int64) (trace.TestCase, error)
	ListTestCases(ctx context.Context, projectID int64) ([]trace.TestCase, error)
	SetTestCaseLinks(ctx context.Context, testCaseID int64, requirementIDs []int64) error
	CopyTestCase(ctx context.Context, id int64) (trace.TestCase, error)

	ListSteps(ctx context.Context, testCaseID int64) ([]trace.Step, error)
	AddStep(ctx context.Context, s trace.Step) (trace.Step, error)
	UpdateStep(ctx context.Context, s trace.Step) error
	DeleteStep(ctx context.Context, stepID int64) error
	MoveStep(ctx context.Context, stepID int64, delta int) error

	CreateSprint(ctx context.Context, s trace.Sprint) (trace.Sprint, error)
	UpdateSprint(ctx context.Context, s trace.Sprint) error
	SetSprintState(ctx context.Context, id int64, state trace.SprintState) error
	GetSprint(ctx context.Context, id int64) (trace.Sprint, error)
	ListSprints(ctx context.Context, projectID int64) ([]trace.Sprint, error)

	StartRun(ctx context.Context, testCaseID, sprintID int64, executedBy string) (trace.TestRun, error)
	GetRun(ctx context.Context, id int64) (trace.TestRun, error)
	SetStepOutcome(ctx context.Context, runID int64, position int, r trace.StepResult) error
	ListRuns(ctx context.Context, q RunQuery) ([]trace.TestRun, error)
	LatestRuns(ctx context.Context, projectID int64) ([]trace.TestRun, error)
	CountRuns(ctx context.Context, projectID int64) (int, error)
}

type RunQuery struct {
	ProjectID  int64
	TestCaseID int64
	SprintID   int64
	Limit      int
	Offset     int
}
