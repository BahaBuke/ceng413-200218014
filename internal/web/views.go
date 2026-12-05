package web

import (
	"context"
	"slices"
	"strings"

	"traceboard/internal/trace"
)

type projectView struct {
	Project trace.Project
	Epics   []trace.Epic
	Reqs    []trace.Requirement
	Tests   []trace.TestCase
	Sprints []trace.Sprint
	Runs    []trace.TestRun
	Snap    trace.Snapshot

	epics   map[int64]trace.Epic
	sprints map[int64]trace.Sprint
	tests   map[int64]trace.TestCase
	reqs    map[int64]trace.Requirement
}

func (s *Server) loadProject(ctx context.Context, id int64) (*projectView, error) {
	p, err := s.store.GetProject(ctx, id)
	if err != nil {
		return nil, err
	}
	v := &projectView{Project: p}
	if v.Epics, err = s.store.ListEpics(ctx, id); err != nil {
		return nil, err
	}
	if v.Reqs, err = s.store.ListRequirements(ctx, id); err != nil {
		return nil, err
	}
	if v.Tests, err = s.store.ListTestCases(ctx, id); err != nil {
		return nil, err
	}
	if v.Sprints, err = s.store.ListSprints(ctx, id); err != nil {
		return nil, err
	}
	if v.Runs, err = s.store.ListRuns(ctx, id); err != nil {
		return nil, err
	}
	v.Snap = trace.Evaluate(v.Reqs, v.Tests, v.Runs)
	v.epics = index(v.Epics, func(e trace.Epic) int64 { return e.ID })
	v.sprints = index(v.Sprints, func(sp trace.Sprint) int64 { return sp.ID })
	v.tests = index(v.Tests, func(t trace.TestCase) int64 { return t.ID })
	v.reqs = index(v.Reqs, func(r trace.Requirement) int64 { return r.ID })
	return v, nil
}

func index[T any](items []T, key func(T) int64) map[int64]T {
	m := make(map[int64]T, len(items))
	for _, it := range items {
		m[key(it)] = it
	}
	return m
}

func (v *projectView) Epic(id int64) trace.Epic       { return v.epics[id] }
func (v *projectView) Sprint(id int64) trace.Sprint   { return v.sprints[id] }
func (v *projectView) Test(id int64) trace.TestCase   { return v.tests[id] }
func (v *projectView) Req(id int64) trace.Requirement { return v.reqs[id] }
func (v *projectView) ReqStatus(id int64) trace.RequirementStatus {
	return v.Snap.Requirements[id]
}
func (v *projectView) TestStatus(id int64) trace.TestStatus { return v.Snap.Tests[id] }

func (v *projectView) LastRun(testID int64) *trace.TestRun {
	if r, ok := v.Snap.LastRun[testID]; ok {
		return &r
	}
	return nil
}

func (v *projectView) TestsFor(reqID int64) []trace.TestCase {
	var out []trace.TestCase
	for _, t := range v.Tests {
		if slices.Contains(t.RequirementIDs, reqID) {
			out = append(out, t)
		}
	}
	return out
}

func (v *projectView) ReqsOfEpic(epicID int64) []trace.Requirement {
	return v.filterReqs(func(r trace.Requirement) bool { return r.EpicID == epicID })
}

func (v *projectView) ReqsInSprint(sprintID int64) []trace.Requirement {
	return v.filterReqs(func(r trace.Requirement) bool { return r.SprintID == sprintID })
}

func (v *projectView) ReqsNotInSprint(sprintID int64) []trace.Requirement {
	return v.filterReqs(func(r trace.Requirement) bool { return r.SprintID != sprintID })
}

func (v *projectView) ReqsInSprintWith(sprintID int64, st trace.RequirementStatus) []trace.Requirement {
	return v.filterReqs(func(r trace.Requirement) bool { return r.SprintID == sprintID && v.ReqStatus(r.ID) == st })
}

func (v *projectView) filterReqs(keep func(trace.Requirement) bool) []trace.Requirement {
	var out []trace.Requirement
	for _, r := range v.Reqs {
		if keep(r) {
			out = append(out, r)
		}
	}
	return out
}

func (v *projectView) Progress(reqs []trace.Requirement) trace.Progress {
	st := make([]trace.RequirementStatus, len(reqs))
	for i, r := range reqs {
		st[i] = v.ReqStatus(r.ID)
	}
	return trace.ProgressOf(st)
}

func (v *projectView) RunsOf(testID int64) []trace.TestRun {
	var out []trace.TestRun
	for _, r := range v.Runs {
		if r.TestCaseID == testID {
			out = append(out, r)
		}
	}
	return out
}

func (v *projectView) RunsInSprint(sprintID int64) []trace.TestRun {
	var out []trace.TestRun
	for _, r := range v.Runs {
		if r.SprintID == sprintID {
			out = append(out, r)
		}
	}
	return out
}

func (v *projectView) Links(t trace.TestCase, reqID int64) bool {
	return slices.Contains(t.RequirementIDs, reqID)
}

type reqFilter struct {
	Epic   int64
	Sprint string
	Status string
	Query  string
}

func (f reqFilter) Active() bool {
	return f.Epic != 0 || f.Sprint != "" || f.Status != "" || f.Query != ""
}

func (v *projectView) Filter(f reqFilter) []trace.Requirement {
	q := strings.ToLower(f.Query)
	return v.filterReqs(func(r trace.Requirement) bool {
		if f.Epic != 0 && r.EpicID != f.Epic {
			return false
		}
		switch f.Sprint {
		case "":
		case "none":
			if r.SprintID != 0 {
				return false
			}
		default:
			if sprintKey(r.SprintID) != f.Sprint {
				return false
			}
		}
		if f.Status != "" && string(v.ReqStatus(r.ID)) != f.Status {
			return false
		}
		if q != "" && !strings.Contains(strings.ToLower(r.Title+" "+r.Description+" "+r.AcceptanceCriteria), q) {
			return false
		}
		return true
	})
}
