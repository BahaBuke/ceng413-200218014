package trace

import (
	"errors"
	"strings"
	"time"
)

type Priority int

const (
	PriorityLow Priority = iota + 1
	PriorityMedium
	PriorityHigh
	PriorityCritical
)

var Priorities = []Priority{PriorityCritical, PriorityHigh, PriorityMedium, PriorityLow}

func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "Low"
	case PriorityMedium:
		return "Medium"
	case PriorityHigh:
		return "High"
	case PriorityCritical:
		return "Critical"
	}
	return "Unknown"
}

func (p Priority) Valid() bool { return p >= PriorityLow && p <= PriorityCritical }

type SprintState string

const (
	SprintPlanned SprintState = "planned"
	SprintActive  SprintState = "active"
	SprintClosed  SprintState = "closed"
)

var SprintStates = []SprintState{SprintPlanned, SprintActive, SprintClosed}

func (s SprintState) Valid() bool {
	return s == SprintPlanned || s == SprintActive || s == SprintClosed
}

func (s SprintState) CanMoveTo(next SprintState) bool {
	switch s {
	case SprintPlanned:
		return next == SprintActive
	case SprintActive:
		return next == SprintClosed || next == SprintPlanned
	case SprintClosed:
		return next == SprintActive
	}
	return false
}

type Project struct {
	ID          int64
	Name        string
	Description string
	Archived    bool
	CreatedAt   time.Time
}

type Epic struct {
	ID          int64
	ProjectID   int64
	Title       string
	Description string
	Priority    Priority
	CreatedAt   time.Time
}

type Requirement struct {
	ID                 int64
	ProjectID          int64
	EpicID             int64
	Title              string
	Description        string
	AcceptanceCriteria string
	SprintID           int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type TestCase struct {
	ID             int64
	ProjectID      int64
	Title          string
	Description    string
	RequirementIDs []int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Step struct {
	ID         int64
	TestCaseID int64
	Position   int
	Action     string
	Expected   string
}

type Sprint struct {
	ID        int64
	ProjectID int64
	Name      string
	Goal      string
	StartDate time.Time
	EndDate   time.Time
	State     SprintState
	CreatedAt time.Time
}

type TestRun struct {
	ID         int64
	TestCaseID int64
	SprintID   int64
	ExecutedBy string
	StartedAt  time.Time
	Steps      []StepResult
}

type StepResult struct {
	StepID   int64
	Position int
	Action   string
	Expected string
	Outcome  Outcome
	Actual   string
	Evidence string
}

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid input")
)

func Clean(s string, max int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}
