package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

// The contact form sends through the platform mail gateway (VK_MAIL_API_URL +
// VK_MAIL_TOKEN). The recipient comes from CONTACT_TO, which the project owner
// sets on the service. When either is missing the form is shown as disabled.

type mailClient struct {
	cfg  MailConfig
	http *http.Client
}

func newMailClient(cfg MailConfig) *mailClient {
	return &mailClient{cfg: cfg, http: &http.Client{Timeout: 10 * time.Second}}
}

// send uses the gateway's documented fields only (to, subject, text); the
// visitor's address goes into the text so the owner can reply by hand.
func (m *mailClient) send(ctx context.Context, subject, text string) error {
	payload := map[string]any{"to": []string{m.cfg.ContactTo}, "subject": subject, "text": text}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.cfg.APIURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := m.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("mail gateway status %d", resp.StatusCode)
	}
	return nil
}

type mailPageView struct {
	Enabled bool
	Ready   bool
	Status  string // "", "sent", "invalid", "failed", "ratelimit"
	Name    string
	Email   string
	Message string
}

func (s *server) handleMailPage(w http.ResponseWriter, r *http.Request) {
	status := ""
	if r.URL.Query().Get("sent") == "1" {
		status = "sent"
	}
	s.render(w, r, http.StatusOK, "mail", "mail", mailPageView{
		Enabled: s.cfg.Mail.Enabled(), Ready: s.cfg.Mail.Ready(), Status: status,
	})
}

func validContact(name, email, message string) bool {
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return false
	}
	if n := utf8.RuneCountInString(message); n < 10 || n > 4000 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email && len(email) <= 254
}

func (s *server) handleMailSend(w http.ResponseWriter, r *http.Request) {
	view := mailPageView{Enabled: s.cfg.Mail.Enabled(), Ready: s.cfg.Mail.Ready()}
	if !view.Ready {
		s.render(w, r, http.StatusServiceUnavailable, "mail", "mail", view)
		return
	}
	if err := r.ParseForm(); err != nil {
		view.Status = "invalid"
		s.render(w, r, http.StatusBadRequest, "mail", "mail", view)
		return
	}
	// Honeypot: real visitors never see or fill the "website" field.
	if r.PostForm.Get("website") != "" {
		http.Redirect(w, r, "/mail?sent=1", http.StatusSeeOther)
		return
	}
	view.Name = strings.TrimSpace(r.PostForm.Get("name"))
	view.Email = strings.TrimSpace(r.PostForm.Get("email"))
	view.Message = strings.TrimSpace(r.PostForm.Get("message"))
	if !validContact(view.Name, view.Email, view.Message) {
		view.Status = "invalid"
		s.render(w, r, http.StatusBadRequest, "mail", "mail", view)
		return
	}
	if !s.mailLimit.allow(clientIP(r)) {
		view.Status = "ratelimit"
		s.render(w, r, http.StatusTooManyRequests, "mail", "mail", view)
		return
	}

	subject := "[Okan CENG demo] İletişim formu / Contact form: " + view.Name
	text := fmt.Sprintf("Name: %s\nEmail: %s\n\n%s\n\n-- \nSent from the unofficial CENG413 student demo.\n",
		view.Name, view.Email, view.Message)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := s.mail.send(ctx, subject, text); err != nil {
		log.Printf("mail: send failed: %v", err)
		view.Status = "failed"
		s.render(w, r, http.StatusBadGateway, "mail", "mail", view)
		return
	}
	log.Printf("mail: contact form sent")
	http.Redirect(w, r, "/mail?sent=1", http.StatusSeeOther) // post/redirect/get
}
