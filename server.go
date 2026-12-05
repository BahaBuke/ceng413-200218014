package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//go:embed web/templates/*.html
var templateFS embed.FS

//go:embed web/static
var staticFS embed.FS

// maxFormBytes caps POST bodies (chat JSON and the contact form).
const maxFormBytes = 16 << 10

type server struct {
	cfg       Config
	pages     map[string]*template.Template
	sessions  *sessionSigner
	ai        *aiClient
	mail      *mailClient
	chatLimit *rateLimiter
	mailLimit *rateLimiter
}

// pageData is what every template receives.
type pageData struct {
	Lang    string
	Path    string
	Active  string
	Title   string
	Auth    bool
	User    *sessionUser
	Content any
}

// newServer builds the HTTP handler. Health probes sit on the outer mux and
// are registered first, before any middleware or auth, so the platform can
// always reach them.
func newServer(cfg Config) (http.Handler, error) {
	s := &server{
		cfg:       cfg,
		sessions:  newSessionSigner(cfg.SessionSecret),
		ai:        newAIClient(cfg.AI),
		mail:      newMailClient(cfg.Mail),
		chatLimit: newRateLimiter(10, time.Minute),
		mailLimit: newRateLimiter(3, 10*time.Minute),
	}
	if err := s.loadTemplates(); err != nil {
		return nil, err
	}

	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", probe)
	root.HandleFunc("GET /readyz", probe)

	static, err := fs.Sub(staticFS, "web/static")
	if err != nil {
		return nil, err
	}
	app := http.NewServeMux()
	app.Handle("GET /static/", cacheStatic(http.StripPrefix("/static/", http.FileServerFS(static))))
	app.HandleFunc("GET /{$}", s.handleHome)
	app.HandleFunc("GET /chat", s.handleChatPage)
	app.HandleFunc("POST /chat", s.sameOrigin(s.handleChatAPI))
	app.HandleFunc("GET /mail", s.handleMailPage)
	app.HandleFunc("POST /mail", s.sameOrigin(s.handleMailSend))
	app.HandleFunc("GET /app", s.requireLogin("/app", s.handleApp))
	app.HandleFunc("GET /login", s.handleLogin)
	app.HandleFunc("GET /logout", s.handleLogout)
	app.HandleFunc("/", s.handleNotFound)

	root.Handle("/", securityHeaders(app))
	return root, nil
}

func probe(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte("ok"))
}

func (s *server) loadTemplates() error {
	funcs := template.FuncMap{
		"t": translate,
		"rowData": func(lang string, row componentRow) map[string]any {
			return map[string]any{"Lang": lang, "Row": row}
		},
	}
	s.pages = map[string]*template.Template{}
	for _, page := range []string{"home", "chat", "mail", "app", "notfound"} {
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS,
			"web/templates/layout.html", "web/templates/"+page+".html")
		if err != nil {
			return err
		}
		s.pages[page] = t
	}
	return nil
}

func (s *server) render(w http.ResponseWriter, r *http.Request, status int, page, active string, content any) {
	lang := pickLang(w, r)
	data := pageData{
		Lang:    lang,
		Path:    r.URL.Path,
		Active:  active,
		Auth:    s.cfg.Auth.Enabled(),
		Content: content,
	}
	if u, ok := s.sessions.read(r); ok {
		data.User = &u
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.pages[page].ExecuteTemplate(w, "layout.html", data); err != nil {
		log.Printf("render %s: %v", page, err)
	}
}

func (s *server) handleHome(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "home", "home", nil)
}

func (s *server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusNotFound, "notfound", "", nil)
}

// securityHeaders adds a strict Content-Security-Policy (no inline scripts or
// styles, nothing from other origins) and the usual hardening headers.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; "+
			"script-src 'self'; font-src 'self'; connect-src 'self'; form-action 'self'; "+
			"frame-ancestors 'none'; base-uri 'self'; object-src 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

func cacheStatic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		next.ServeHTTP(w, r)
	})
}

// sameOrigin rejects cross-site POSTs (a light CSRF guard for the public forms).
func (s *server) sameOrigin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			http.Error(w, "cross-site request rejected", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(u.Host, requestHost(r)) {
				http.Error(w, "cross-site request rejected", http.StatusForbidden)
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
		next(w, r)
	}
}

// requestHost is the host the browser used (the platform proxy forwards it).
func requestHost(r *http.Request) string {
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		return strings.TrimSpace(strings.Split(h, ",")[0])
	}
	return r.Host
}

func isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]), "https")
}

// clientIP is used only as a rate-limit key.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
