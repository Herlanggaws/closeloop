package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestTicketDetail_SentryPayload(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	ticketA, reportA, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "sentry detail a",
	})
	ticketB, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "sentry detail b",
	})
	issueID := "9001"
	frames := `[{"filename":"src/checkout/CartTotal.tsx","function":"render","lineno":42,"context_line":"const total = cart.summary.total;"}]`
	insertSentryLink(t, h, ticketA, reportA, seed.ProjectID, issueID, "event_id", time.Now().UTC(), 230, frames, `[]`)

	_, err := h.db.Exec(`
		INSERT INTO ticket_sentry_links(ticket_id, project_id, sentry_issue_id, match_method)
		VALUES ($1, $2, $3, 'event_id')`,
		ticketB, seed.ProjectID, issueID)
	if err != nil {
		t.Fatalf("insert second link: %v", err)
	}

	code, detail := h.do(http.MethodGet, "/api/tickets/"+ticketA, nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("ticket detail: %d %v", code, detail)
	}
	raw, ok := detail["sentry"]
	if !ok {
		t.Fatalf("missing sentry field: %v", detail)
	}
	sentry, ok := raw.([]any)
	if !ok || len(sentry) != 1 {
		t.Fatalf("sentry payload: %+v", raw)
	}
	item := sentry[0].(map[string]any)
	if item["match"] != "event_id" || item["users"].(float64) != 230 {
		t.Fatalf("link fields: %+v", item)
	}
	if item["other_tickets"].(float64) != 1 {
		t.Fatalf("other_tickets: %+v", item["other_tickets"])
	}
	ids, ok := item["other_ticket_ids"].([]any)
	if !ok || len(ids) != 1 || ids[0].(string) != ticketB {
		t.Fatalf("other_ticket_ids: %+v", item["other_ticket_ids"])
	}
	framesOut, _ := item["frames"].([]any)
	if len(framesOut) != 1 {
		t.Fatalf("frames: %+v", item["frames"])
	}
	b, _ := json.Marshal(detail)
	if strings.Contains(string(b), "sntrys_") {
		t.Fatalf("response leaked raw sentry token: %s", b)
	}
}

func TestListTickets_SentryUsers(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("free")

	ticketA, reportA, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{"type": "bug", "message": "list a"})
	ticketC, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{"type": "bug", "message": "list c"})
	insertSentryLink(t, h, ticketA, reportA, seed.ProjectID, "8001", "event_id", time.Now().UTC(), 42, `[]`, `[]`)

	code, body := h.do(http.MethodGet, "/api/projects/"+seed.ProjectID+"/tickets", nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("list tickets: %d %v", code, body)
	}
	tickets, _ := body["tickets"].([]any)
	byID := map[string]map[string]any{}
	for _, row := range tickets {
		m := row.(map[string]any)
		byID[m["id"].(string)] = m
	}
	if byID[ticketA]["sentry_users"].(float64) != 42 {
		t.Fatalf("ticket A sentry_users: %+v", byID[ticketA])
	}
	if _, ok := byID[ticketC]["sentry_users"]; ok {
		t.Fatalf("ticket C should omit sentry_users: %+v", byID[ticketC])
	}
}
