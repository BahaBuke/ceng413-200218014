package web

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"traceboard/internal/trace"
)

type page struct {
	Title    string
	Project  *trace.Project
	Tab      string
	DemoMode bool
	Data     any
}

var pageNames = []string{
	"error", "projects", "project", "epic", "requirements", "requirement",
	"tests", "test", "run", "sprints", "sprint", "history",
}

func (s *Server) loadTemplates() error {
	funcs := template.FuncMap{
		"reqCode":    func(id int64) string { return fmt.Sprintf("REQ-%d", id) },
		"testCode":   func(id int64) string { return fmt.Sprintf("TC-%d", id) },
		"date":       formatDate,
		"dateInput":  func(t time.Time) string { return dateOr(t, "2006-01-02", "") },
		"when":       func(t time.Time) string { return t.Local().Format("2 Jan 2006 15:04") },
		"priorities": func() []trace.Priority { return trace.Priorities },
		"reqStatuses": func() []trace.RequirementStatus {
			return trace.RequirementStatuses
		},
		"runStatus": trace.RunStatus,
		"add":       func(a, b int) int { return a + b },
		"sub":       func(a, b int) int { return a - b },
		"lines":     func(s string) []string { return strings.Split(strings.TrimSpace(s), "\n") },
		"plural": func(n int, one, many string) string {
			if n == 1 {
				return fmt.Sprintf("%d %s", n, one)
			}
			return fmt.Sprintf("%d %s", n, many)
		},
		"evidenceURL": func(s string) bool {
			return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
		},
	}
	s.pages = map[string]*template.Template{}
	for _, name := range pageNames {
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS,
			"templates/layout.html", "templates/partials.html", "templates/"+name+".html")
		if err != nil {
			return fmt.Errorf("template %s: %w", name, err)
		}
		s.pages[name] = t
	}
	return nil
}

func formatDate(t time.Time) string { return dateOr(t, "2 Jan 2006", "–") }

func dateOr(t time.Time, layout, empty string) string {
	if t.IsZero() {
		return empty
	}
	return t.Format(layout)
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, name string, p page) {
	p.DemoMode = s.opts.DemoMode
	var buf bytes.Buffer
	if err := s.pages[name].ExecuteTemplate(&buf, "layout.html", p); err != nil {
		log.Printf("render %s: %v", name, err)
		plain(w, http.StatusInternalServerError, "template error")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}
