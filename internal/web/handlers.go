package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"traceboard/internal/store"
	"traceboard/internal/trace"
)

const (
	maxName  = 120
	maxTitle = 200
	maxText  = 4000
	maxURL   = 500

	recentRuns  = 50
	historyPage = 50
	maxPage     = 100000
)

const nameCookie = "tb_name"

func sprintKey(id int64) string { return strconv.FormatInt(id, 10) }

func (s *Server) withProject(w http.ResponseWriter, r *http.Request, tab string, fn func(v *projectView) (string, string, any)) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	v, err := s.loadProject(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	name, title, data := fn(v)
	s.render(w, r, http.StatusOK, name, page{Title: title, Project: &v.Project, Tab: tab, Data: data})
}

func (s *Server) mutate(w http.ResponseWriter, r *http.Request, fn func(ctx context.Context, id int64) (string, error)) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	if err := r.ParseForm(); err != nil {
		s.fail(w, r, http.StatusBadRequest, "The form could not be read.")
		return
	}
	to, err := fn(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

type projectsData struct {
	Active   []trace.Project
	Archived []trace.Project
	ShowAll  bool
}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	all, err := s.store.ListProjects(r.Context())
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	d := projectsData{ShowAll: r.URL.Query().Get("archived") == "1"}
	for _, p := range all {
		if p.Archived {
			d.Archived = append(d.Archived, p)
		} else {
			d.Active = append(d.Active, p)
		}
	}
	s.render(w, r, http.StatusOK, "projects", page{Title: "Projects", Data: d})
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.fail(w, r, http.StatusBadRequest, "The form could not be read.")
		return
	}
	name, err := required(r, "name", "Project name", maxName)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	p, err := s.store.CreateProject(r.Context(), trace.Project{Name: name, Description: optional(r, "description", maxText)})
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	redirect(w, r, "/projects/%d", p.ID)
}

type overviewData struct {
	*projectView
	RunCount int
}

func (s *Server) showProject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	v, err := s.loadProject(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	n, err := s.store.CountRuns(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "project", page{Title: v.Project.Name, Project: &v.Project, Tab: "overview", Data: overviewData{projectView: v, RunCount: n}})
}

func (s *Server) updateProject(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableProject(ctx, id); err != nil {
			return "", err
		}
		name, err := required(r, "name", "Project name", maxName)
		if err != nil {
			return "", err
		}
		return "/projects/" + sprintKey(id), s.store.UpdateProject(ctx, trace.Project{ID: id, Name: name, Description: optional(r, "description", maxText)})
	})
}

func (s *Server) archiveProject(archived bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
			return "/projects/" + sprintKey(id), s.store.SetProjectArchived(ctx, id, archived)
		})
	}
}

func parsePriority(r *http.Request) (trace.Priority, error) {
	n, err := strconv.Atoi(r.FormValue("priority"))
	p := trace.Priority(n)
	if err != nil || !p.Valid() {
		return 0, inputError("choose a priority")
	}
	return p, nil
}

func (s *Server) createEpic(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableProject(ctx, id); err != nil {
			return "", err
		}
		title, err := required(r, "title", "Epic title", maxTitle)
		if err != nil {
			return "", err
		}
		prio, err := parsePriority(r)
		if err != nil {
			return "", err
		}
		_, err = s.store.CreateEpic(ctx, trace.Epic{ProjectID: id, Title: title, Description: optional(r, "description", maxText), Priority: prio})
		return "/projects/" + sprintKey(id) + "#epics", err
	})
}

type epicData struct {
	*projectView
	Epic trace.Epic
}

func (s *Server) showEpic(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	e, err := s.store.GetEpic(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	v, err := s.loadProject(r.Context(), e.ProjectID)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "epic", page{Title: e.Title, Project: &v.Project, Tab: "overview", Data: epicData{v, e}})
}

func (s *Server) updateEpic(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		e, err := s.store.GetEpic(ctx, id)
		if err != nil {
			return "", err
		}
		if _, err := s.writableProject(ctx, e.ProjectID); err != nil {
			return "", err
		}
		title, err := required(r, "title", "Epic title", maxTitle)
		if err != nil {
			return "", err
		}
		prio, err := parsePriority(r)
		if err != nil {
			return "", err
		}
		e.Title, e.Description, e.Priority = title, optional(r, "description", maxText), prio
		return "/epics/" + sprintKey(id), s.store.UpdateEpic(ctx, e)
	})
}

type requirementsData struct {
	*projectView
	Filter  reqFilter
	Results []trace.Requirement
}

func (s *Server) listRequirements(w http.ResponseWriter, r *http.Request) {
	s.withProject(w, r, "requirements", func(v *projectView) (string, string, any) {
		q := r.URL.Query()
		epic, _ := strconv.ParseInt(q.Get("epic"), 10, 64)
		f := reqFilter{Epic: epic, Sprint: q.Get("sprint"), Status: q.Get("status"), Query: trace.Clean(q.Get("q"), maxTitle)}
		return "requirements", "Requirements", requirementsData{v, f, v.Filter(f)}
	})
}

func readRequirement(r *http.Request) (trace.Requirement, error) {
	title, err := required(r, "title", "Requirement title", maxTitle)
	if err != nil {
		return trace.Requirement{}, err
	}
	epic := formID(r, "epic")
	if epic == 0 {
		return trace.Requirement{}, inputError("choose an epic")
	}
	return trace.Requirement{
		EpicID: epic, Title: title,
		Description:        optional(r, "description", maxText),
		AcceptanceCriteria: optional(r, "acceptance", maxText),
	}, nil
}

func (s *Server) createRequirement(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableProject(ctx, id); err != nil {
			return "", err
		}
		req, err := readRequirement(r)
		if err != nil {
			return "", err
		}
		req.ProjectID = id
		created, err := s.store.CreateRequirement(ctx, req)
		return "/requirements/" + sprintKey(created.ID), err
	})
}

type requirementData struct {
	*projectView
	Req trace.Requirement
}

func (s *Server) showRequirement(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	req, err := s.store.GetRequirement(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	v, err := s.loadProject(r.Context(), req.ProjectID)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "requirement", page{Title: req.Title, Project: &v.Project, Tab: "requirements", Data: requirementData{v, req}})
}

func (s *Server) updateRequirement(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		cur, err := s.store.GetRequirement(ctx, id)
		if err != nil {
			return "", err
		}
		if _, err := s.writableProject(ctx, cur.ProjectID); err != nil {
			return "", err
		}
		req, err := readRequirement(r)
		if err != nil {
			return "", err
		}
		req.ID = id
		return "/requirements/" + sprintKey(id), s.store.UpdateRequirement(ctx, req)
	})
}

func (s *Server) changeScope(ctx context.Context, reqID, sprintID int64) (trace.Requirement, error) {
	req, err := s.store.GetRequirement(ctx, reqID)
	if err != nil {
		return req, err
	}
	if _, err := s.writableProject(ctx, req.ProjectID); err != nil {
		return req, err
	}
	for _, sid := range []int64{req.SprintID, sprintID} {
		if sid == 0 {
			continue
		}
		sp, err := s.store.GetSprint(ctx, sid)
		if err != nil {
			return req, trace.ErrInvalid
		}
		if sp.State == trace.SprintClosed {
			return req, errClosed
		}
	}
	return req, s.store.SetRequirementSprint(ctx, reqID, sprintID)
}

func (s *Server) setRequirementSprint(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		_, err := s.changeScope(ctx, id, formID(r, "sprint"))
		return "/requirements/" + sprintKey(id), err
	})
}

func (s *Server) listTests(w http.ResponseWriter, r *http.Request) {
	s.withProject(w, r, "tests", func(v *projectView) (string, string, any) {
		return "tests", "Test cases", v
	})
}

func formIDs(r *http.Request, name string) []int64 {
	var out []int64
	for _, raw := range r.Form[name] {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil && id > 0 {
			out = append(out, id)
		}
	}
	return out
}

func (s *Server) createTest(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableProject(ctx, id); err != nil {
			return "", err
		}
		title, err := required(r, "title", "Test case title", maxTitle)
		if err != nil {
			return "", err
		}
		tc, err := s.store.CreateTestCase(ctx, trace.TestCase{
			ProjectID: id, Title: title, Description: optional(r, "description", maxText), RequirementIDs: formIDs(r, "req"),
		})
		return "/tests/" + sprintKey(tc.ID), err
	})
}

type testData struct {
	*projectView
	Test     trace.TestCase
	Steps    []trace.Step
	Runs     []trace.TestRun
	Executor string
}

func (s *Server) showTest(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	tc, err := s.store.GetTestCase(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	steps, err := s.store.ListSteps(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	v, err := s.loadProject(r.Context(), tc.ProjectID)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	runs, err := s.store.ListRuns(r.Context(), store.RunQuery{ProjectID: tc.ProjectID, TestCaseID: id, Limit: recentRuns})
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	d := testData{projectView: v, Test: tc, Steps: steps, Runs: runs}
	if c, err := r.Cookie(nameCookie); err == nil {
		if name, err := url.QueryUnescape(c.Value); err == nil {
			d.Executor = name
		}
	}
	s.render(w, r, http.StatusOK, "test", page{Title: tc.Title, Project: &v.Project, Tab: "tests", Data: d})
}

func (s *Server) writableTest(ctx context.Context, id int64) (trace.TestCase, error) {
	tc, err := s.store.GetTestCase(ctx, id)
	if err != nil {
		return tc, err
	}
	_, err = s.writableProject(ctx, tc.ProjectID)
	return tc, err
}

func (s *Server) updateTest(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		tc, err := s.writableTest(ctx, id)
		if err != nil {
			return "", err
		}
		title, err := required(r, "title", "Test case title", maxTitle)
		if err != nil {
			return "", err
		}
		tc.Title, tc.Description = title, optional(r, "description", maxText)
		return "/tests/" + sprintKey(id), s.store.UpdateTestCase(ctx, tc)
	})
}

func (s *Server) setTestLinks(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableTest(ctx, id); err != nil {
			return "", err
		}
		return "/tests/" + sprintKey(id) + "#links", s.store.SetTestCaseLinks(ctx, id, formIDs(r, "req"))
	})
}

func (s *Server) copyTest(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableTest(ctx, id); err != nil {
			return "", err
		}
		cp, err := s.store.CopyTestCase(ctx, id)
		return "/tests/" + sprintKey(cp.ID), err
	})
}

func readStep(r *http.Request) (trace.Step, error) {
	action, err := required(r, "action", "Step action", maxText)
	if err != nil {
		return trace.Step{}, err
	}
	return trace.Step{Action: action, Expected: optional(r, "expected", maxText)}, nil
}

func (s *Server) addStep(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableTest(ctx, id); err != nil {
			return "", err
		}
		st, err := readStep(r)
		if err != nil {
			return "", err
		}
		st.TestCaseID = id
		_, err = s.store.AddStep(ctx, st)
		return "/tests/" + sprintKey(id) + "#steps", err
	})
}

func (s *Server) writableStep(ctx context.Context, stepID, testID int64) error {
	if testID == 0 {
		return trace.ErrNotFound
	}
	steps, err := s.store.ListSteps(ctx, testID)
	if err != nil {
		return err
	}
	for _, st := range steps {
		if st.ID == stepID {
			_, err := s.writableTest(ctx, testID)
			return err
		}
	}
	return trace.ErrNotFound
}

func (s *Server) stepAction(w http.ResponseWriter, r *http.Request, fn func(ctx context.Context, stepID int64) error) {
	s.mutate(w, r, func(ctx context.Context, stepID int64) (string, error) {
		testID := formID(r, "test")
		if err := s.writableStep(ctx, stepID, testID); err != nil {
			return "", err
		}
		return "/tests/" + sprintKey(testID) + "#steps", fn(ctx, stepID)
	})
}

func (s *Server) updateStep(w http.ResponseWriter, r *http.Request) {
	s.stepAction(w, r, func(ctx context.Context, stepID int64) error {
		st, err := readStep(r)
		if err != nil {
			return err
		}
		st.ID = stepID
		return s.store.UpdateStep(ctx, st)
	})
}

func (s *Server) deleteStep(w http.ResponseWriter, r *http.Request) {
	s.stepAction(w, r, func(ctx context.Context, stepID int64) error { return s.store.DeleteStep(ctx, stepID) })
}

func (s *Server) moveStep(w http.ResponseWriter, r *http.Request) {
	s.stepAction(w, r, func(ctx context.Context, stepID int64) error {
		delta := 1
		if r.FormValue("dir") == "up" {
			delta = -1
		}
		return s.store.MoveStep(ctx, stepID, delta)
	})
}

func (s *Server) startRun(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableTest(ctx, id); err != nil {
			return "", err
		}
		who := optional(r, "executor", maxName)
		run, err := s.store.StartRun(ctx, id, formID(r, "sprint"), who)
		if err != nil {
			if errors.Is(err, trace.ErrInvalid) {
				return "", inputError("add at least one step before running the test, and pick a sprint of this project")
			}
			return "", err
		}
		http.SetCookie(w, &http.Cookie{
			Name: nameCookie, Value: url.QueryEscape(who), Path: "/", MaxAge: int((180 * 24 * time.Hour).Seconds()),
			HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
		})
		return "/runs/" + sprintKey(run.ID), nil
	})
}

type runData struct {
	*projectView
	Run    trace.TestRun
	Test   trace.TestCase
	Status trace.TestStatus
}

func (s *Server) showRun(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	run, err := s.store.GetRun(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	tc, err := s.store.GetTestCase(r.Context(), run.TestCaseID)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	v, err := s.loadProject(r.Context(), tc.ProjectID)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	d := runData{projectView: v, Run: run, Test: tc, Status: trace.RunStatus(run.Steps)}
	s.render(w, r, http.StatusOK, "run", page{Title: "Run of " + tc.Title, Project: &v.Project, Tab: "tests", Data: d})
}

func (s *Server) setStepResult(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		pos, err := strconv.Atoi(r.PathValue("pos"))
		if err != nil {
			return "", trace.ErrNotFound
		}
		run, err := s.store.GetRun(ctx, id)
		if err != nil {
			return "", err
		}
		if _, err := s.writableTest(ctx, run.TestCaseID); err != nil {
			return "", err
		}
		res := trace.StepResult{
			Outcome:  trace.Outcome(r.FormValue("outcome")),
			Actual:   optional(r, "actual", maxText),
			Evidence: optional(r, "evidence", maxURL),
		}
		if res.Evidence != "" && !validURL(res.Evidence) {
			return "", inputError("evidence must be a http(s) link")
		}
		return "/runs/" + sprintKey(id) + "#step-" + strconv.Itoa(pos), s.store.SetStepOutcome(ctx, id, pos, res)
	})
}

func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func (s *Server) listSprints(w http.ResponseWriter, r *http.Request) {
	s.withProject(w, r, "sprints", func(v *projectView) (string, string, any) {
		return "sprints", "Sprints", v
	})
}

func readSprint(r *http.Request) (trace.Sprint, error) {
	name, err := required(r, "name", "Sprint name", maxName)
	if err != nil {
		return trace.Sprint{}, err
	}
	sp := trace.Sprint{Name: name, Goal: optional(r, "goal", maxText)}
	for _, f := range []struct {
		key string
		dst *time.Time
	}{{"start", &sp.StartDate}, {"end", &sp.EndDate}} {
		if raw := strings.TrimSpace(r.FormValue(f.key)); raw != "" {
			d, err := time.Parse("2006-01-02", raw)
			if err != nil {
				return sp, inputError("dates must look like 2026-12-31")
			}
			*f.dst = d
		}
	}
	if !sp.StartDate.IsZero() && !sp.EndDate.IsZero() && sp.EndDate.Before(sp.StartDate) {
		return sp, inputError("the end date is before the start date")
	}
	return sp, nil
}

func (s *Server) createSprint(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableProject(ctx, id); err != nil {
			return "", err
		}
		sp, err := readSprint(r)
		if err != nil {
			return "", err
		}
		sp.ProjectID = id
		created, err := s.store.CreateSprint(ctx, sp)
		return "/sprints/" + sprintKey(created.ID), err
	})
}

type sprintData struct {
	*projectView
	Sprint   trace.Sprint
	Scope    []trace.Requirement
	Progress trace.Progress
	Runs     []trace.TestRun
}

func (s *Server) showSprint(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	sp, err := s.store.GetSprint(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	v, err := s.loadProject(r.Context(), sp.ProjectID)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	runs, err := s.store.ListRuns(r.Context(), store.RunQuery{ProjectID: sp.ProjectID, SprintID: id, Limit: recentRuns})
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	scope := v.ReqsInSprint(id)
	d := sprintData{projectView: v, Sprint: sp, Scope: scope, Progress: v.Progress(scope), Runs: runs}
	s.render(w, r, http.StatusOK, "sprint", page{Title: sp.Name, Project: &v.Project, Tab: "sprints", Data: d})
}

func (s *Server) writableSprint(ctx context.Context, id int64) (trace.Sprint, error) {
	sp, err := s.store.GetSprint(ctx, id)
	if err != nil {
		return sp, err
	}
	_, err = s.writableProject(ctx, sp.ProjectID)
	return sp, err
}

func (s *Server) updateSprint(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableSprint(ctx, id); err != nil {
			return "", err
		}
		sp, err := readSprint(r)
		if err != nil {
			return "", err
		}
		sp.ID = id
		return "/sprints/" + sprintKey(id), s.store.UpdateSprint(ctx, sp)
	})
}

func (s *Server) setSprintState(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		if _, err := s.writableSprint(ctx, id); err != nil {
			return "", err
		}
		state := trace.SprintState(r.FormValue("state"))
		if err := s.store.SetSprintState(ctx, id, state); err != nil {
			if errors.Is(err, trace.ErrInvalid) {
				return "", inputError("a sprint goes planned → active → closed (and can be reopened)")
			}
			return "", err
		}
		return "/sprints/" + sprintKey(id), nil
	})
}

func (s *Server) addToSprint(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		reqID := formID(r, "requirement")
		if reqID == 0 {
			return "", inputError("choose a requirement")
		}
		_, err := s.changeScope(ctx, reqID, id)
		return "/sprints/" + sprintKey(id) + "#scope", err
	})
}

func (s *Server) removeFromSprint(w http.ResponseWriter, r *http.Request) {
	s.mutate(w, r, func(ctx context.Context, id int64) (string, error) {
		reqID, ok := pathID(r, "rid")
		if !ok {
			return "", trace.ErrNotFound
		}
		req, err := s.store.GetRequirement(ctx, reqID)
		if err != nil {
			return "", err
		}
		if req.SprintID != id {
			return "", inputError("that requirement is not in this sprint")
		}
		_, err = s.changeScope(ctx, reqID, 0)
		return "/sprints/" + sprintKey(id) + "#scope", err
	})
}

type historyData struct {
	*projectView
	Runs []trace.TestRun
	Page int
	Next bool
}

func (s *Server) showHistory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
		return
	}
	pg, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || pg < 1 {
		pg = 1
	}
	pg = min(pg, maxPage)
	v, err := s.loadProject(r.Context(), id)
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	runs, err := s.store.ListRuns(r.Context(), store.RunQuery{ProjectID: id, Limit: historyPage + 1, Offset: (pg - 1) * historyPage})
	if err != nil {
		s.failErr(w, r, err)
		return
	}
	d := historyData{projectView: v, Runs: runs, Page: pg}
	if len(runs) > historyPage {
		d.Runs, d.Next = runs[:historyPage], true
	}
	s.render(w, r, http.StatusOK, "history", page{Title: "History", Project: &v.Project, Tab: "history", Data: d})
}
