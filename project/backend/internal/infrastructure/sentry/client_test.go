package sentry

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := New(Config{BaseURL: srv.URL, Token: "test-token"})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	return c
}

func TestValidateBaseURL(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"", defaultBaseURL, true},
		{"https://de.sentry.io", "https://de.sentry.io", true},
		{"https://sentry.example.com/", "https://sentry.example.com", true},
		{"http://evil", "", false},
		{"ftp://sentry.io", "", false},
	}
	for _, tc := range cases {
		got, err := ValidateBaseURL(tc.in)
		if tc.ok && err != nil {
			t.Fatalf("ValidateBaseURL(%q): %v", tc.in, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("ValidateBaseURL(%q) expected error", tc.in)
		}
		if tc.ok && got != tc.want {
			t.Fatalf("ValidateBaseURL(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

func TestValidateOrg(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/0/organizations/acme/" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"slug":"acme"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	if err := c.ValidateOrg(context.Background(), "acme"); err != nil {
		t.Fatalf("validate org: %v", err)
	}

	c401 := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	if err := c401.ValidateOrg(context.Background(), "acme"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("want unauthorized, got %v", err)
	}
}

func TestResolveEventID(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/0/organizations/acme/eventids/evt-1/" {
			_ = json.NewEncoder(w).Encode(map[string]string{
				"projectSlug": "web",
				"groupId":     "12345",
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	res, err := c.ResolveEventID(context.Background(), "acme", "evt-1")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if res.ProjectSlug != "web" || res.GroupID != "12345" {
		t.Fatalf("got %+v", res)
	}

	c404 := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	_, err = c404.ResolveEventID(context.Background(), "acme", "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestGetIssue(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/issues/42/") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "42", "shortId": "WEB-1", "title": "Boom", "culprit": "app.js",
			"level": "error", "count": "3", "userCount": 2,
			"firstSeen": "2026-01-01T00:00:00Z", "lastSeen": "2026-01-02T00:00:00Z",
			"firstRelease": map[string]string{"version": "1.0.0"},
			"permalink":    "https://sentry.io/issues/42/",
		})
	})
	issue, err := c.GetIssue(context.Background(), "acme", "42")
	if err != nil {
		t.Fatalf("get issue: %v", err)
	}
	if issue.ShortID != "WEB-1" || issue.Title != "Boom" || issue.FirstRelease.Version != "1.0.0" {
		t.Fatalf("got %+v", issue)
	}
}

func TestGetLatestEvent_filtersFramesAndBreadcrumbs(t *testing.T) {
	eventJSON := map[string]any{
		"entries": []map[string]any{
			{
				"type": "exception",
				"data": map[string]any{
					"values": []map[string]any{
						{
							"stacktrace": map[string]any{
								"frames": []map[string]any{
									{"filename": "lib.js", "function": "run", "lineno": 1, "inApp": false, "vars": map[string]string{"secret": "x"}},
									{"filename": "app.tsx", "function": "render", "lineno": 41, "contextLine": "  return null", "inApp": true, "vars": map[string]string{"email": "a@b.co"}},
								},
							},
						},
					},
				},
			},
			{
				"type": "breadcrumbs",
				"data": map[string]any{
					"values": []map[string]any{
						{"category": "navigation", "message": "/a", "level": "info", "timestamp": "2026-01-01T00:00:00Z", "data": map[string]string{"url": "secret"}},
						{"category": "ui", "message": "click", "level": "info", "timestamp": "2026-01-01T00:00:01Z"},
						{"category": "ui", "message": "click2", "level": "info", "timestamp": "2026-01-01T00:00:02Z"},
						{"category": "ui", "message": "click3", "level": "info", "timestamp": "2026-01-01T00:00:03Z"},
						{"category": "ui", "message": "click4", "level": "info", "timestamp": "2026-01-01T00:00:04Z"},
						{"category": "ui", "message": "click5", "level": "info", "timestamp": "2026-01-01T00:00:05Z"},
						{"category": "ui", "message": "click6", "level": "info", "timestamp": "2026-01-01T00:00:06Z"},
						{"category": "ui", "message": "click7", "level": "info", "timestamp": "2026-01-01T00:00:07Z"},
						{"category": "ui", "message": "click8", "level": "info", "timestamp": "2026-01-01T00:00:08Z"},
						{"category": "ui", "message": "click9", "level": "info", "timestamp": "2026-01-01T00:00:09Z"},
						{"category": "ui", "message": "click10", "level": "info", "timestamp": "2026-01-01T00:00:10Z"},
						{"category": "ui", "message": "click11", "level": "info", "timestamp": "2026-01-01T00:00:11Z"},
					},
				},
			},
			{
				"type": "request",
				"data": map[string]any{"body": `{"password":"secret"}`},
			},
		},
		"user": map[string]string{"id": "u1", "email": "leak@example.com", "ip_address": "1.2.3.4"},
	}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/events/latest/") {
			_ = json.NewEncoder(w).Encode(eventJSON)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	ev, err := c.GetLatestEvent(context.Background(), "acme", "42")
	if err != nil {
		t.Fatalf("latest event: %v", err)
	}
	if len(ev.Frames) != 1 {
		t.Fatalf("want 1 in-app frame, got %d", len(ev.Frames))
	}
	if ev.Frames[0].Filename != "app.tsx" || ev.Frames[0].LineNo != 41 {
		t.Fatalf("frame %+v", ev.Frames[0])
	}
	if len(ev.Breadcrumbs) != 10 {
		t.Fatalf("want 10 breadcrumbs, got %d", len(ev.Breadcrumbs))
	}
	if ev.Breadcrumbs[0].Message != "click2" {
		t.Fatalf("want last 10 crumbs, oldest click2 got %q", ev.Breadcrumbs[0].Message)
	}
	raw, _ := json.Marshal(ev)
	s := string(raw)
	if strings.Contains(s, "vars") || strings.Contains(s, "password") || strings.Contains(s, "leak@") {
		t.Fatalf("response leaked sensitive fields: %s", s)
	}
}

func TestGetEvent(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/0/projects/acme/web/events/evt-9/" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"entries": []map[string]any{
					{
						"type": "stacktrace",
						"data": map[string]any{
							"frames": []map[string]any{
								{"filename": "main.go", "function": "Handler", "lineno": 10, "inApp": true},
							},
						},
					},
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	ev, err := c.GetEvent(context.Background(), "acme", "web", "evt-9")
	if err != nil {
		t.Fatalf("get event: %v", err)
	}
	if ev.ProjectSlug != "web" || len(ev.Frames) != 1 {
		t.Fatalf("got %+v", ev)
	}
}

func TestSearchIssuesByUser(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("query") != `user.id:"user-42"` {
			t.Fatalf("query=%s", q.Get("query"))
		}
		if q.Get("limit") != "3" || q.Get("project") != "web" {
			t.Fatalf("params project=%s limit=%s", q.Get("project"), q.Get("limit"))
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": "3", "shortId": "WEB-3", "title": "C", "lastSeen": "2026-01-03T00:00:00Z"},
			{"id": "2", "shortId": "WEB-2", "title": "B", "lastSeen": "2026-01-02T00:00:00Z"},
			{"id": "1", "shortId": "WEB-1", "title": "A", "lastSeen": "2026-01-01T00:00:00Z"},
			{"id": "0", "shortId": "WEB-0", "title": "overflow", "lastSeen": "2025-12-31T00:00:00Z"},
		})
	})
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	list, err := c.SearchIssuesByUser(context.Background(), "acme", "web", "user-42", start, end)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("want 3 issues, got %d", len(list))
	}
}

func TestSearchIssuesByUser_omitsProjectWhenEmpty(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("project") != "" {
			t.Fatalf("project param should be omitted, got %q", q.Get("project"))
		}
		if q.Get("query") != `user.id:"user-42"` {
			t.Fatalf("query=%s", q.Get("query"))
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"id": "1", "shortId": "WEB-1", "title": "A", "lastSeen": "2026-01-01T00:00:00Z"},
		})
	})
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	list, err := c.SearchIssuesByUser(context.Background(), "acme", "", "user-42", start, end)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("want 1 issue, got %d", len(list))
	}
}

func TestRateLimit429(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	err := c.ValidateOrg(context.Background(), "acme")
	var rl *RateLimitedError
	if !errors.As(err, &rl) {
		t.Fatalf("want RateLimitedError, got %v", err)
	}
	if rl.RetryAfter != 30*time.Second {
		t.Fatalf("retry after %s", rl.RetryAfter)
	}
}
