package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// envMap builds a getenv function from a map, so tests never touch the real environment.
func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func newTestServer(t *testing.T, env map[string]string) http.Handler {
	t.Helper()
	h, err := newServer(loadConfig(envMap(env)))
	if err != nil {
		t.Fatalf("newServer: %v", err)
	}
	return h
}

func do(h http.Handler, method, target string, body io.Reader, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, body)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestProbesReturn200(t *testing.T) {
	h := newTestServer(t, nil)
	for _, p := range []string{"/healthz", "/readyz"} {
		rec := do(h, http.MethodGet, p, nil, nil)
		if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Errorf("%s: got %d %q", p, rec.Code, rec.Body.String())
		}
	}
}

func TestProbesBypassAuth(t *testing.T) {
	h := newTestServer(t, map[string]string{"VK_AUTH_URL": "https://auth.example", "VK_AUTH_PATH": "p/s"})
	if rec := do(h, http.MethodGet, "/healthz", nil, nil); rec.Code != http.StatusOK {
		t.Fatalf("healthz behind auth: %d", rec.Code)
	}
	if rec := do(h, http.MethodGet, "/readyz", nil, nil); rec.Code != http.StatusOK {
		t.Fatalf("readyz behind auth: %d", rec.Code)
	}
	rec := do(h, http.MethodGet, "/app", nil, nil)
	if rec.Code != http.StatusFound || !strings.HasPrefix(rec.Header().Get("Location"), "https://auth.example/auth/p/s/login?return_to=") {
		t.Fatalf("/app should redirect to login, got %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg := loadConfig(envMap(nil))
	if cfg.Port != "8080" || cfg.AI.Enabled() || cfg.Mail.Enabled() || cfg.Auth.Enabled() {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.AI.Model != "gpt-4o-mini" {
		t.Fatalf("default model: %q", cfg.AI.Model)
	}
	cfg = loadConfig(envMap(map[string]string{
		"PORT": "9000", "VK_AVAILABLE_LLM_MODELS": `["a","b"]`, "VK_LLM_MODEL": "x",
	}))
	if cfg.Port != "9000" || cfg.AI.Model != "a" {
		t.Fatalf("model should fall back to first available: %+v", cfg.AI)
	}
	cfg = loadConfig(envMap(map[string]string{"VK_AVAILABLE_LLM_MODELS": "not json"}))
	if cfg.AI.Models != nil {
		t.Fatalf("bad JSON should be ignored")
	}
}

func TestHomeDefaultsToTurkish(t *testing.T) {
	h := newTestServer(t, nil)
	rec := do(h, http.MethodGet, "/", nil, nil)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `<html lang="tr">`) {
		t.Fatalf("home: %d", rec.Code)
	}
	for _, want := range []string{
		"Unofficial student demo. Not affiliated with Okan University.",
		"/static/img/seal.svg", "/static/img/pcb.svg", "console-lines", "faculty-strip",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home page missing %q", want)
		}
	}
	if strings.Contains(body, "googleapis") || strings.Contains(body, "cdn.") {
		t.Errorf("page must not load anything from a CDN")
	}
}

func TestLanguageSwitch(t *testing.T) {
	h := newTestServer(t, nil)
	rec := do(h, http.MethodGet, "/?lang=en", nil, nil)
	if !strings.Contains(rec.Body.String(), `<html lang="en">`) {
		t.Fatalf("query param should switch to English")
	}
	cookie := rec.Result().Cookies()
	if len(cookie) == 0 || cookie[0].Name != langCookie || cookie[0].Value != "en" {
		t.Fatalf("lang cookie not set: %v", cookie)
	}
	rec = do(h, http.MethodGet, "/chat", nil, map[string]string{"Cookie": "lang=en"})
	if !strings.Contains(rec.Body.String(), `<html lang="en">`) {
		t.Fatalf("cookie should keep English")
	}
	rec = do(h, http.MethodGet, "/?lang=de", nil, nil)
	if !strings.Contains(rec.Body.String(), `<html lang="tr">`) {
		t.Fatalf("unknown language should fall back to Turkish")
	}
	if translate("en", "missing.key") != "missing.key" {
		t.Fatalf("missing key should return the key")
	}
}

func TestSecurityHeadersAndNotFound(t *testing.T) {
	h := newTestServer(t, nil)
	rec := do(h, http.MethodGet, "/does-not-exist", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "default-src 'self'") || !strings.Contains(csp, "script-src 'self'") {
		t.Fatalf("CSP missing: %q", csp)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("nosniff missing")
	}
	rec = do(h, http.MethodGet, "/static/fonts/red-hat-text-latin-wght-normal.woff2", nil, nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") == "" {
		t.Fatalf("self-hosted font not served: %d", rec.Code)
	}
}

func TestChatNotConfigured(t *testing.T) {
	h := newTestServer(t, nil)
	rec := do(h, http.MethodGet, "/chat", nil, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "AI not configured") {
		t.Fatalf("chat page should say AI not configured")
	}
	rec = do(h, http.MethodPost, "/chat", strings.NewReader(`{"message":"hi"}`), nil)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("POST /chat without AI: %d", rec.Code)
	}
}

func fakeGateway(t *testing.T, status int, reply string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" {
			http.Error(w, "bad", http.StatusUnauthorized)
			return
		}
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in["model"] == "" {
			http.Error(w, "no model", http.StatusBadRequest)
			return
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": reply}}},
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestChatWithGateway(t *testing.T) {
	gw := fakeGateway(t, http.StatusOK, " Merhaba! ")
	env := map[string]string{
		"VK_LLM_API_KEY": "test-key", "VK_LLM_BASE_URL": gw.URL + "/",
		"VK_AVAILABLE_LLM_MODELS": `["m1","m2"]`,
	}
	h := newTestServer(t, env)

	page := do(h, http.MethodGet, "/chat", nil, nil).Body.String()
	if strings.Contains(page, "AI not configured") || !strings.Contains(page, `value="m2"`) {
		t.Fatalf("chat page should list models when configured")
	}
	if strings.Contains(page, "test-key") {
		t.Fatalf("API key leaked into the page")
	}

	body := `{"message":"selam","model":"m2","history":[{"role":"user","content":"a"},{"role":"system","content":"x"},{"role":"assistant","content":"b"}]}`
	rec := do(h, http.MethodPost, "/chat", strings.NewReader(body), map[string]string{"Origin": "http://example.com"})
	if rec.Code != http.StatusOK {
		t.Fatalf("chat: %d %s", rec.Code, rec.Body.String())
	}
	var out map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out["reply"] != "Merhaba!" || out["model"] != "m2" {
		t.Fatalf("unexpected reply: %v", out)
	}

	for _, bad := range []string{`{"message":""}`, `not json`, `{"message":"` + strings.Repeat("x", 2001) + `"}`} {
		if rec := do(h, http.MethodPost, "/chat", strings.NewReader(bad), nil); rec.Code != http.StatusBadRequest {
			t.Errorf("bad input %q: %d", bad[:min(len(bad), 20)], rec.Code)
		}
	}
}

func TestChatGatewayErrors(t *testing.T) {
	gw := fakeGateway(t, http.StatusTooManyRequests, "")
	h := newTestServer(t, map[string]string{"VK_LLM_API_KEY": "test-key", "VK_LLM_BASE_URL": gw.URL})
	if rec := do(h, http.MethodPost, "/chat", strings.NewReader(`{"message":"hi"}`), nil); rec.Code != http.StatusBadGateway {
		t.Fatalf("gateway error should be 502, got %d", rec.Code)
	}
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[]}`))
	}))
	defer empty.Close()
	h = newTestServer(t, map[string]string{"VK_LLM_API_KEY": "k", "VK_LLM_BASE_URL": empty.URL})
	if rec := do(h, http.MethodPost, "/chat", strings.NewReader(`{"message":"hi"}`), nil); rec.Code != http.StatusBadGateway {
		t.Fatalf("empty answer should be 502, got %d", rec.Code)
	}
}

func TestCrossSiteRejected(t *testing.T) {
	h := newTestServer(t, nil)
	rec := do(h, http.MethodPost, "/chat", strings.NewReader(`{}`), map[string]string{"Origin": "https://evil.example"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin POST: %d", rec.Code)
	}
	rec = do(h, http.MethodPost, "/mail", strings.NewReader(""), map[string]string{"Sec-Fetch-Site": "cross-site"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST: %d", rec.Code)
	}
}

func TestMailDisabled(t *testing.T) {
	h := newTestServer(t, nil)
	page := do(h, http.MethodGet, "/mail", nil, nil).Body.String()
	if !strings.Contains(page, "<fieldset disabled>") {
		t.Fatalf("form should be disabled without VK_MAIL_*")
	}
	h = newTestServer(t, map[string]string{"VK_MAIL_API_URL": "http://x", "VK_MAIL_TOKEN": "t"})
	page = do(h, http.MethodGet, "/mail?lang=en", nil, nil).Body.String()
	if !strings.Contains(page, "CONTACT_TO") || !strings.Contains(page, "<fieldset disabled>") {
		t.Fatalf("form should explain missing recipient")
	}
	form := url.Values{"name": {"A"}, "email": {"a@b.co"}, "message": {"hello there!"}}.Encode()
	rec := do(h, http.MethodPost, "/mail", strings.NewReader(form), map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("POST without recipient: %d", rec.Code)
	}
}

func TestMailSend(t *testing.T) {
	var got map[string]any
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer mail-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer gw.Close()
	env := map[string]string{"VK_MAIL_API_URL": gw.URL, "VK_MAIL_TOKEN": "mail-token", "CONTACT_TO": "owner@example.com"}
	h := newTestServer(t, env)
	ct := map[string]string{"Content-Type": "application/x-www-form-urlencoded"}

	form := url.Values{"name": {"Ayşe"}, "email": {"ayse@example.com"}, "message": {"Merhaba, proje çok güzel."}}.Encode()
	rec := do(h, http.MethodPost, "/mail", strings.NewReader(form), ct)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/mail?sent=1" {
		t.Fatalf("send: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if to, _ := got["to"].([]any); len(to) != 1 || to[0] != "owner@example.com" {
		t.Fatalf("recipient: %v", got["to"])
	}
	if !strings.Contains(got["text"].(string), "ayse@example.com") {
		t.Fatalf("visitor address should be in the text")
	}
	if page := do(h, http.MethodGet, "/mail?sent=1", nil, nil).Body.String(); !strings.Contains(page, "notice-ok") {
		t.Fatalf("success notice missing")
	}

	bad := url.Values{"name": {"A"}, "email": {"not-an-email"}, "message": {"short"}}.Encode()
	if rec := do(h, http.MethodPost, "/mail", strings.NewReader(bad), ct); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid input: %d", rec.Code)
	}

	bot := url.Values{"name": {"A"}, "email": {"a@b.co"}, "message": {"hello there!"}, "website": {"spam"}}.Encode()
	got = nil
	if rec := do(h, http.MethodPost, "/mail", strings.NewReader(bot), ct); rec.Code != http.StatusSeeOther || got != nil {
		t.Fatalf("honeypot should be dropped silently")
	}

	// Two more sends hit the limit of 3 per 10 minutes.
	_ = do(h, http.MethodPost, "/mail", strings.NewReader(form), ct)
	_ = do(h, http.MethodPost, "/mail", strings.NewReader(form), ct)
	if rec := do(h, http.MethodPost, "/mail", strings.NewReader(form), ct); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limit: %d", rec.Code)
	}
}

func TestMailGatewayFailure(t *testing.T) {
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer gw.Close()
	h := newTestServer(t, map[string]string{"VK_MAIL_API_URL": gw.URL, "VK_MAIL_TOKEN": "t", "CONTACT_TO": "o@example.com"})
	form := url.Values{"name": {"A"}, "email": {"a@b.co"}, "message": {"hello there!"}}.Encode()
	rec := do(h, http.MethodPost, "/mail", strings.NewReader(form), map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "notice-err") {
		t.Fatalf("gateway failure: %d", rec.Code)
	}
}

func TestControlPanelNeverShowsValues(t *testing.T) {
	secret := "postgres://user:SuperSecret123@db:5432/app"
	t.Setenv("DATABASE_URL", secret)
	t.Setenv("REDIS_URL", "")
	t.Setenv("RUSTFS_ENDPOINT", "rustfs.internal")
	h := newTestServer(t, nil)
	body := do(h, http.MethodGet, "/app", nil, nil).Body.String()
	if strings.Contains(body, "SuperSecret123") || strings.Contains(body, "rustfs.internal") {
		t.Fatalf("control panel leaked a value")
	}
	for _, want := range []string{"DATABASE_URL", "REDIS_URL", "RUSTFS_BUCKET", "state-linked", "state-partial", "state-notlinked"} {
		if !strings.Contains(body, want) {
			t.Errorf("panel missing %q", want)
		}
	}
}

func TestLoginLogoutWithoutSSO(t *testing.T) {
	h := newTestServer(t, nil)
	if rec := do(h, http.MethodGet, "/login", nil, nil); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/app" {
		t.Fatalf("login without SSO: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := do(h, http.MethodGet, "/logout", nil, nil); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/" {
		t.Fatalf("logout without SSO: %d", rec.Code)
	}
	if rec := do(h, http.MethodGet, "/app", nil, nil); rec.Code != http.StatusOK {
		t.Fatalf("/app should be open without SSO: %d", rec.Code)
	}
}

func TestSSOFlow(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/proj/web/token" || r.FormValue("code") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.FormValue("code") {
		case "good":
			_ = json.NewEncoder(w).Encode(map[string]string{"user_key": "idp:42", "name": "Baha", "email": "b@example.com"})
		case "nokey":
			_ = json.NewEncoder(w).Encode(map[string]string{"email": "b@example.com"})
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer proxy.Close()
	env := map[string]string{"VK_AUTH_URL": proxy.URL, "VK_AUTH_PATH": "/proj/web/", "SESSION_SECRET": "test-secret"}
	h := newTestServer(t, env)

	rec := do(h, http.MethodGet, "/login", nil, map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "demo.example"})
	loc := rec.Header().Get("Location")
	if !strings.HasPrefix(loc, proxy.URL+"/auth/proj/web/login?return_to=") || !strings.Contains(loc, url.QueryEscape("https://demo.example/app")) {
		t.Fatalf("login redirect: %q", loc)
	}

	for _, code := range []string{"bad", "nokey"} {
		if rec := do(h, http.MethodGet, "/app?code="+code, nil, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("code %s: %d", code, rec.Code)
		}
	}

	rec = do(h, http.MethodGet, "/app?code=good", nil, nil)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/app" {
		t.Fatalf("callback: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	var session *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			session = c
		}
	}
	if session == nil || !session.HttpOnly {
		t.Fatalf("session cookie missing")
	}

	rec = do(h, http.MethodGet, "/app", nil, map[string]string{"Cookie": session.Name + "=" + session.Value})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Baha") || !strings.Contains(rec.Body.String(), "/logout") {
		t.Fatalf("signed-in dashboard: %d", rec.Code)
	}

	tampered := session.Value[:len(session.Value)-2] + "xx"
	if rec := do(h, http.MethodGet, "/app", nil, map[string]string{"Cookie": session.Name + "=" + tampered}); rec.Code != http.StatusFound {
		t.Fatalf("tampered cookie must not be accepted: %d", rec.Code)
	}

	rec = do(h, http.MethodGet, "/logout", nil, nil)
	if !strings.HasPrefix(rec.Header().Get("Location"), proxy.URL+"/auth/proj/web/logout?return_to=") {
		t.Fatalf("logout redirect: %q", rec.Header().Get("Location"))
	}
}

func TestSessionExpiry(t *testing.T) {
	s := newSessionSigner("")
	expired := s.encode(sessionUser{UserKey: "k", Expires: time.Now().Add(-time.Minute).Unix()})
	if _, ok := s.decode(expired); ok {
		t.Fatalf("expired session accepted")
	}
	for _, bad := range []string{"", "nodot", "!!!.sig"} {
		if _, ok := s.decode(bad); ok {
			t.Fatalf("garbage session %q accepted", bad)
		}
	}
}

func TestRateLimiterWindow(t *testing.T) {
	now := time.Unix(0, 0)
	l := newRateLimiter(2, time.Minute)
	l.now = func() time.Time { return now }
	if !l.allow("a") || !l.allow("a") || l.allow("a") {
		t.Fatalf("limit of 2 not enforced")
	}
	if !l.allow("b") {
		t.Fatalf("keys must be independent")
	}
	now = now.Add(time.Minute)
	if !l.allow("a") {
		t.Fatalf("window should reset")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.1:1234"
	if clientIP(r) != "10.0.0.1" {
		t.Fatalf("remote addr: %q", clientIP(r))
	}
	r.Header.Set("X-Forwarded-For", "203.0.113.5, 10.0.0.1")
	if clientIP(r) != "203.0.113.5" {
		t.Fatalf("forwarded: %q", clientIP(r))
	}
	r.Header.Del("X-Forwarded-For")
	r.RemoteAddr = "weird"
	if clientIP(r) != "weird" {
		t.Fatalf("fallback: %q", clientIP(r))
	}
}
