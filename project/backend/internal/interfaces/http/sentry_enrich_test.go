package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/closeloop/api/internal/application"
)

func saveSentryWithToken(t *testing.T, h *reportHarness, seed seededProject, baseURL, token string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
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
	url := baseURL
	if url == "" {
		url = srv.URL
	}
	code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry", map[string]any{
		"config": map[string]any{
			"org": "acme", "project": "web", "token": token, "base_url": url,
		},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put sentry: %d %v", code, body)
	}
}

func countJobsKind(h *reportHarness, kind string) int {
	var n int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE kind=$1`, kind).Scan(&n); err != nil {
		h.t.Fatalf("count jobs: %v", err)
	}
	return n
}

func processSentryJobs(h *reportHarness) {
	h.t.Helper()
	_, err := application.ProcessJobsOnce(context.Background(), h.store, application.WorkerDeps{
		Mail:   h.mailer,
		WebURL: h.server.Cfg.WebURL,
	}, 20)
	if err != nil {
		h.t.Fatalf("process jobs: %v", err)
	}
}

func issueJSON(id, short string) map[string]any {
	return map[string]any{
		"id": id, "shortId": short, "title": "Boom " + id, "culprit": "app.tsx",
		"level": "error", "count": "10", "userCount": 3,
		"firstSeen": "2026-01-01T00:00:00Z", "lastSeen": "2026-01-02T00:00:00Z",
		"firstRelease": map[string]string{"version": "web@1.0.0"},
		"permalink":    "https://sentry.io/issues/" + id + "/",
	}
}

var filteredEventJSON = map[string]any{
	"entries": []map[string]any{
		{
			"type": "exception",
			"data": map[string]any{
				"values": []map[string]any{
					{
						"stacktrace": map[string]any{
							"frames": []map[string]any{
								{"filename": "lib.js", "function": "run", "lineno": 1, "inApp": false, "vars": map[string]string{"secret": "x"}},
								{"filename": "app.tsx", "function": "render", "lineno": 41, "contextLine": "return null", "inApp": true, "vars": map[string]string{"email": "a@b.co"}},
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
					{"category": "navigation", "message": "/cart", "level": "info", "timestamp": "2026-01-01T00:00:00Z", "data": map[string]string{"url": "secret"}},
				},
			},
		},
	},
}

func TestR_SENTRY_01_MatchA_eventID(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/0/organizations/acme/":
			w.WriteHeader(http.StatusOK)
		case "/api/0/organizations/acme/eventids/evt-match-a/":
			_ = json.NewEncoder(w).Encode(map[string]string{"projectSlug": "web", "groupId": "9001"})
		case "/api/0/organizations/acme/issues/9001/":
			_ = json.NewEncoder(w).Encode(issueJSON("9001", "WEB-9001"))
		case "/api/0/projects/acme/web/events/evt-match-a/":
			_ = json.NewEncoder(w).Encode(filteredEventJSON)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	saveSentryWithToken(t, h, seed, srv.URL, "tok-match-a")

	ticketID, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "sentry event id", "platform": "web",
		"context": map[string]any{"sentry_event_id": "evt-match-a"},
	})
	if countJobsKind(h, "sentry_enrich") != 1 {
		t.Fatalf("expected sentry_enrich job")
	}

	processSentryJobs(h)

	links, err := h.store.ListTicketSentryLinks(context.Background(), ticketID)
	if err != nil {
		t.Fatalf("list links: %v", err)
	}
	if len(links) != 1 {
		t.Fatalf("want 1 link, got %d", len(links))
	}
	if links[0].MatchMethod != "event_id" || links[0].SentryIssueID != "9001" {
		t.Fatalf("unexpected link: %+v", links[0])
	}
	if links[0].ReportID == nil || *links[0].ReportID != reportID {
		t.Fatalf("report_id: %+v", links[0].ReportID)
	}
	frames := string(links[0].Frames)
	if !strings.Contains(frames, "app.tsx") || strings.Contains(frames, "vars") || strings.Contains(frames, "secret") {
		t.Fatalf("frames privacy: %s", frames)
	}
	crumbs := string(links[0].Breadcrumbs)
	if !strings.Contains(crumbs, "navigation") || strings.Contains(crumbs, "secret") {
		t.Fatalf("breadcrumbs privacy: %s", crumbs)
	}
}

func TestR_SENTRY_02b_MatchB_noProjectSlug(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/issues/") && strings.HasSuffix(r.URL.Path, "/events/latest/"):
			_ = json.NewEncoder(w).Encode(filteredEventJSON)
		case strings.Contains(r.URL.Path, "/issues/") && r.URL.RawQuery == "":
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/0/organizations/acme/issues/"), "/")
			_ = json.NewEncoder(w).Encode(issueJSON(id, "WEB-"+id))
		case r.URL.Path == "/api/0/organizations/acme/issues/":
			if r.URL.Query().Get("project") != "" {
				t.Fatalf("project filter should be omitted when integration has no project slug")
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"id": "801", "shortId": "WEB-801", "title": "org wide", "culprit": "a", "lastSeen": time.Now().UTC().Format(time.RFC3339)},
			})
		case r.URL.Path == "/api/0/organizations/acme/":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry", map[string]any{
		"config": map[string]any{
			"org": "acme", "token": "tok-no-proj", "base_url": srv.URL,
		},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put sentry: %d %v", code, body)
	}

	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "user match org wide", "platform": "web", "user_id": "user-42",
	})

	processSentryJobs(h)

	links, err := h.store.ListTicketSentryLinks(context.Background(), ticketID)
	if err != nil {
		t.Fatalf("list links: %v", err)
	}
	if len(links) != 1 {
		t.Fatalf("want 1 link, got %d", len(links))
	}
	if links[0].MatchMethod != "user_time" || links[0].SentryIssueID != "801" {
		t.Fatalf("unexpected link: %+v", links[0])
	}
}

func TestR_SENTRY_02_MatchB_userTime_maxThree(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/issues/") && strings.HasSuffix(r.URL.Path, "/events/latest/"):
			_ = json.NewEncoder(w).Encode(filteredEventJSON)
		case strings.Contains(r.URL.Path, "/issues/") && r.URL.RawQuery == "":
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/0/organizations/acme/issues/"), "/")
			_ = json.NewEncoder(w).Encode(issueJSON(id, "WEB-"+id))
		case r.URL.Path == "/api/0/organizations/acme/issues/":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"id": "701", "shortId": "WEB-701", "title": "one", "culprit": "a", "lastSeen": time.Now().UTC().Format(time.RFC3339)},
				{"id": "702", "shortId": "WEB-702", "title": "two", "culprit": "b", "lastSeen": time.Now().UTC().Format(time.RFC3339)},
				{"id": "703", "shortId": "WEB-703", "title": "three", "culprit": "c", "lastSeen": time.Now().UTC().Format(time.RFC3339)},
				{"id": "704", "shortId": "WEB-704", "title": "four", "culprit": "d", "lastSeen": time.Now().UTC().Format(time.RFC3339)},
			})
		case r.URL.Path == "/api/0/organizations/acme/":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	saveSentryWithToken(t, h, seed, srv.URL, "tok-match-b")

	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "user match", "platform": "web", "user_id": "user-42",
	})

	processSentryJobs(h)

	links, err := h.store.ListTicketSentryLinks(context.Background(), ticketID)
	if err != nil {
		t.Fatalf("list links: %v", err)
	}
	if len(links) != 3 {
		t.Fatalf("want 3 links, got %d", len(links))
	}
	for _, l := range links {
		if l.MatchMethod != "user_time" {
			t.Fatalf("want user_time, got %s", l.MatchMethod)
		}
	}
}

func TestR_SENTRY_03_NoTokenNoJob(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/sentry", map[string]any{
		"config": map[string]any{"org": "acme", "project": "web"},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put sentry: %d %v", code, body)
	}
	h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "no token", "platform": "web",
	})
	if n := countJobsKind(h, "sentry_enrich"); n != 0 {
		t.Fatalf("expected no sentry_enrich job, got %d", n)
	}
}

func TestR_SENTRY_04_RetryScheduling(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/0/organizations/acme/" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.URL.Path == "/api/0/organizations/acme/issues/" {
			_ = json.NewEncoder(w).Encode([]map[string]any{})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	saveSentryWithToken(t, h, seed, srv.URL, "tok-retry")

	_, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "retry me", "platform": "web", "user_id": "retry-user",
	})

	before := time.Now()
	processSentryJobs(h)

	var attempt int
	var runAt time.Time
	err := h.db.QueryRow(`
		SELECT (payload->>'attempt')::int, run_at FROM jobs
		WHERE kind='sentry_enrich' AND payload->>'report_id'=$1 ORDER BY created_at DESC LIMIT 1`,
		reportID).Scan(&attempt, &runAt)
	if err != nil {
		t.Fatalf("next job: %v", err)
	}
	if attempt != 2 {
		t.Fatalf("want attempt 2, got %d", attempt)
	}
	wantMin := before.Add(50 * time.Second)
	wantMax := before.Add(90 * time.Second)
	if runAt.Before(wantMin) || runAt.After(wantMax) {
		t.Fatalf("run_at %v not ~1m after %v", runAt, before)
	}

	if _, err := h.db.Exec(`UPDATE jobs SET run_at = now() - interval '1 second' WHERE kind='sentry_enrich' AND status='pending'`); err != nil {
		t.Fatalf("bump run_at: %v", err)
	}
	processSentryJobs(h)
	err = h.db.QueryRow(`
		SELECT (payload->>'attempt')::int, run_at FROM jobs
		WHERE kind='sentry_enrich' AND payload->>'report_id'=$1 AND status='pending' ORDER BY created_at DESC LIMIT 1`,
		reportID).Scan(&attempt, &runAt)
	if err != nil {
		t.Fatalf("third job: %v", err)
	}
	if attempt != 3 {
		t.Fatalf("want attempt 3, got %d", attempt)
	}
	wantMin = before.Add(4*time.Minute + 50*time.Second)
	wantMax = before.Add(5*time.Minute + 30*time.Second)
	if runAt.Before(wantMin) || runAt.After(wantMax) {
		t.Fatalf("attempt 3 run_at %v not ~5m after start", runAt)
	}

	if _, err := h.db.Exec(`UPDATE jobs SET run_at = now() - interval '1 second' WHERE kind='sentry_enrich' AND status='pending'`); err != nil {
		t.Fatalf("bump run_at: %v", err)
	}
	processSentryJobs(h)
	var pending int
	_ = h.db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE kind='sentry_enrich' AND status='pending'`).Scan(&pending)
	if pending != 0 {
		t.Fatalf("should stop after attempt 3, pending=%d", pending)
	}
}

func TestR_SENTRY_08_CountOtherTicketsForIssue(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	ticketA, reportA, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "a", "platform": "web",
	})
	ticketB, reportB, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "b", "platform": "web",
	})
	issueID := "issue-shared"
	for _, row := range []struct{ ticketID, reportID string }{
		{ticketA, reportA}, {ticketB, reportB},
	} {
		if _, err := h.db.Exec(`
			INSERT INTO ticket_sentry_links(ticket_id, report_id, project_id, sentry_issue_id, match_method)
			VALUES ($1,$2,$3,$4,'event_id')`, row.ticketID, row.reportID, seed.ProjectID, issueID); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	n, err := h.store.CountOtherTicketsForSentryIssue(context.Background(), seed.ProjectID, issueID, ticketA)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("want 1 other ticket, got %d", n)
	}
}

func TestR_SENTRY_08b_CountOtherTicketsBatchOnTicket(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	ticketA, reportA, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "batch a", "platform": "web",
	})
	ticketB, reportB, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "batch b", "platform": "web",
	})
	ticketC, reportC, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "batch c", "platform": "web",
	})
	shared := "issue-batch-shared"
	onlyB := "issue-batch-b-only"
	for _, row := range []struct{ ticketID, reportID, issueID string }{
		{ticketA, reportA, shared}, {ticketB, reportB, shared}, {ticketC, reportC, shared},
		{ticketB, reportB, onlyB},
	} {
		if _, err := h.db.Exec(`
			INSERT INTO ticket_sentry_links(ticket_id, report_id, project_id, sentry_issue_id, match_method)
			VALUES ($1,$2,$3,$4,'event_id')`, row.ticketID, row.reportID, seed.ProjectID, row.issueID); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	counts, err := h.store.CountOtherTicketsForSentryIssuesOnTicket(
		context.Background(), seed.ProjectID, ticketA, []string{shared, onlyB, "issue-none"},
	)
	if err != nil {
		t.Fatalf("batch count: %v", err)
	}
	if counts[shared] != 2 {
		t.Fatalf("shared issue: want 2 others got %d", counts[shared])
	}
	if counts[onlyB] != 1 {
		t.Fatalf("onlyB: want 1 got %d", counts[onlyB])
	}
	if _, ok := counts["issue-none"]; ok {
		t.Fatalf("missing issue should be absent from map, got %+v", counts)
	}
}

func TestR_SENTRY_05b_400NoRetry(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/0/organizations/acme/" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"detail":"bad request"}`))
	}))
	t.Cleanup(srv.Close)
	saveSentryWithToken(t, h, seed, srv.URL, "tok-400")

	h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "400", "platform": "web",
		"context": map[string]any{"sentry_event_id": "evt-400"},
	})
	processSentryJobs(h)
	var pending int
	_ = h.db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE kind='sentry_enrich' AND status='pending'`).Scan(&pending)
	if pending != 0 {
		t.Fatalf("400 should not schedule retry, pending=%d", pending)
	}
}

func TestR_SENTRY_05_401NoRetry(t *testing.T) {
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
	saveSentryWithToken(t, h, seed, srv.URL, "tok-401")

	h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "401", "platform": "web",
		"context": map[string]any{"sentry_event_id": "evt-401"},
	})
	processSentryJobs(h)
	var pending int
	_ = h.db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE kind='sentry_enrich' AND status='pending'`).Scan(&pending)
	if pending != 0 {
		t.Fatalf("401 should not schedule retry, pending=%d", pending)
	}
}

func TestR_SENTRY_06_429UsesRetryAfter(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/0/organizations/acme/" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(srv.Close)
	saveSentryWithToken(t, h, seed, srv.URL, "tok-429")

	_, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "rate limit", "platform": "web",
		"context": map[string]any{"sentry_event_id": "evt-429"},
	})

	before := time.Now()
	processSentryJobs(h)
	var runAt time.Time
	err := h.db.QueryRow(`
		SELECT run_at FROM jobs WHERE kind='sentry_enrich' AND payload->>'report_id'=$1 AND status='pending'`,
		reportID).Scan(&runAt)
	if err != nil {
		t.Fatalf("retry job: %v", err)
	}
	if runAt.Before(before.Add(115*time.Second)) || runAt.After(before.Add(125*time.Second)) {
		t.Fatalf("expected run_at ~120s after now, got %v", runAt.Sub(before))
	}
}

func TestR_SENTRY_07_RefreshStaleCounts(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/0/organizations/acme/":
			w.WriteHeader(http.StatusOK)
		case "/api/0/organizations/acme/issues/5555/":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "5555", "shortId": "WEB-5555", "title": "Stale", "count": "99", "userCount": 77,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	saveSentryWithToken(t, h, seed, srv.URL, "tok-refresh")

	ticketID, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "stale refresh", "platform": "web",
	})

	_, err := h.db.Exec(`
		INSERT INTO ticket_sentry_links(
			ticket_id, report_id, project_id, sentry_issue_id, match_method, fetched_at, event_count, user_count
		) VALUES ($1,$2,$3,'5555','event_id', now() - interval '2 hours', 1, 1)`,
		ticketID, reportID, seed.ProjectID)
	if err != nil {
		t.Fatalf("insert link: %v", err)
	}

	if err := h.store.RefreshStaleSentryLinks(context.Background(), ticketID); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	links, err := h.store.ListTicketSentryLinks(context.Background(), ticketID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(links) != 1 {
		t.Fatalf("want 1 link")
	}
	if links[0].EventCount == nil || *links[0].EventCount != 99 {
		t.Fatalf("event_count: %+v", links[0].EventCount)
	}
	if links[0].UserCount == nil || *links[0].UserCount != 77 {
		t.Fatalf("user_count: %+v", links[0].UserCount)
	}
}

func TestR_SENTRY_07b_RefreshStale_404SkipsSecondRefreshed(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/0/organizations/acme/":
			w.WriteHeader(http.StatusOK)
		case "/api/0/organizations/acme/issues/gone/":
			w.WriteHeader(http.StatusNotFound)
		case "/api/0/organizations/acme/issues/6666/":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "6666", "shortId": "WEB-6666", "title": "Fresh", "count": "42", "userCount": 0,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	saveSentryWithToken(t, h, seed, srv.URL, "tok-refresh-404")

	ticketID, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "stale refresh multi", "platform": "web",
	})

	for _, issueID := range []string{"gone", "6666"} {
		_, err := h.db.Exec(`
			INSERT INTO ticket_sentry_links(
				ticket_id, report_id, project_id, sentry_issue_id, match_method, fetched_at, event_count, user_count
			) VALUES ($1,$2,$3,$4,'event_id', now() - interval '2 hours', 1, 1)`,
			ticketID, reportID, seed.ProjectID, issueID)
		if err != nil {
			t.Fatalf("insert link %s: %v", issueID, err)
		}
	}

	if err := h.store.RefreshStaleSentryLinks(context.Background(), ticketID); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	links, err := h.store.ListTicketSentryLinks(context.Background(), ticketID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(links) != 2 {
		t.Fatalf("want 2 links, got %d", len(links))
	}
	byIssue := map[string]application.TicketSentryLink{}
	for _, l := range links {
		byIssue[l.SentryIssueID] = l
	}
	if byIssue["gone"].EventCount == nil || *byIssue["gone"].EventCount != 1 {
		t.Fatalf("404 link should stay stale, event_count %+v", byIssue["gone"].EventCount)
	}
	if byIssue["6666"].EventCount == nil || *byIssue["6666"].EventCount != 42 {
		t.Fatalf("refreshed event_count: %+v", byIssue["6666"].EventCount)
	}
	if byIssue["6666"].UserCount == nil || *byIssue["6666"].UserCount != 0 {
		t.Fatalf("user_count 0 should be stored as 0, got %+v", byIssue["6666"].UserCount)
	}
}
