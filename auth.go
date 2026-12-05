package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Sign-in goes through the VibeHub login proxy only when VK_AUTH_URL and
// VK_AUTH_PATH are set. The app never runs OAuth itself: it sends the browser
// to the proxy, exchanges the one-time ?code= for the user's identity and keeps
// its own signed session cookie. Without those variables there is no login and
// /app is open, so the first deploy works.

const (
	sessionCookie = "okan_session"
	sessionTTL    = 8 * time.Hour
)

var outboundHTTP = &http.Client{Timeout: 10 * time.Second}

type sessionUser struct {
	UserKey string `json:"k"`
	Name    string `json:"n"`
	Expires int64  `json:"e"`
}

// sessionSigner signs the session cookie with HMAC-SHA256 so it cannot be
// forged. The session lives entirely in the cookie, so the app stays stateless.
type sessionSigner struct{ key []byte }

func newSessionSigner(secret string) *sessionSigner {
	if secret != "" {
		return &sessionSigner{key: []byte(secret)}
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err) // crypto/rand failing means the platform is broken
	}
	return &sessionSigner{key: key}
}

func (s *sessionSigner) sign(payload string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (s *sessionSigner) encode(u sessionUser) string {
	raw, _ := json.Marshal(u)
	payload := base64.RawURLEncoding.EncodeToString(raw)
	return payload + "." + s.sign(payload)
}

func (s *sessionSigner) decode(v string) (sessionUser, bool) {
	payload, sig, ok := strings.Cut(v, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(s.sign(payload))) {
		return sessionUser{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return sessionUser{}, false
	}
	var u sessionUser
	if json.Unmarshal(raw, &u) != nil || u.UserKey == "" || time.Now().Unix() > u.Expires {
		return sessionUser{}, false
	}
	return u, true
}

func (s *sessionSigner) read(r *http.Request) (sessionUser, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return sessionUser{}, false
	}
	return s.decode(c.Value)
}

// Session cookies are always Secure (the site runs behind HTTPS; browsers
// also accept Secure cookies on http://localhost), HttpOnly and SameSite=Lax.
func (s *sessionSigner) write(w http.ResponseWriter, u sessionUser) {
	u.Expires = time.Now().Add(sessionTTL).Unix()
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: s.encode(u), Path: "/",
		MaxAge: int(sessionTTL.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

func clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

// appURL is the public base URL used for return_to. VK_APP_URL wins; otherwise
// it is rebuilt from the request (scheme and host forwarded by the platform).
func (s *server) appURL(r *http.Request) string {
	if s.cfg.Auth.AppURL != "" {
		return s.cfg.Auth.AppURL
	}
	scheme := "http"
	if isHTTPS(r) {
		scheme = "https"
	}
	return scheme + "://" + requestHost(r)
}

func (s *server) loginURL(r *http.Request, path string) string {
	return fmt.Sprintf("%s/auth/%s/login?return_to=%s",
		s.cfg.Auth.URL, s.cfg.Auth.Path, url.QueryEscape(s.appURL(r)+path))
}

// requireLogin protects the page at path when SSO is configured. It also
// finishes the login: the proxy sends the browser back with ?code=, which is
// exchanged server-to-server for the user's identity. path is a fixed route
// from server.go, never taken from the request (no open redirect).
func (s *server) requireLogin(path string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.cfg.Auth.Enabled() {
			next(w, r)
			return
		}
		if code := r.URL.Query().Get("code"); code != "" {
			u, err := s.exchangeCode(r.Context(), code)
			if err != nil {
				log.Printf("sso: code exchange failed: %v", err)
				http.Error(w, "login failed", http.StatusUnauthorized)
				return
			}
			s.sessions.write(w, u)
			http.Redirect(w, r, path, http.StatusFound) // drop ?code=
			return
		}
		if _, ok := s.sessions.read(r); !ok {
			http.Redirect(w, r, s.loginURL(r, path), http.StatusFound)
			return
		}
		next(w, r)
	}
}

func (s *server) exchangeCode(ctx context.Context, code string) (sessionUser, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	endpoint := fmt.Sprintf("%s/auth/%s/token", s.cfg.Auth.URL, s.cfg.Auth.Path)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint,
		strings.NewReader(url.Values{"code": {code}}.Encode()))
	if err != nil {
		return sessionUser{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := outboundHTTP.Do(req)
	if err != nil {
		return sessionUser{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return sessionUser{}, fmt.Errorf("token endpoint status %d", resp.StatusCode)
	}
	var body struct {
		UserKey string `json:"user_key"`
		Name    string `json:"name"`
		Email   string `json:"email"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil {
		return sessionUser{}, err
	}
	if body.UserKey == "" { // key users on user_key only, never on email
		return sessionUser{}, errors.New("token response without user_key")
	}
	name := body.Name
	if name == "" {
		name = body.Email
	}
	return sessionUser{UserKey: body.UserKey, Name: name}, nil
}

func (s *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.Auth.Enabled() {
		http.Redirect(w, r, "/app", http.StatusFound)
		return
	}
	http.Redirect(w, r, s.loginURL(r, "/app"), http.StatusFound)
}

func (s *server) handleLogout(w http.ResponseWriter, r *http.Request) {
	clearSession(w)
	if !s.cfg.Auth.Enabled() {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("%s/auth/%s/logout?return_to=%s",
		s.cfg.Auth.URL, s.cfg.Auth.Path, url.QueryEscape(s.appURL(r)+"/")), http.StatusFound)
}
