package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// The AI chat calls the platform AI gateway, which speaks the OpenAI chat
// completions API. Without VK_LLM_API_KEY and VK_LLM_BASE_URL the page shows
// "AI not configured" and the API answers 503 — the app never crashes.

const (
	maxChatMessage = 2000 // characters per user message
	maxChatHistory = 6    // earlier turns sent along for context
	chatTimeout    = 30 * time.Second
)

const systemPrompt = "You are a helpful assistant on an unofficial student demo site for the " +
	"Computer Engineering department of Okan University (course CENG413: containers, " +
	"Kubernetes, CI/CD). You are not an official source: never invent official facts about " +
	"the university such as dates, fees, staff or admissions, and suggest the official website " +
	"for those. Answer briefly, in the language the user writes in (Turkish or English)."

type aiClient struct {
	cfg  AIConfig
	http *http.Client
}

func newAIClient(cfg AIConfig) *aiClient {
	return &aiClient{cfg: cfg, http: &http.Client{Timeout: chatTimeout}}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

var errAIUpstream = errors.New("ai gateway error")

func (c *aiClient) complete(ctx context.Context, model string, msgs []chatMessage) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model":                 model,
		"messages":              msgs,
		"max_completion_tokens": 500, // cost guardrail; the gateway also enforces the budget
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// 401: wrong key; 404: model not enabled; 429/400: budget or limits.
		return "", fmt.Errorf("%w: status %d", errAIUpstream, resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message chatMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("%w: empty answer", errAIUpstream)
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}

type chatPageView struct {
	Enabled bool
	Models  []string
	Model   string
}

func (s *server) handleChatPage(w http.ResponseWriter, r *http.Request) {
	models := s.cfg.AI.Models
	if len(models) == 0 {
		models = []string{s.cfg.AI.Model}
	}
	s.render(w, r, http.StatusOK, "chat", "chat", chatPageView{
		Enabled: s.cfg.AI.Enabled(), Models: models, Model: s.cfg.AI.Model,
	})
}

type chatRequest struct {
	Message string        `json:"message"`
	Model   string        `json:"model"`
	History []chatMessage `json:"history"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) handleChatAPI(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.AI.Enabled() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "AI not configured"})
		return
	}
	if !s.chatLimit.allow(clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many requests"})
		return
	}
	var in chatRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	in.Message = strings.TrimSpace(in.Message)
	if in.Message == "" || len([]rune(in.Message)) > maxChatMessage {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "message must be 1-2000 characters"})
		return
	}

	model := s.cfg.AI.Model
	if in.Model != "" && contains(s.cfg.AI.Models, in.Model) {
		model = in.Model
	}

	msgs := []chatMessage{{Role: "system", Content: systemPrompt}}
	history := in.History
	if len(history) > maxChatHistory {
		history = history[len(history)-maxChatHistory:]
	}
	for _, m := range history { // only plain user/assistant turns from the client
		if (m.Role == "user" || m.Role == "assistant") && m.Content != "" && len([]rune(m.Content)) <= maxChatMessage*2 {
			msgs = append(msgs, chatMessage{Role: m.Role, Content: m.Content})
		}
	}
	msgs = append(msgs, chatMessage{Role: "user", Content: in.Message})

	ctx, cancel := context.WithTimeout(r.Context(), chatTimeout)
	defer cancel()
	reply, err := s.ai.complete(ctx, model, msgs)
	if err != nil {
		log.Printf("ai: completion failed model=%s: %v", model, err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "AI request failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"model": model, "reply": reply})
}
