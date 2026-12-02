package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/closeloop/api/internal/application"
)

func TestIntegrations_PutListAndTicketPayload(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("indie")

	code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry", map[string]any{
		"config": map[string]any{"org": "acme", "project": "web"},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put sentry: %d %v", code, body)
	}

	code, body = h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/posthog", map[string]any{
		"config": map[string]any{"host": "https://us.posthog.com", "project_id": "42"},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put posthog: %d %v", code, body)
	}

	code, list := h.do(http.MethodGet, "/api/projects/"+seed.ProjectID+"/integrations", nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("list: %d %v", code, list)
	}
	items, _ := list["integrations"].([]any)
	if len(items) != 2 {
		t.Fatalf("want 2 integrations, got %v", list)
	}

	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type":    "bug",
		"message": "sentry link context",
		"context": map[string]any{
			"sentry_event_id":    "abc123",
			"posthog_session_id": "sess456",
		},
	})

	code, detail := h.do(http.MethodGet, "/api/tickets/"+ticketID, nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("ticket: %d %v", code, detail)
	}
	integ, _ := detail["integrations"].([]any)
	if len(integ) != 2 {
		t.Fatalf("ticket missing integrations: %v", detail["integrations"])
	}
}

func TestIntegrations_SentryTokenValidatedOnSave(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/0/organizations/acme/" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry", map[string]any{
		"config": map[string]any{
			"org":      "acme",
			"project":  "web",
			"token":    "good-token",
			"base_url": srv.URL,
		},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put sentry with token: %d %v", code, body)
	}

	code, body = h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry", map[string]any{
		"config": map[string]any{
			"org":      "acme",
			"project":  "web",
			"token":    "bad-token",
			"base_url": srv.URL,
		},
	}, h.authHeaders(seed.AccessToken))
	if code != 400 {
		t.Fatalf("want 400 for bad token, got %d %v", code, body)
	}
}

func TestIntegrations_SentryLinkOnlyWithoutToken(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry", map[string]any{
		"config": map[string]any{"org": "acme", "project": "web"},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put sentry link-only: %d %v", code, body)
	}
}

func TestIntegrations_SentryRedactedTokenRevalidatesOrgOrRegionChange(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/0/organizations/acme/" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.URL.Path == "/api/0/organizations/unknown/" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	save := func(cfg map[string]any) (int, map[string]any) {
		return h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry",
			map[string]any{"config": cfg}, h.authHeaders(seed.AccessToken))
	}

	code, body := save(map[string]any{
		"org": "acme", "project": "web", "token": "good-token", "base_url": srv.URL,
	})
	if code != 200 {
		t.Fatalf("initial save: %d %v", code, body)
	}

	code, body = save(map[string]any{
		"org": "acme", "project": "web", "token": application.RedactedToken, "base_url": srv.URL,
	})
	if code != 200 {
		t.Fatalf("redacted unchanged org: %d %v", code, body)
	}

	code, body = save(map[string]any{
		"org": "unknown", "project": "web", "token": application.RedactedToken, "base_url": srv.URL,
	})
	if code != 400 {
		t.Fatalf("redacted bad org want 400, got %d %v", code, body)
	}

	code, body = save(map[string]any{
		"org": "acme", "project": "web", "token": application.RedactedToken, "base_url": srv.URL,
	})
	if code != 200 {
		t.Fatalf("redacted good org again: %d %v", code, body)
	}
}

func TestIntegrations_SentryClearStoredTokenWhenOmitted(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/0/organizations/acme/" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	put := func(cfg map[string]any) (int, map[string]any) {
		return h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry",
			map[string]any{"config": cfg}, h.authHeaders(seed.AccessToken))
	}

	code, body := put(map[string]any{
		"org": "acme", "project": "web", "token": "good-token", "base_url": srv.URL,
	})
	if code != 200 {
		t.Fatalf("save with token: %d %v", code, body)
	}

	code, list := h.do(http.MethodGet, "/api/projects/"+seed.ProjectID+"/integrations", nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("list: %d %v", code, list)
	}
	for _, item := range list["integrations"].([]any) {
		m, _ := item.(map[string]any)
		if m["provider"] != "sentry" {
			continue
		}
		cfg, _ := m["config"].(map[string]any)
		if _, ok := cfg["token"]; !ok {
			t.Fatalf("expected redacted token in list response: %v", cfg)
		}
	}

	code, body = put(map[string]any{
		"org": "acme", "project": "web", "base_url": srv.URL,
	})
	if code != 200 {
		t.Fatalf("save without token field: %d %v", code, body)
	}

	raw, err := h.store.GetIntegrationConfig(context.Background(), seed.ProjectID, "sentry")
	if err != nil {
		t.Fatalf("get config: %v", err)
	}
	var stored map[string]any
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if tok, ok := stored["token"].(string); ok && strings.TrimSpace(tok) != "" {
		t.Fatalf("stored config should have no token, got %q", tok)
	}

	code, list = h.do(http.MethodGet, "/api/projects/"+seed.ProjectID+"/integrations", nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("list after clear: %d %v", code, list)
	}
	for _, item := range list["integrations"].([]any) {
		m, _ := item.(map[string]any)
		if m["provider"] != "sentry" {
			continue
		}
		cfg, _ := m["config"].(map[string]any)
		if _, ok := cfg["token"]; ok {
			t.Fatalf("GET list should be link-only without token key: %v", cfg)
		}
	}
}
