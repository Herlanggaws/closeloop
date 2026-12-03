package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/closeloop/api/internal/application"
)

type fakeLinearCreator struct {
	calls int
}

func (f *fakeLinearCreator) CreateLinearIssue(
	ctx context.Context, apiKey, teamID, title, body string,
) (application.TrackerIssue, error) {
	f.calls++
	return application.TrackerIssue{
		ID: "lin_1", Key: "ENG-1", URL: "https://linear.app/acme/issue/ENG-1", Provider: "linear",
	}, nil
}

type fakeJiraCreator struct {
	calls int
}

func (f *fakeJiraCreator) CreateJiraIssue(
	ctx context.Context, email, apiToken, site, projectKey, title, body string,
) (application.TrackerIssue, error) {
	f.calls++
	return application.TrackerIssue{
		ID: "10001", Key: "ENG-9", URL: "https://acme.atlassian.net/browse/ENG-9", Provider: "jira",
	}, nil
}

func TestR_TRACK_01_LinearCreateAndWebhookCloses(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("studio")

	code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/linear", map[string]any{
		"config": map[string]any{"api_key": "lin_key", "team_id": "team_1", "webhook_secret": "lin_secret"},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("connect linear: %d %v", code, body)
	}

	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "linear sync", "platform": "web",
	})

	fake := &fakeLinearCreator{}
	result, err := h.store.CreateLinearIssueForTicket(context.Background(), ticketID, "http://web.test", fake)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if result.Issue.URL == "" || fake.calls != 1 {
		t.Fatalf("unexpected result %#v calls=%d", result, fake.calls)
	}

	code, wh := h.postSigned("/webhooks/linear", "Linear-Signature", "", "lin_secret",
		linearClosePayload("lin_1", "completed", time.Now()))
	if code != 200 {
		t.Fatalf("webhook: %d %v", code, wh)
	}

	code, detail := h.do(http.MethodGet, "/api/tickets/"+ticketID, nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("detail: %d %v", code, detail)
	}
	ticket := detail["ticket"].(map[string]any)
	if ticket["status"] != "fixed" {
		t.Fatalf("expected fixed, got %v", ticket["status"])
	}
}

func TestR_TRACK_02_JiraCreateAndWebhookCloses(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("studio")

	code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/jira", map[string]any{
		"config": map[string]any{
			"email": "dev@acme.com", "api_token": "tok", "site": "acme.atlassian.net", "project_key": "ENG",
			"webhook_secret": "jira_secret",
		},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("connect jira: %d %v", code, body)
	}

	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "jira sync", "platform": "web",
	})

	fake := &fakeJiraCreator{}
	result, err := h.store.CreateJiraIssueForTicket(context.Background(), ticketID, "http://web.test", fake)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if result.Issue.Key != "ENG-9" {
		t.Fatalf("unexpected %#v", result)
	}

	code, wh := h.postSigned("/webhooks/jira", "X-Hub-Signature", "sha256=", "jira_secret",
		jiraClosePayload("10001", "ENG-9", ""))
	if code != 200 {
		t.Fatalf("webhook: %d %v", code, wh)
	}

	code, detail := h.do(http.MethodGet, "/api/tickets/"+ticketID, nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("detail: %d", code)
	}
	if detail["ticket"].(map[string]any)["status"] != "fixed" {
		t.Fatalf("expected fixed, got %v", detail["ticket"])
	}
}

func TestR_TRACK_03_LinearRequiresConfig(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("studio")
	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "no linear", "platform": "web",
	})
	_, err := h.store.CreateLinearIssueForTicket(context.Background(), ticketID, "http://web.test", &fakeLinearCreator{})
	if err == nil {
		t.Fatal("expected error without linear integration")
	}
}

func (h *reportHarness) postSigned(path, header, prefix, secret string, body map[string]any) (int, map[string]any) {
	h.t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		h.t.Fatalf("marshal: %v", err)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(raw)
	return h.do(http.MethodPost, path, body, map[string]string{header: prefix + hex.EncodeToString(mac.Sum(nil))})
}

func linearClosePayload(issueID, stateType string, sentAt time.Time) map[string]any {
	return map[string]any{
		"action":           "update",
		"type":             "Issue",
		"webhookTimestamp": sentAt.UnixMilli(),
		"data": map[string]any{
			"id":    issueID,
			"state": map[string]any{"type": stateType, "name": stateType},
		},
	}
}

func jiraClosePayload(id, key, resolution string) map[string]any {
	issue := map[string]any{"id": id, "key": key}
	if resolution != "" {
		issue["fields"] = map[string]any{"resolution": map[string]any{"name": resolution}}
	}
	return map[string]any{
		"webhookEvent": "jira:issue_updated",
		"issue":        issue,
		"changelog": map[string]any{
			"items": []map[string]any{{"field": "status", "toString": "Done"}},
		},
	}
}

type trackerSeed struct {
	seed     seededProject
	ticketID string
}

func (h *reportHarness) seedLinearTicket(secret, issueID string) trackerSeed {
	h.t.Helper()
	seed := h.seedUserProject("studio")
	cfg := map[string]any{"api_key": "lin_key", "team_id": "team_1"}
	if secret != "" {
		cfg["webhook_secret"] = secret
	}
	if code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/linear",
		map[string]any{"config": cfg}, h.authHeaders(seed.AccessToken)); code != 200 {
		h.t.Fatalf("connect linear: %d %v", code, body)
	}
	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "linear " + issueID, "platform": "web",
	})
	fake := &fakeLinearIssueID{id: issueID}
	if _, err := h.store.CreateLinearIssueForTicket(context.Background(), ticketID, "http://web.test", fake); err != nil {
		h.t.Fatalf("create: %v", err)
	}
	return trackerSeed{seed: seed, ticketID: ticketID}
}

func (h *reportHarness) seedJiraTicket(secret string) trackerSeed {
	h.t.Helper()
	seed := h.seedUserProject("studio")
	cfg := map[string]any{
		"email": "dev@acme.com", "api_token": "tok", "site": "acme.atlassian.net", "project_key": "ENG",
	}
	if secret != "" {
		cfg["webhook_secret"] = secret
	}
	if code, body := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/jira",
		map[string]any{"config": cfg}, h.authHeaders(seed.AccessToken)); code != 200 {
		h.t.Fatalf("connect jira: %d %v", code, body)
	}
	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "jira sync", "platform": "web",
	})
	if _, err := h.store.CreateJiraIssueForTicket(context.Background(), ticketID, "http://web.test", &fakeJiraCreator{}); err != nil {
		h.t.Fatalf("create: %v", err)
	}
	return trackerSeed{seed: seed, ticketID: ticketID}
}

type fakeLinearIssueID struct{ id string }

func (f *fakeLinearIssueID) CreateLinearIssue(
	ctx context.Context, apiKey, teamID, title, body string,
) (application.TrackerIssue, error) {
	return application.TrackerIssue{ID: f.id, Key: "ENG-" + f.id, URL: "https://linear.app/x/" + f.id, Provider: "linear"}, nil
}

func (h *reportHarness) ticketStatus(ts trackerSeed) string {
	h.t.Helper()
	code, detail := h.do(http.MethodGet, "/api/tickets/"+ts.ticketID, nil, h.authHeaders(ts.seed.AccessToken))
	if code != 200 {
		h.t.Fatalf("detail: %d %v", code, detail)
	}
	return detail["ticket"].(map[string]any)["status"].(string)
}

func TestR_TRACK_04_LinearWebhookRejectsUnsigned(t *testing.T) {
	h := newReportHarness(t)
	ts := h.seedLinearTicket("lin_secret", "lin_unsigned")

	code, _ := h.do(http.MethodPost, "/webhooks/linear", linearClosePayload("lin_unsigned", "completed", time.Now()), nil)
	if code != 401 {
		t.Fatalf("unsigned: want 401, got %d", code)
	}
	code, _ = h.postSigned("/webhooks/linear", "Linear-Signature", "", "wrong", linearClosePayload("lin_unsigned", "completed", time.Now()))
	if code != 401 {
		t.Fatalf("wrong secret: want 401, got %d", code)
	}
	if got := h.ticketStatus(ts); got == "fixed" {
		t.Fatal("unsigned webhook marked the ticket fixed")
	}
}

func TestR_TRACK_05_LinearWebhookWithoutSecretIsRejected(t *testing.T) {
	h := newReportHarness(t)
	ts := h.seedLinearTicket("", "lin_nosecret")

	code, _ := h.postSigned("/webhooks/linear", "Linear-Signature", "", "", linearClosePayload("lin_nosecret", "completed", time.Now()))
	if code != 401 {
		t.Fatalf("want 401 when the project has no webhook secret, got %d", code)
	}
	if got := h.ticketStatus(ts); got == "fixed" {
		t.Fatal("ticket fixed without a webhook secret")
	}
}

func TestR_TRACK_06_LinearCanceledIsNotFixed(t *testing.T) {
	h := newReportHarness(t)
	ts := h.seedLinearTicket("lin_secret", "lin_canceled")

	code, body := h.postSigned("/webhooks/linear", "Linear-Signature", "", "lin_secret", linearClosePayload("lin_canceled", "canceled", time.Now()))
	if code != 200 || body["ignored"] != true {
		t.Fatalf("canceled: want ignored, got %d %v", code, body)
	}
	if got := h.ticketStatus(ts); got == "fixed" {
		t.Fatal("canceled Linear issue marked the ticket fixed")
	}
}

func TestR_TRACK_07_LinearRejectsOldDelivery(t *testing.T) {
	h := newReportHarness(t)
	ts := h.seedLinearTicket("lin_secret", "lin_replay")

	code, _ := h.postSigned("/webhooks/linear", "Linear-Signature", "", "lin_secret", linearClosePayload("lin_replay", "completed", time.Now().Add(-time.Hour)))
	if code != 401 {
		t.Fatalf("replayed delivery: want 401, got %d", code)
	}
	if got := h.ticketStatus(ts); got == "fixed" {
		t.Fatal("replayed webhook marked the ticket fixed")
	}
}

func TestR_TRACK_08_JiraWebhookRejectsUnsigned(t *testing.T) {
	h := newReportHarness(t)
	ts := h.seedJiraTicket("jira_secret")

	code, _ := h.do(http.MethodPost, "/webhooks/jira", jiraClosePayload("10001", "ENG-9", ""), nil)
	if code != 401 {
		t.Fatalf("unsigned: want 401, got %d", code)
	}
	if got := h.ticketStatus(ts); got == "fixed" {
		t.Fatal("unsigned Jira webhook marked the ticket fixed")
	}
}

func TestR_TRACK_09_JiraWontDoIsNotFixed(t *testing.T) {
	h := newReportHarness(t)
	ts := h.seedJiraTicket("jira_secret")

	code, body := h.postSigned("/webhooks/jira", "X-Hub-Signature", "sha256=", "jira_secret", jiraClosePayload("10001", "ENG-9", "Won't Do"))
	if code != 200 || body["ignored"] != true {
		t.Fatalf("won't do: want ignored, got %d %v", code, body)
	}
	if got := h.ticketStatus(ts); got == "fixed" {
		t.Fatal("Won't Do marked the ticket fixed")
	}
}

func TestR_TRACK_10_JiraSameKeyOnlyFixesSignedProject(t *testing.T) {
	h := newReportHarness(t)
	ours := h.seedJiraTicket("secret_a")
	theirs := h.seedJiraTicket("secret_b")

	code, body := h.postSigned("/webhooks/jira", "X-Hub-Signature", "sha256=", "secret_a", jiraClosePayload("10001", "ENG-9", ""))
	if code != 200 {
		t.Fatalf("signed: %d %v", code, body)
	}
	if got := h.ticketStatus(ours); got != "fixed" {
		t.Fatalf("signed project: want fixed, got %s", got)
	}
	if got := h.ticketStatus(theirs); got == "fixed" {
		t.Fatal("other project with the same Jira key was marked fixed")
	}
}

func TestR_TRACK_11_ResaveKeepsWebhookSecret(t *testing.T) {
	h := newReportHarness(t)
	ts := h.seedLinearTicket("lin_secret", "lin_resave")

	code, body := h.do(http.MethodPut, "/api/projects/"+ts.seed.ProjectID+"/integrations/linear", map[string]any{
		"config": map[string]any{"api_key": "lin_key2", "team_id": "team_1"},
	}, h.authHeaders(ts.seed.AccessToken))
	if code != 200 {
		t.Fatalf("resave: %d %v", code, body)
	}
	code, body = h.postSigned("/webhooks/linear", "Linear-Signature", "", "lin_secret", linearClosePayload("lin_resave", "completed", time.Now()))
	if code != 200 {
		t.Fatalf("signed after resave: %d %v", code, body)
	}
	if got := h.ticketStatus(ts); got != "fixed" {
		t.Fatalf("want fixed, got %s", got)
	}
}
