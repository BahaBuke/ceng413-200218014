package main

import (
	"encoding/json"
	"log"
	"strings"
)

// Config holds every setting the app reads. Values come only from the
// environment; secrets are kept in memory and never rendered or logged.
type Config struct {
	Port          string
	AI            AIConfig
	Mail          MailConfig
	Auth          AuthConfig
	SessionSecret string // optional; a random per-process key is used when empty
}

// AIConfig is the platform AI gateway (VK_LLM_*), OpenAI-compatible.
type AIConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Models  []string
}

// Enabled reports whether the AI gateway is configured.
func (c AIConfig) Enabled() bool { return c.APIKey != "" && c.BaseURL != "" }

// MailConfig is the platform mail gateway (VK_MAIL_*) plus the contact form
// recipient (CONTACT_TO), which the project owner sets on the service.
type MailConfig struct {
	APIURL    string
	Token     string
	User      string
	ContactTo string
}

// Enabled reports whether the mail gateway is configured.
func (c MailConfig) Enabled() bool { return c.APIURL != "" && c.Token != "" }

// Ready reports whether the contact form can actually send.
func (c MailConfig) Ready() bool { return c.Enabled() && c.ContactTo != "" }

// AuthConfig is the platform login proxy (VK_AUTH_*).
type AuthConfig struct {
	URL    string
	Path   string
	AppURL string
}

// Enabled reports whether SSO is configured. Without it the app runs open,
// so the first deploy works before any login is set up.
func (c AuthConfig) Enabled() bool { return c.URL != "" && c.Path != "" }

func loadConfig(getenv func(string) string) Config {
	get := func(k string) string { return strings.TrimSpace(getenv(k)) }

	cfg := Config{
		Port: get("PORT"),
		AI: AIConfig{
			APIKey:  get("VK_LLM_API_KEY"),
			BaseURL: strings.TrimRight(get("VK_LLM_BASE_URL"), "/"),
			Model:   get("VK_LLM_MODEL"),
		},
		Mail: MailConfig{
			APIURL:    get("VK_MAIL_API_URL"),
			Token:     get("VK_MAIL_TOKEN"),
			User:      get("VK_MAIL_USER"),
			ContactTo: get("CONTACT_TO"),
		},
		Auth: AuthConfig{
			URL:    strings.TrimRight(get("VK_AUTH_URL"), "/"),
			Path:   strings.Trim(get("VK_AUTH_PATH"), "/"),
			AppURL: strings.TrimRight(get("VK_APP_URL"), "/"),
		},
		SessionSecret: get("SESSION_SECRET"),
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	if raw := get("VK_AVAILABLE_LLM_MODELS"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &cfg.AI.Models); err != nil {
			log.Printf("ai: VK_AVAILABLE_LLM_MODELS is not a JSON array, ignoring")
			cfg.AI.Models = nil
		}
	}
	switch {
	case len(cfg.AI.Models) > 0 && !contains(cfg.AI.Models, cfg.AI.Model):
		cfg.AI.Model = cfg.AI.Models[0]
	case cfg.AI.Model == "":
		cfg.AI.Model = "gpt-4o-mini"
	}
	return cfg
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
