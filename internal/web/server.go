package web

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"traceboard/internal/store"
	"traceboard/internal/trace"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

const maxBody = 64 << 10

type Options struct {
	DemoMode bool
}

type Server struct {
	store store.Store
	opts  Options
	pages map[string]*template.Template
}

func New(s store.Store, opts Options) (http.Handler, error) {
	srv := &Server{store: s, opts: opts}
	if err := srv.loadTemplates(); err != nil {
		return nil, err
	}
	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}

	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { plain(w, http.StatusOK, "ok") })
	root.HandleFunc("GET /readyz", srv.ready)

	app := http.NewServeMux()
	app.Handle("GET /static/", cacheFor(time.Hour, http.StripPrefix("/static/", http.FileServerFS(static))))
	srv.routes(app)
	root.Handle("/", securityHeaders(app))
	return root, nil
}

func (s *Server) routes(m *http.ServeMux) {
	m.HandleFunc("GET /{$}", s.listProjects)
	m.HandleFunc("POST /projects", s.createProject)
	m.HandleFunc("GET /projects/{id}", s.showProject)
	m.HandleFunc("POST /projects/{id}", s.updateProject)
	m.HandleFunc("POST /projects/{id}/archive", s.archiveProject(true))
	m.HandleFunc("POST /projects/{id}/unarchive", s.archiveProject(false))
	m.HandleFunc("POST /projects/{id}/epics", s.createEpic)
	m.HandleFunc("GET /epics/{id}", s.showEpic)
	m.HandleFunc("POST /epics/{id}", s.updateEpic)

	m.HandleFunc("GET /projects/{id}/requirements", s.listRequirements)
	m.HandleFunc("POST /projects/{id}/requirements", s.createRequirement)
	m.HandleFunc("GET /requirements/{id}", s.showRequirement)
	m.HandleFunc("POST /requirements/{id}", s.updateRequirement)
	m.HandleFunc("POST /requirements/{id}/sprint", s.setRequirementSprint)

	m.HandleFunc("GET /projects/{id}/tests", s.listTests)
	m.HandleFunc("POST /projects/{id}/tests", s.createTest)
	m.HandleFunc("GET /tests/{id}", s.showTest)
	m.HandleFunc("POST /tests/{id}", s.updateTest)
	m.HandleFunc("POST /tests/{id}/links", s.setTestLinks)
	m.HandleFunc("POST /tests/{id}/copy", s.copyTest)
	m.HandleFunc("POST /tests/{id}/steps", s.addStep)
	m.HandleFunc("POST /steps/{id}", s.updateStep)
	m.HandleFunc("POST /steps/{id}/delete", s.deleteStep)
	m.HandleFunc("POST /steps/{id}/move", s.moveStep)
	m.HandleFunc("POST /tests/{id}/runs", s.startRun)
	m.HandleFunc("GET /runs/{id}", s.showRun)
	m.HandleFunc("POST /runs/{id}/steps/{pos}", s.setStepResult)

	m.HandleFunc("GET /projects/{id}/sprints", s.listSprints)
	m.HandleFunc("POST /projects/{id}/sprints", s.createSprint)
	m.HandleFunc("GET /sprints/{id}", s.showSprint)
	m.HandleFunc("POST /sprints/{id}", s.updateSprint)
	m.HandleFunc("POST /sprints/{id}/state", s.setSprintState)
	m.HandleFunc("POST /sprints/{id}/requirements", s.addToSprint)
	m.HandleFunc("POST /sprints/{id}/requirements/{rid}/remove", s.removeFromSprint)

	m.HandleFunc("GET /projects/{id}/history", s.showHistory)
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		s.fail(w, r, http.StatusNotFound, "Page not found.")
	})
}

const readyTimeout = 800 * time.Millisecond

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		log.Printf("readyz: database not reachable: %v", err)
		plain(w, http.StatusServiceUnavailable, "database not reachable")
		return
	}
	plain(w, http.StatusOK, "ok")
}

func plain(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; "+
			"font-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'self'; object-src 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if r.Method == http.MethodPost {
			if !sameOrigin(r) {
				http.Error(w, "cross-site request rejected", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		}
		next.ServeHTTP(w, r)
	})
}

func sameOrigin(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		host := r.Host
		if fwd := r.Header.Get("X-Forwarded-Host"); fwd != "" {
			host = strings.TrimSpace(strings.Split(fwd, ",")[0])
		}
		return err == nil && strings.EqualFold(u.Host, host)
	}
	return true
}

func cacheFor(d time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", int(d.Seconds())))
		next.ServeHTTP(w, r)
	})
}

func pathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return id, err == nil && id > 0
}

func formID(r *http.Request, name string) int64 {
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue(name)), 10, 64)
	if err != nil || id < 0 {
		return 0
	}
	return id
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, status int, msg string) {
	s.render(w, r, status, "error", page{Title: http.StatusText(status), Data: msg})
}

func (s *Server) failErr(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, trace.ErrNotFound):
		s.fail(w, r, http.StatusNotFound, "That item does not exist.")
	case errors.Is(err, trace.ErrInvalid), errors.Is(err, errInput):
		s.fail(w, r, http.StatusBadRequest, "The request was not valid: "+strings.TrimPrefix(err.Error(), errInput.Error()+": "))
	case errors.Is(err, errReadOnly):
		s.fail(w, r, http.StatusConflict, err.Error())
	default:
		log.Printf("request failed: %v", err)
		s.fail(w, r, http.StatusInternalServerError, "Something went wrong. Please try again.")
	}
}

var (
	errInput    = errors.New("invalid input")
	errReadOnly = errors.New("this project is archived and read-only; unarchive it to make changes")
	errClosed   = fmt.Errorf("%w: the sprint is closed", errInput)
)

func inputError(msg string) error { return fmt.Errorf("%w: %s", errInput, msg) }

func required(r *http.Request, name, label string, max int) (string, error) {
	v := trace.Clean(r.FormValue(name), max)
	if v == "" {
		return "", inputError(label + " is required")
	}
	return v, nil
}

func optional(r *http.Request, name string, max int) string {
	return trace.Clean(r.FormValue(name), max)
}

func redirect(w http.ResponseWriter, r *http.Request, format string, args ...any) {
	http.Redirect(w, r, fmt.Sprintf(format, args...), http.StatusSeeOther)
}

func (s *Server) writableProject(ctx context.Context, id int64) (trace.Project, error) {
	p, err := s.store.GetProject(ctx, id)
	if err != nil {
		return p, err
	}
	if p.Archived {
		return p, errReadOnly
	}
	return p, nil
}
