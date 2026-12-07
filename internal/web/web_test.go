package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"traceboard/internal/store"
	"traceboard/internal/store/memstore"
	"traceboard/internal/trace"
)

type client struct {
	t *testing.T
	h http.Handler
}

func newClient(t *testing.T, s store.Store) *client {
	t.Helper()
	h, err := New(s, Options{DemoMode: true})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return &client{t: t, h: h}
}

func (c *client) do(method, target string, form url.Values, hdr map[string]string) *httptest.ResponseRecorder {
	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(method, target, body)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

func (c *client) get(target string) string {
	c.t.Helper()
	rec := c.do(http.MethodGet, target, nil, nil)
	if rec.Code != http.StatusOK {
		c.t.Fatalf("GET %s: %d %s", target, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func (c *client) status(method, target string, form url.Values) int {
	return c.do(method, target, form, nil).Code
}

var idRe = regexp.MustCompile(`/(\d+)`)

func (c *client) post(target string, kv ...string) string {
	c.t.Helper()
	form := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		form.Add(kv[i], kv[i+1])
	}
	rec := c.do(http.MethodPost, target, form, nil)
	if rec.Code != http.StatusSeeOther {
		c.t.Fatalf("POST %s: %d %s", target, rec.Code, rec.Body.String())
	}
	return rec.Header().Get("Location")
}

func lastID(loc string) string {
	m := idRe.FindAllStringSubmatch(strings.Split(loc, "#")[0], -1)
	return m[len(m)-1][1]
}

func contains(t *testing.T, body string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("page is missing %q", w)
		}
	}
}

func boardCount(t *testing.T, body, label string) string {
	t.Helper()
	re := regexp.MustCompile(label + ` <span class="count">(\d+)</span>`)
	m := re.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no %s column on board", label)
	}
	return m[1]
}

func TestProbes(t *testing.T) {
	c := newClient(t, memstore.New())
	for _, p := range []string{"/healthz", "/readyz"} {
		if code := c.status(http.MethodGet, p, nil); code != http.StatusOK {
			t.Fatalf("%s: %d", p, code)
		}
	}
	down := newClient(t, failingStore{memstore.New()})
	if code := down.status(http.MethodGet, "/readyz", nil); code != http.StatusServiceUnavailable {
		t.Fatalf("readyz with a dead database: %d", code)
	}
	if code := down.status(http.MethodGet, "/healthz", nil); code != http.StatusOK {
		t.Fatalf("healthz must not depend on the database: %d", code)
	}
	slow := newClient(t, slowStore{memstore.New()})
	start := time.Now()
	if code := slow.status(http.MethodGet, "/readyz", nil); code != http.StatusServiceUnavailable {
		t.Fatalf("readyz with a hanging database: %d", code)
	}
	if took := time.Since(start); took >= time.Second {
		t.Fatalf("readyz must answer before the 1s probe timeout, took %s", took)
	}
}

type slowStore struct{ store.Store }

func (slowStore) Ping(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

type failingStore struct{ store.Store }

func (failingStore) Ping(context.Context) error { return errors.New("down") }
func (failingStore) ListProjects(context.Context) ([]trace.Project, error) {
	return nil, errors.New("down")
}

func TestDemoScenario(t *testing.T) {
	c := newClient(t, memstore.New())

	proj := lastID(c.post("/projects", "name", "Webshop", "description", "Online store"))
	contains(t, c.get("/"), "Webshop", "Online store", "Demo mode")
	c.post("/projects/"+proj+"/epics", "title", "Checkout", "priority", "4")
	c.post("/projects/"+proj+"/epics", "title", "Search", "priority", "1")
	overview := c.get("/projects/" + proj)
	contains(t, overview, "Checkout", "prio-Critical", "Search", "prio-Low")
	epic := regexp.MustCompile(`/epics/(\d+)">Checkout`).FindStringSubmatch(overview)[1]

	req1 := lastID(c.post("/projects/"+proj+"/requirements", "epic", epic, "title", "Pay by card", "acceptance", "Visa accepted\nMastercard accepted"))
	req2 := lastID(c.post("/projects/"+proj+"/requirements", "epic", epic, "title", "Refund an order"))
	contains(t, c.get("/requirements/"+req1), "Pay by card", "<li>Visa accepted</li>", "<li>Mastercard accepted</li>", "waiting for tests")

	test := lastID(c.post("/projects/"+proj+"/tests", "title", "Card payment", "req", req1))
	c.post("/tests/"+test+"/steps", "action", "Open cart", "expected", "Cart shown")
	c.post("/tests/"+test+"/steps", "action", "Pay with Visa", "expected", "Payment accepted")
	contains(t, c.get("/tests/"+test), "Open cart", "Pay with Visa", "This test has not been run yet")
	contains(t, c.get("/requirements/"+req1), "Card payment", "Not run")

	sprint := lastID(c.post("/projects/"+proj+"/sprints", "name", "Sprint 1", "goal", "Checkout", "start", "2026-12-07", "end", "2026-12-14"))
	c.post("/sprints/"+sprint+"/requirements", "requirement", req1)
	c.post("/sprints/"+sprint+"/requirements", "requirement", req2)
	c.post("/sprints/"+sprint+"/state", "state", "active")
	board := c.get("/sprints/" + sprint)
	contains(t, board, "7 Dec 2026", "14 Dec 2026", "state-active", `data-live="/sprints/`+sprint+`"`)
	if boardCount(t, board, "Waiting for tests") != "2" {
		t.Fatalf("both requirements should wait at the start")
	}

	run := lastID(c.post("/tests/"+test+"/runs", "sprint", sprint, "executor", "Baha"))
	contains(t, c.get("/runs/"+run), "Open cart", "Started", "by Baha", "Sprint 1")
	c.post("/runs/"+run+"/steps/1", "outcome", "passed")
	if got := boardCount(t, c.get("/sprints/"+sprint), "Waiting for tests"); got != "2" {
		t.Fatalf("a half-done run keeps the requirement waiting, got %s", got)
	}
	c.post("/runs/"+run+"/steps/2", "outcome", "failed", "actual", "Declined", "evidence", "https://example.com/shot.png")
	board = c.get("/sprints/" + sprint)
	if boardCount(t, board, "Failed") != "1" || boardCount(t, board, "Waiting for tests") != "1" {
		t.Fatalf("a failed step must fail the requirement on the board")
	}
	contains(t, c.get("/runs/"+run), "Actual: Declined", `href="https://example.com/shot.png"`, "test-failed")
	contains(t, c.get("/requirements/"+req1), "status-failed")

	run2 := lastID(c.post("/tests/"+test+"/runs", "sprint", sprint, "executor", "Baha"))
	c.post("/runs/"+run2+"/steps/1", "outcome", "passed")
	c.post("/runs/"+run2+"/steps/2", "outcome", "passed")
	board = c.get("/sprints/" + sprint)
	if boardCount(t, board, "Verified") != "1" || boardCount(t, board, "Failed") != "0" {
		t.Fatalf("the newest run decides the status")
	}
	contains(t, board, "50%")

	history := c.get("/projects/" + proj + "/history")
	contains(t, history, "#"+run, "#"+run2, "Baha", "Card payment")
	contains(t, c.get("/tests/"+test), "#"+run2, "test-passed")
	contains(t, c.get("/epics/"+epic), "Pay by card", "status-verified")
	contains(t, c.get("/projects/"+proj+"/tests"), "Card payment", "REQ-"+req1)
	contains(t, c.get("/projects/"+proj+"/sprints"), "Sprint 1", "50%")
}

func TestRequirementFilters(t *testing.T) {
	c := newClient(t, memstore.New())
	proj := lastID(c.post("/projects", "name", "P"))
	c.post("/projects/"+proj+"/epics", "title", "E1", "priority", "2")
	c.post("/projects/"+proj+"/epics", "title", "E2", "priority", "2")
	page := c.get("/projects/" + proj)
	e1 := regexp.MustCompile(`/epics/(\d+)">E1`).FindStringSubmatch(page)[1]
	e2 := regexp.MustCompile(`/epics/(\d+)">E2`).FindStringSubmatch(page)[1]
	a := lastID(c.post("/projects/"+proj+"/requirements", "epic", e1, "title", "Login with email", "description", "users sign in"))
	c.post("/projects/"+proj+"/requirements", "epic", e2, "title", "Export CSV")
	sp := lastID(c.post("/projects/"+proj+"/sprints", "name", "S"))
	c.post("/requirements/"+a+"/sprint", "sprint", sp)

	count := func(q string) string {
		body := c.get("/projects/" + proj + "/requirements" + q)
		return regexp.MustCompile(`(\d+) requirements?`).FindStringSubmatch(body)[1]
	}
	cases := map[string]string{
		"":                       "2",
		"?epic=" + e1:            "1",
		"?q=sign+in":             "1",
		"?q=nothing":             "0",
		"?sprint=" + sp:          "1",
		"?sprint=none":           "1",
		"?status=waiting":        "2",
		"?status=verified":       "0",
		"?epic=" + e2 + "&q=csv": "1",
	}
	for q, want := range cases {
		if got := count(q); got != want {
			t.Errorf("filter %q: got %s, want %s", q, got, want)
		}
	}
}

func TestTestCaseEditing(t *testing.T) {
	c := newClient(t, memstore.New())
	proj := lastID(c.post("/projects", "name", "P"))
	c.post("/projects/"+proj+"/epics", "title", "E", "priority", "3")
	epic := regexp.MustCompile(`/epics/(\d+)">E`).FindStringSubmatch(c.get("/projects/" + proj))[1]
	r1 := lastID(c.post("/projects/"+proj+"/requirements", "epic", epic, "title", "R1"))
	r2 := lastID(c.post("/projects/"+proj+"/requirements", "epic", epic, "title", "R2"))
	test := lastID(c.post("/projects/"+proj+"/tests", "title", "T", "req", r1))

	if code := c.status(http.MethodPost, "/tests/"+test+"/runs", url.Values{}); code != http.StatusBadRequest {
		t.Fatalf("a test without steps cannot run: %d", code)
	}
	for _, a := range []string{"one", "two", "three"} {
		c.post("/tests/"+test+"/steps", "action", a)
	}
	ids := regexp.MustCompile(`action="/steps/(\d+)/delete"`).FindAllStringSubmatch(c.get("/tests/"+test), -1)
	if len(ids) != 3 {
		t.Fatalf("want 3 steps, got %d", len(ids))
	}
	first, third := ids[0][1], ids[2][1]
	c.post("/steps/"+third+"/move", "test", test, "dir", "up")
	c.post("/steps/"+first+"/move", "test", test, "dir", "down")
	c.post("/steps/"+first+"/delete", "test", test)
	c.post("/steps/"+third+"", "test", test, "action", "three edited", "expected", "ok")
	page := c.get("/tests/" + test)
	if i, j := strings.Index(page, "three edited"), strings.Index(page, "<strong>two</strong>"); i < 0 || j < 0 || i > j {
		t.Fatalf("step order after move/delete/edit is wrong")
	}
	if strings.Contains(page, "<strong>one</strong>") {
		t.Fatalf("deleted step still shown")
	}

	c.post("/tests/"+test, "title", "T renamed", "description", "pre")
	c.post("/tests/"+test+"/links", "req", r1, "req", r2)
	contains(t, c.get("/requirements/"+r2), "T renamed")
	cp := lastID(c.post("/tests/" + test + "/copy"))
	contains(t, c.get("/tests/"+cp), "Copy of T renamed", "three edited", "This test has not been run yet")

	other := lastID(c.post("/projects", "name", "Other"))
	if code := c.status(http.MethodPost, "/steps/"+third, url.Values{"test": {other}, "action": {"x"}}); code != http.StatusNotFound {
		t.Fatalf("a step must be changed through its own test: %d", code)
	}
	if code := c.status(http.MethodPost, "/steps/"+third, url.Values{"action": {"x"}}); code != http.StatusNotFound {
		t.Fatalf("missing test id: %d", code)
	}
}

func TestValidationAndErrors(t *testing.T) {
	c := newClient(t, memstore.New())
	proj := lastID(c.post("/projects", "name", "P"))
	c.post("/projects/"+proj+"/epics", "title", "E", "priority", "2")
	epic := regexp.MustCompile(`/epics/(\d+)">E`).FindStringSubmatch(c.get("/projects/" + proj))[1]
	req := lastID(c.post("/projects/"+proj+"/requirements", "epic", epic, "title", "R"))
	test := lastID(c.post("/projects/"+proj+"/tests", "title", "T", "req", req))
	c.post("/tests/"+test+"/steps", "action", "a")
	run := lastID(c.post("/tests/" + test + "/runs"))
	sprint := lastID(c.post("/projects/"+proj+"/sprints", "name", "S"))

	bad := []struct {
		path string
		form url.Values
		want int
	}{
		{"/projects", url.Values{"name": {"  "}}, http.StatusBadRequest},
		{"/projects/" + proj + "/epics", url.Values{"title": {"x"}, "priority": {"7"}}, http.StatusBadRequest},
		{"/projects/" + proj + "/epics", url.Values{"title": {""}, "priority": {"2"}}, http.StatusBadRequest},
		{"/projects/" + proj + "/requirements", url.Values{"title": {"x"}}, http.StatusBadRequest},
		{"/projects/" + proj + "/requirements", url.Values{"title": {"x"}, "epic": {"99999"}}, http.StatusBadRequest},
		{"/projects/" + proj + "/tests", url.Values{"title": {""}}, http.StatusBadRequest},
		{"/projects/" + proj + "/tests", url.Values{"title": {"x"}, "req": {"99999"}}, http.StatusBadRequest},
		{"/tests/" + test + "/steps", url.Values{"action": {" "}}, http.StatusBadRequest},
		{"/runs/" + run + "/steps/1", url.Values{"outcome": {"maybe"}}, http.StatusBadRequest},
		{"/runs/" + run + "/steps/9", url.Values{"outcome": {"passed"}}, http.StatusNotFound},
		{"/runs/" + run + "/steps/x", url.Values{"outcome": {"passed"}}, http.StatusNotFound},
		{"/runs/" + run + "/steps/1", url.Values{"outcome": {"failed"}, "evidence": {"javascript:alert(1)"}}, http.StatusBadRequest},
		{"/projects/" + proj + "/sprints", url.Values{"name": {"S"}, "start": {"tomorrow"}}, http.StatusBadRequest},
		{"/projects/" + proj + "/sprints", url.Values{"name": {"S"}, "start": {"2026-12-10"}, "end": {"2026-12-01"}}, http.StatusBadRequest},
		{"/sprints/" + sprint + "/state", url.Values{"state": {"closed"}}, http.StatusBadRequest},
		{"/sprints/" + sprint + "/requirements", url.Values{}, http.StatusBadRequest},
		{"/sprints/" + sprint + "/requirements/" + req + "/remove", url.Values{}, http.StatusBadRequest},
		{"/sprints/" + sprint + "/requirements/0/remove", url.Values{}, http.StatusNotFound},
		{"/requirements/" + req + "/sprint", url.Values{"sprint": {"99999"}}, http.StatusBadRequest},
		{"/tests/" + test + "/runs", url.Values{"sprint": {"99999"}}, http.StatusBadRequest},
		{"/projects/99999", url.Values{"name": {"x"}}, http.StatusNotFound},
		{"/epics/99999", url.Values{"title": {"x"}, "priority": {"1"}}, http.StatusNotFound},
		{"/requirements/99999", url.Values{"title": {"x"}, "epic": {epic}}, http.StatusNotFound},
		{"/tests/99999", url.Values{"title": {"x"}}, http.StatusNotFound},
		{"/sprints/99999", url.Values{"name": {"x"}}, http.StatusNotFound},
		{"/projects/abc/epics", url.Values{}, http.StatusNotFound},
	}
	for _, b := range bad {
		if got := c.status(http.MethodPost, b.path, b.form); got != b.want {
			t.Errorf("POST %s %v: got %d, want %d", b.path, b.form, got, b.want)
		}
	}
	for _, p := range []string{"/projects/99999", "/epics/99999", "/requirements/99999", "/tests/99999", "/runs/99999",
		"/sprints/99999", "/projects/x", "/epics/x", "/requirements/x", "/tests/x", "/runs/x", "/sprints/x", "/nowhere"} {
		if got := c.status(http.MethodGet, p, nil); got != http.StatusNotFound {
			t.Errorf("GET %s: got %d, want 404", p, got)
		}
	}
	if rec := c.do(http.MethodGet, "/", nil, nil); rec.Header().Get("Content-Security-Policy") == "" || rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("security headers missing")
	}
	if got := c.status(http.MethodGet, "/static/css/app.css", nil); got != http.StatusOK {
		t.Fatalf("static css: %d", got)
	}
	broken := newClient(t, failingStore{memstore.New()})
	if got := broken.status(http.MethodGet, "/", nil); got != http.StatusInternalServerError {
		t.Fatalf("store failure should be a 500: %d", got)
	}
}

func TestArchivedProjectIsReadOnly(t *testing.T) {
	c := newClient(t, memstore.New())
	proj := lastID(c.post("/projects", "name", "Old", "description", "d"))
	c.post("/projects/"+proj, "name", "Old project", "description", "legacy")
	c.post("/projects/"+proj+"/epics", "title", "E", "priority", "2")
	epic := regexp.MustCompile(`/epics/(\d+)">E`).FindStringSubmatch(c.get("/projects/" + proj))[1]
	req := lastID(c.post("/projects/"+proj+"/requirements", "epic", epic, "title", "R"))
	c.post("/epics/"+epic, "title", "E2", "priority", "3", "description", "x")
	c.post("/requirements/"+req, "epic", epic, "title", "R2", "acceptance", "a")
	test := lastID(c.post("/projects/"+proj+"/tests", "title", "T"))
	sprint := lastID(c.post("/projects/"+proj+"/sprints", "name", "S"))
	c.post("/sprints/"+sprint, "name", "S2", "goal", "g", "start", "2026-12-01", "end", "2026-12-08")
	contains(t, c.get("/sprints/"+sprint), "S2", "1 Dec 2026")

	c.post("/projects/" + proj + "/archive")
	if strings.Contains(c.get("/"), "Old project</strong>") {
		t.Fatalf("archived project should be hidden by default")
	}
	contains(t, c.get("/"), "Show 1 archived project")
	contains(t, c.get("/?archived=1"), "Old project", "Hide archived")
	contains(t, c.get("/projects/"+proj), "read-only", "Unarchive project")

	writes := map[string]url.Values{
		"/projects/" + proj:                    {"name": {"x"}},
		"/projects/" + proj + "/epics":         {"title": {"x"}, "priority": {"1"}},
		"/epics/" + epic:                       {"title": {"x"}, "priority": {"1"}},
		"/projects/" + proj + "/requirements":  {"title": {"x"}, "epic": {epic}},
		"/requirements/" + req:                 {"title": {"x"}, "epic": {epic}},
		"/requirements/" + req + "/sprint":     {"sprint": {sprint}},
		"/projects/" + proj + "/tests":         {"title": {"x"}},
		"/tests/" + test:                       {"title": {"x"}},
		"/tests/" + test + "/links":            {},
		"/tests/" + test + "/copy":             {},
		"/tests/" + test + "/steps":            {"action": {"x"}},
		"/tests/" + test + "/runs":             {},
		"/projects/" + proj + "/sprints":       {"name": {"x"}},
		"/sprints/" + sprint:                   {"name": {"x"}},
		"/sprints/" + sprint + "/state":        {"state": {"active"}},
		"/sprints/" + sprint + "/requirements": {"requirement": {req}},
	}
	for path, form := range writes {
		if got := c.status(http.MethodPost, path, form); got != http.StatusConflict {
			t.Errorf("POST %s on archived project: got %d, want 409", path, got)
		}
	}
	c.post("/projects/" + proj + "/unarchive")
	contains(t, c.get("/"), "Old project")
	c.post("/tests/"+test+"/steps", "action", "a")
}

func TestClosedSprintScopeIsFrozen(t *testing.T) {
	c := newClient(t, memstore.New())
	proj := lastID(c.post("/projects", "name", "P"))
	c.post("/projects/"+proj+"/epics", "title", "E", "priority", "2")
	epic := regexp.MustCompile(`/epics/(\d+)">E`).FindStringSubmatch(c.get("/projects/" + proj))[1]
	r1 := lastID(c.post("/projects/"+proj+"/requirements", "epic", epic, "title", "R1"))
	r2 := lastID(c.post("/projects/"+proj+"/requirements", "epic", epic, "title", "R2"))
	sp := lastID(c.post("/projects/"+proj+"/sprints", "name", "S"))
	next := lastID(c.post("/projects/"+proj+"/sprints", "name", "Next"))
	c.post("/sprints/"+sp+"/requirements", "requirement", r1)
	c.post("/sprints/"+sp+"/state", "state", "active")
	c.post("/sprints/"+sp+"/state", "state", "closed")
	contains(t, c.get("/sprints/"+sp), "state-closed", "cannot change", "Reopen sprint")

	if got := c.status(http.MethodPost, "/sprints/"+sp+"/requirements", url.Values{"requirement": {r2}}); got != http.StatusBadRequest {
		t.Fatalf("adding to a closed sprint: %d", got)
	}
	if got := c.status(http.MethodPost, "/sprints/"+sp+"/requirements/"+r1+"/remove", url.Values{}); got != http.StatusBadRequest {
		t.Fatalf("removing from a closed sprint: %d", got)
	}
	if got := c.status(http.MethodPost, "/sprints/"+next+"/requirements", url.Values{"requirement": {r1}}); got != http.StatusBadRequest {
		t.Fatalf("moving out of a closed sprint: %d", got)
	}
	c.post("/sprints/"+sp+"/state", "state", "active")
	c.post("/sprints/"+next+"/requirements", "requirement", r1)
	contains(t, c.get("/sprints/"+next), "R1")
	c.post("/sprints/" + next + "/requirements/" + r1 + "/remove")
	c.post("/sprints/"+sp+"/state", "state", "planned")
}

func TestCrossSitePostsAreRejected(t *testing.T) {
	c := newClient(t, memstore.New())
	form := url.Values{"name": {"x"}}
	if rec := c.do(http.MethodPost, "/projects", form, map[string]string{"Origin": "https://evil.example"}); rec.Code != http.StatusForbidden {
		t.Fatalf("foreign origin: %d", rec.Code)
	}
	if rec := c.do(http.MethodPost, "/projects", form, map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site fetch: %d", rec.Code)
	}
	if rec := c.do(http.MethodPost, "/projects", form, map[string]string{"Origin": "https://app.example", "X-Forwarded-Host": "app.example"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("same origin behind the proxy: %d", rec.Code)
	}
	if rec := c.do(http.MethodPost, "/projects", url.Values{"name": {strings.Repeat("x", maxBody)}}, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("oversized body: %d", rec.Code)
	}
}

func TestExecutorNameIsRemembered(t *testing.T) {
	c := newClient(t, memstore.New())
	proj := lastID(c.post("/projects", "name", "P"))
	test := lastID(c.post("/projects/"+proj+"/tests", "title", "T"))
	c.post("/tests/"+test+"/steps", "action", "a")
	rec := c.do(http.MethodPost, "/tests/"+test+"/runs", url.Values{"executor": {"Ayşe Yılmaz"}}, nil)
	cookie := rec.Result().Cookies()
	if len(cookie) != 1 || cookie[0].Name != nameCookie || !cookie[0].HttpOnly || !cookie[0].Secure {
		t.Fatalf("name cookie: %+v", cookie)
	}
	body := c.do(http.MethodGet, "/tests/"+test, nil, map[string]string{"Cookie": nameCookie + "=" + cookie[0].Value}).Body.String()
	contains(t, body, `value="Ayşe Yılmaz"`)
}

func TestHistoryPaging(t *testing.T) {
	c := newClient(t, memstore.New())
	proj := lastID(c.post("/projects", "name", "P"))
	test := lastID(c.post("/projects/"+proj+"/tests", "title", "T"))
	c.post("/tests/"+test+"/steps", "action", "a")
	var first, last string
	for i := 0; i < historyPage+1; i++ {
		last = lastID(c.post("/tests/"+test+"/runs", "executor", "qa"))
		if i == 0 {
			first = last
		}
	}
	contains(t, c.get("/projects/"+proj), ">51<")
	page1 := c.get("/projects/" + proj + "/history")
	contains(t, page1, "#"+last, "Page 1", `href="?page=2"`)
	if strings.Contains(page1, `"/runs/`+first+`"`) || strings.Contains(page1, "Newer") {
		t.Fatalf("page 1 must hold only the newest %d runs", historyPage)
	}
	page2 := c.get("/projects/" + proj + "/history?page=2")
	contains(t, page2, `"/runs/`+first+`"`, "Page 2", `href="?page=1"`)
	if strings.Contains(page2, "Older") {
		t.Fatalf("page 2 is the last page")
	}
	contains(t, c.get("/projects/"+proj+"/history?page=9"), "No runs on this page")
	contains(t, c.get("/projects/"+proj+"/history?page=x"), "Page 1")
	contains(t, c.get("/projects/"+proj+"/history?page=99999999999999999"), "Page 100000")
	if n := strings.Count(c.get("/tests/"+test), `href="/runs/`); n != recentRuns {
		t.Fatalf("test page should list the latest %d runs, got %d", recentRuns, n)
	}
}

type runlessStore struct{ store.Store }

func (runlessStore) ListRuns(context.Context, store.RunQuery) ([]trace.TestRun, error) {
	return nil, errors.New("down")
}
func (runlessStore) CountRuns(context.Context, int64) (int, error) { return 0, errors.New("down") }

func TestRunQueryFailures(t *testing.T) {
	mem := memstore.New()
	c := newClient(t, mem)
	proj := lastID(c.post("/projects", "name", "P"))
	test := lastID(c.post("/projects/"+proj+"/tests", "title", "T"))
	sprint := lastID(c.post("/projects/"+proj+"/sprints", "name", "S"))
	broken := newClient(t, runlessStore{mem})
	for _, p := range []string{"/projects/" + proj, "/projects/" + proj + "/history", "/tests/" + test, "/sprints/" + sprint} {
		if got := broken.status(http.MethodGet, p, nil); got != http.StatusInternalServerError {
			t.Fatalf("%s: %d", p, got)
		}
	}
	for _, p := range []string{"/projects/x", "/projects/x/history"} {
		if got := broken.status(http.MethodGet, p, nil); got != http.StatusNotFound {
			t.Fatalf("%s: %d", p, got)
		}
	}
	for _, p := range []string{"/projects/999", "/projects/999/history"} {
		if got := broken.status(http.MethodGet, p, nil); got != http.StatusNotFound {
			t.Fatalf("%s: %d", p, got)
		}
	}
}
