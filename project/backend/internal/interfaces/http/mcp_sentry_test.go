package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func parseMCPJSON(t *testing.T, text string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("parse mcp json: %v\n%s", err, text)
	}
	return out
}

func insertSentryLink(
	t *testing.T, h *reportHarness, ticketID, reportID, projectID, issueID, match string,
	lastSeen time.Time, userCount int64, frames, crumbs string,
) {
	t.Helper()
	if frames == "" {
		frames = `[]`
	}
	if crumbs == "" {
		crumbs = `[]`
	}
	_, err := h.db.Exec(`
		INSERT INTO ticket_sentry_links(
			ticket_id, report_id, project_id, sentry_issue_id, sentry_short_id,
			title, culprit, level, event_count, user_count,
			first_seen, last_seen, first_release, permalink,
			frames, breadcrumbs, match_method, fetched_at
		) VALUES ($1,$2,$3,$4,'WEB-'||$4,'Boom','app.tsx','error',10,$5,
			$6,$6,'web@1.0.0','https://sentry.io/issues/'||$4||'/',
			$7::jsonb,$8::jsonb,$9, now())`,
		ticketID, reportID, projectID, issueID, userCount, lastSeen, frames, crumbs, match)
	if err != nil {
		t.Fatalf("insert link: %v", err)
	}
}

func TestR_SENTRY_MCP_GetContext_matchA(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	mcpToken, _ := h.createMCPToken(seed.AccessToken, seed.ProjectID)

	ticketID, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "match a ctx", "platform": "web",
	})
	frames := `[{"filename":"app.tsx","function":"render","lineno":41,"context_line":"return null"}]`
	insertSentryLink(t, h, ticketID, reportID, seed.ProjectID, "7001", "event_id", time.Now().UTC(), 230, frames, `[]`)

	_, body := h.mcpCall(mcpToken, "get_feedback_context", map[string]any{"ticket_id": ticketID})
	text, isErr := h.mcpResultText(body)
	if isErr {
		t.Fatalf("error: %s", text)
	}
	ctx := parseMCPJSON(t, text)
	sentry, ok := ctx["sentry"].([]any)
	if !ok || len(sentry) != 1 {
		t.Fatalf("sentry: %+v", ctx["sentry"])
	}
	item := sentry[0].(map[string]any)
	if item["match"] != "event_id" || item["short_id"] != "WEB-7001" {
		t.Fatalf("link fields: %+v", item)
	}
	if _, hasNote := item["note"]; hasNote {
		t.Fatalf("event_id match should not have note: %+v", item)
	}
	framesOut, _ := item["frames"].([]any)
	if len(framesOut) != 1 {
		t.Fatalf("frames: %+v", item["frames"])
	}
	f0 := framesOut[0].(map[string]any)
	if f0["file"] != "app.tsx" || f0["line"].(float64) != 41 {
		t.Fatalf("frame map: %+v", f0)
	}
}

func TestR_SENTRY_MCP_GetContext_matchB_note(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	mcpToken, _ := h.createMCPToken(seed.AccessToken, seed.ProjectID)

	reportAt := time.Date(2026, 6, 1, 12, 10, 0, 0, time.UTC)
	lastSeen := reportAt.Add(-2 * time.Minute)

	ticketID, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "match b ctx", "platform": "web", "user_id": "u1",
	})
	_, err := h.db.Exec(`UPDATE reports SET created_at=$2 WHERE id=$1`, reportID, reportAt)
	if err != nil {
		t.Fatalf("set report time: %v", err)
	}
	insertSentryLink(t, h, ticketID, reportID, seed.ProjectID, "7002", "user_time", lastSeen, 5, `[]`, `[]`)

	_, body := h.mcpCall(mcpToken, "get_feedback_context", map[string]any{"ticket_id": ticketID})
	text, isErr := h.mcpResultText(body)
	if isErr {
		t.Fatalf("error: %s", text)
	}
	ctx := parseMCPJSON(t, text)
	item := ctx["sentry"].([]any)[0].(map[string]any)
	note, _ := item["note"].(string)
	if !strings.Contains(note, "probable match") || !strings.Contains(note, "2 min before the report") {
		t.Fatalf("note: %q", note)
	}
}

func TestR_SENTRY_MCP_GetContext_noLinks_emptyArray(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	mcpToken, _ := h.createMCPToken(seed.AccessToken, seed.ProjectID)
	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "no sentry", "platform": "web",
	})

	_, body := h.mcpCall(mcpToken, "get_feedback_context", map[string]any{"ticket_id": ticketID})
	text, isErr := h.mcpResultText(body)
	if isErr {
		t.Fatalf("error: %s", text)
	}
	ctx := parseMCPJSON(t, text)
	sentry := ctx["sentry"].([]any)
	if len(sentry) != 0 {
		t.Fatalf("expected empty sentry array, got %+v", sentry)
	}
}

func TestR_SENTRY_MCP_GetContext_refreshStaleInvoked(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	mcpToken, _ := h.createMCPToken(seed.AccessToken, seed.ProjectID)

	var refreshHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/0/organizations/acme/issues/8888/" {
			refreshHits.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "8888", "count": "50", "userCount": 40})
			return
		}
		if r.URL.Path == "/api/0/organizations/acme/" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	saveSentryWithToken(t, h, seed, srv.URL, "tok-mcp-refresh")

	ticketID, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "stale via mcp", "platform": "web",
	})
	_, err := h.db.Exec(`
		INSERT INTO ticket_sentry_links(
			ticket_id, report_id, project_id, sentry_issue_id, match_method, fetched_at, event_count, user_count
		) VALUES ($1,$2,$3,'8888','event_id', now() - interval '2 hours', 1, 1)`,
		ticketID, reportID, seed.ProjectID)
	if err != nil {
		t.Fatalf("insert stale link: %v", err)
	}

	_, body := h.mcpCall(mcpToken, "get_feedback_context", map[string]any{"ticket_id": ticketID})
	text, isErr := h.mcpResultText(body)
	if isErr {
		t.Fatalf("error: %s", text)
	}
	if refreshHits.Load() != 1 {
		t.Fatalf("expected RefreshStaleSentryLinks to call Sentry once, got %d", refreshHits.Load())
	}
	ctx := parseMCPJSON(t, text)
	item := ctx["sentry"].([]any)[0].(map[string]any)
	if item["events"].(float64) != 50 {
		t.Fatalf("refreshed events: %+v", item)
	}
}

func TestR_SENTRY_MCP_ListOpen_sentryUsers(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	mcpToken, _ := h.createMCPToken(seed.AccessToken, seed.ProjectID)

	ticketA, reportA, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "ticket a", "platform": "web",
	})
	ticketB, reportB, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "ticket b", "platform": "web",
	})
	ticketC, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "ticket c no sentry", "platform": "web",
	})

	now := time.Now().UTC()
	insertSentryLink(t, h, ticketA, reportA, seed.ProjectID, "a1", "event_id", now, 100, `[]`, `[]`)
	insertSentryLink(t, h, ticketA, reportA, seed.ProjectID, "a2", "event_id", now, 250, `[]`, `[]`)
	insertSentryLink(t, h, ticketB, reportB, seed.ProjectID, "b1", "event_id", now, 30, `[]`, `[]`)

	_, body := h.mcpCall(mcpToken, "list_open_feedback", map[string]any{})
	text, isErr := h.mcpResultText(body)
	if isErr {
		t.Fatalf("error: %s", text)
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(text), &list); err != nil {
		t.Fatalf("list json: %v", err)
	}
	byID := map[string]map[string]any{}
	for _, row := range list {
		byID[row["id"].(string)] = row
	}
	if byID[ticketA]["sentry_users"].(float64) != 250 {
		t.Fatalf("ticket A max users: %+v", byID[ticketA])
	}
	if byID[ticketB]["sentry_users"].(float64) != 30 {
		t.Fatalf("ticket B users: %+v", byID[ticketB])
	}
	if _, ok := byID[ticketC]["sentry_users"]; ok {
		t.Fatalf("ticket C should omit sentry_users: %+v", byID[ticketC])
	}
}

func TestR_SENTRY_MCP_ListOpen_sentryUsers_oneQueryPath(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	ticketIDs := make([]string, 0, 4)
	for i := 0; i < 4; i++ {
		tid, rid, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
			"type": "bug", "message": fmt.Sprintf("bulk %d", i), "platform": "web",
		})
		insertSentryLink(t, h, tid, rid, seed.ProjectID, fmt.Sprintf("q%d", i), "event_id", time.Now().UTC(), int64(10+i), `[]`, `[]`)
		ticketIDs = append(ticketIDs, tid)
	}

	counts, err := h.store.MaxSentryUserCountsForTickets(context.Background(), seed.ProjectID, ticketIDs)
	if err != nil {
		t.Fatalf("batch counts: %v", err)
	}
	if len(counts) != 4 {
		t.Fatalf("expected 4 ticket counts in one query, got %+v", counts)
	}
	for i, tid := range ticketIDs {
		if counts[tid] != int64(10+i) {
			t.Fatalf("ticket %s: want %d got %d", tid, 10+i, counts[tid])
		}
	}
}

func hideTicketSentryLinksTable(t *testing.T, h *reportHarness) {
	t.Helper()
	if _, err := h.db.Exec(`ALTER TABLE ticket_sentry_links RENAME TO ticket_sentry_links_hidden`); err != nil {
		t.Fatalf("hide ticket_sentry_links: %v", err)
	}
	t.Cleanup(func() {
		_, _ = h.db.Exec(`ALTER TABLE ticket_sentry_links_hidden RENAME TO ticket_sentry_links`)
	})
}

func TestR_SENTRY_MCP_GetContext_listLinksFails_emptySentry(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	mcpToken, _ := h.createMCPToken(seed.AccessToken, seed.ProjectID)
	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "sentry table gone", "platform": "web",
	})
	hideTicketSentryLinksTable(t, h)

	_, body := h.mcpCall(mcpToken, "get_feedback_context", map[string]any{"ticket_id": ticketID})
	text, isErr := h.mcpResultText(body)
	if isErr {
		t.Fatalf("tool must not fail when sentry list errors: %s", text)
	}
	ctx := parseMCPJSON(t, text)
	if ctx["ticket"] == nil {
		t.Fatalf("expected ticket in context")
	}
	sentry := ctx["sentry"].([]any)
	if len(sentry) != 0 {
		t.Fatalf("expected empty sentry, got %+v", sentry)
	}
}

func TestR_SENTRY_MCP_GetContext_otherTicketsCountFails_omitsField(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	ticketID, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "other count fail", "platform": "web",
	})
	insertSentryLink(t, h, ticketID, reportID, seed.ProjectID, "oc1", "event_id", time.Now().UTC(), 1, `[]`, `[]`)

	ticket, err := h.store.GetTicket(context.Background(), ticketID)
	if err != nil {
		t.Fatalf("ticket: %v", err)
	}
	reports, _ := h.store.TicketReports(context.Background(), ticketID)
	links, err := h.store.ListTicketSentryLinks(context.Background(), ticketID)
	if err != nil {
		t.Fatalf("links: %v", err)
	}
	hideTicketSentryLinksTable(t, h)

	out := buildMCPSentryPayload(context.Background(), h.store, ticket, reports, links)
	if len(out) != 1 {
		t.Fatalf("payload: %+v", out)
	}
	if _, ok := out[0]["other_tickets"]; ok {
		t.Fatalf("other_tickets should be omitted when count fails: %+v", out[0])
	}
	if out[0]["short_id"] != "WEB-oc1" {
		t.Fatalf("link fields should remain: %+v", out[0])
	}
}

func TestR_SENTRY_MCP_ListOpen_sentryUsersQueryFails_omitsField(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")
	mcpToken, _ := h.createMCPToken(seed.AccessToken, seed.ProjectID)

	ticketID, reportID, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "users count fail", "platform": "web",
	})
	insertSentryLink(t, h, ticketID, reportID, seed.ProjectID, "uc1", "event_id", time.Now().UTC(), 99, `[]`, `[]`)
	hideTicketSentryLinksTable(t, h)

	_, body := h.mcpCall(mcpToken, "list_open_feedback", map[string]any{})
	text, isErr := h.mcpResultText(body)
	if isErr {
		t.Fatalf("list must not fail when sentry user counts error: %s", text)
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(text), &list); err != nil {
		t.Fatalf("list json: %v", err)
	}
	if len(list) < 1 {
		t.Fatalf("expected tickets, got %+v", list)
	}
	for _, row := range list {
		if row["id"] == ticketID {
			if _, ok := row["sentry_users"]; ok {
				t.Fatalf("sentry_users should be omitted: %+v", row)
			}
			return
		}
	}
	t.Fatalf("ticket %s not in list", ticketID)
}
