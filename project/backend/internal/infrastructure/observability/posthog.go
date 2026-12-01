package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Analytics sends server-side product events. A nil *PostHog is valid and does nothing.
type Analytics interface {
	Capture(distinctID, event string, props map[string]any)
}

// PostHog is a tiny fire-and-forget client for PostHog's capture endpoint.
type PostHog struct {
	key    string
	host   string
	client *http.Client
}

// NewPostHog returns nil when key is empty (analytics off).
func NewPostHog(key, host string) *PostHog {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil
	}
	host = strings.TrimRight(strings.TrimSpace(host), "/")
	if host == "" {
		host = "https://us.i.posthog.com"
	}
	return &PostHog{key: key, host: host, client: &http.Client{Timeout: 5 * time.Second}}
}

// Capture sends one event in the background. Callers pass ids and plan names only, never emails.
func (p *PostHog) Capture(distinctID, event string, props map[string]any) {
	if p == nil || distinctID == "" || event == "" {
		return
	}
	payload := map[string]any{
		"api_key":     p.key,
		"event":       event,
		"distinct_id": distinctID,
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
		"properties":  withSource(props),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	go p.send(body, event)
}

func withSource(props map[string]any) map[string]any {
	out := map[string]any{"source": "api", "$lib": "saidloop-api"}
	for k, v := range props {
		out[k] = v
	}
	return out
}

func (p *PostHog) send(body []byte, event string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.host+"/i/v0/e/", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := p.client.Do(req)
	if err != nil {
		slog.Warn("posthog capture failed", "event", event, "err", err)
		return
	}
	_ = res.Body.Close()
	if res.StatusCode >= 300 {
		slog.Warn("posthog capture rejected", "event", event, "status", res.StatusCode)
	}
}
