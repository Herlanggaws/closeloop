package httpapi

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/closeloop/api/internal/application"
)

type fakeIssueCreator struct {
	calls int
	issue application.ExternalIssue
	err   error
}

func (f *fakeIssueCreator) CreateIssue(
	ctx context.Context,
	installationID int64,
	owner, repo, title, body string,
) (application.ExternalIssue, error) {
	f.calls++
	if f.err != nil {
		return application.ExternalIssue{}, f.err
	}
	out := f.issue
	if out.Number == 0 {
		out.Number = 42
	}
	if out.HTMLURL == "" {
		out.HTMLURL = "https://github.com/" + owner + "/" + repo + "/issues/42"
	}
	return out, nil
}

func TestR_GHISSUE_01_RequiresGitHubApp(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("indie")
	h.server.GitHubIssueCreator = &fakeIssueCreator{}

	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "needs issue", "platform": "web",
	})

	code, body := h.do(http.MethodPost, "/api/tickets/"+ticketID+"/github-issue", map[string]any{}, h.authHeaders(seed.AccessToken))
	if code != 400 {
		t.Fatalf("want 400 without github_app, got %d %v", code, body)
	}
}

func TestR_GHISSUE_02_CreateAndIdempotent(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("indie")
	fake := &fakeIssueCreator{}
	h.server.GitHubIssueCreator = fake

	code, put := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/github_app", map[string]any{
		"config": map[string]any{
			"installation_id": 99,
			"account_login":   "acme",
			"repo_full_name":  "acme/app",
			"default_branch":  "main",
		},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put github_app: %d %v", code, put)
	}

	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "button broken on checkout", "platform": "web",
	})

	code, created := h.do(http.MethodPost, "/api/tickets/"+ticketID+"/github-issue", map[string]any{}, h.authHeaders(seed.AccessToken))
	if code != 201 {
		t.Fatalf("create: %d %v", code, created)
	}
	issue, _ := created["issue"].(map[string]any)
	if issue["number"] != float64(42) || issue["html_url"] == "" {
		t.Fatalf("issue payload=%v", created)
	}
	if issue["repo"] != "acme/app" {
		t.Fatalf("repo=%v", issue["repo"])
	}
	if fake.calls != 1 {
		t.Fatalf("want 1 create call, got %d", fake.calls)
	}

	code, again := h.do(http.MethodPost, "/api/tickets/"+ticketID+"/github-issue", map[string]any{}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("idempotent want 200, got %d %v", code, again)
	}
	if again["existing"] != true {
		t.Fatalf("want existing=true, got %v", again)
	}
	if fake.calls != 1 {
		t.Fatalf("idempotent must not recreate, calls=%d", fake.calls)
	}

	code, detail := h.do(http.MethodGet, "/api/tickets/"+ticketID, nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("detail: %d %v", code, detail)
	}
	found := false
	for _, raw := range detail["events"].([]any) {
		ev := raw.(map[string]any)
		if ev["kind"] == "github_issue_created" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing github_issue_created event")
	}
}

func TestR_GHISSUE_03_UpstreamError(t *testing.T) {
	h := newReportHarness(t)
	seed := h.seedUserProject("indie")
	h.server.GitHubIssueCreator = &fakeIssueCreator{err: context.DeadlineExceeded}

	_, _ = h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/github_app", map[string]any{
		"config": map[string]any{
			"installation_id": 1,
			"repo_full_name":  "acme/app",
			"default_branch":  "main",
		},
	}, h.authHeaders(seed.AccessToken))

	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "fail upstream", "platform": "web",
	})
	code, body := h.do(http.MethodPost, "/api/tickets/"+ticketID+"/github-issue", map[string]any{}, h.authHeaders(seed.AccessToken))
	if code != 502 {
		t.Fatalf("want 502, got %d %v", code, body)
	}
}

func linkGitHubIssue(t *testing.T, h *reportHarness, repo string) (seededProject, string) {
	t.Helper()
	seed := h.seedUserProject("indie")
	h.server.GitHubIssueCreator = &fakeIssueCreator{}
	code, put := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/github_app", map[string]any{
		"config": map[string]any{
			"installation_id": 99,
			"account_login":   "acme",
			"repo_full_name":  repo,
			"default_branch":  "main",
		},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put github_app: %d %v", code, put)
	}
	ticketID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "needs github close sync", "platform": "web",
	})
	code, created := h.do(http.MethodPost, "/api/tickets/"+ticketID+"/github-issue", map[string]any{}, h.authHeaders(seed.AccessToken))
	if code != 201 {
		t.Fatalf("create issue: %d %v", code, created)
	}
	return seed, ticketID
}

func ticketStatus(t *testing.T, h *reportHarness, seed seededProject, ticketID string) string {
	t.Helper()
	code, detail := h.do(http.MethodGet, "/api/tickets/"+ticketID, nil, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("detail: %d %v", code, detail)
	}
	ticket, _ := detail["ticket"].(map[string]any)
	status, _ := ticket["status"].(string)
	return status
}

func postGitHubEvent(t *testing.T, h *reportHarness, event string, payload any, signature string) (int, map[string]any) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const secret = "whsec-test"
	h.server.Cfg.GitHubAppWebhookSecret = secret
	if signature == "" {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		signature = "sha256=" + hex.EncodeToString(mac.Sum(nil))
	}
	req := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Hub-Signature-256", signature)
	req.Header.Set("X-GitHub-Event", event)
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode webhook %d: %v body=%s", rec.Code, err, rec.Body.String())
		}
	}
	return rec.Code, out
}

func githubIssueClosed(repo string, number int, stateReason string) map[string]any {
	return map[string]any{
		"action": "closed",
		"issue": map[string]any{
			"number":       number,
			"state_reason": stateReason,
		},
		"repository": map[string]any{"full_name": repo},
	}
}

func TestGitHubWebhook_IssueClosedCompletedMarksFixed(t *testing.T) {
	h := newReportHarness(t)
	seed, ticketID := linkGitHubIssue(t, h, "acme/app")

	code, body := postGitHubEvent(t, h, "issues", githubIssueClosed("acme/app", 42, "completed"), "")
	if code != 200 {
		t.Fatalf("webhook: %d %v", code, body)
	}
	if body["ticket_id"] != ticketID {
		t.Fatalf("ticket_id=%v want %s", body["ticket_id"], ticketID)
	}
	if status := ticketStatus(t, h, seed, ticketID); status != "fixed" {
		t.Fatalf("status=%s", status)
	}
}

func TestGitHubWebhook_IssueClosedNotPlannedStaysOpen(t *testing.T) {
	h := newReportHarness(t)
	seed, ticketID := linkGitHubIssue(t, h, "acme/app")

	code, body := postGitHubEvent(t, h, "issues", githubIssueClosed("acme/app", 42, "not_planned"), "")
	if code != 200 {
		t.Fatalf("webhook: %d %v", code, body)
	}
	if status := ticketStatus(t, h, seed, ticketID); status != "open" {
		t.Fatalf("status=%s", status)
	}
}

func TestGitHubWebhook_IssueClosedOtherRepoSameNumberIgnored(t *testing.T) {
	h := newReportHarness(t)
	first, firstTicket := linkGitHubIssue(t, h, "acme/app")
	second, secondTicket := linkGitHubIssue(t, h, "other/lib")

	code, body := postGitHubEvent(t, h, "issues", githubIssueClosed("acme/app", 42, "completed"), "")
	if code != 200 {
		t.Fatalf("webhook: %d %v", code, body)
	}
	if body["ticket_id"] != firstTicket {
		t.Fatalf("ticket_id=%v want %s", body["ticket_id"], firstTicket)
	}
	if status := ticketStatus(t, h, first, firstTicket); status != "fixed" {
		t.Fatalf("acme/app status=%s", status)
	}
	if status := ticketStatus(t, h, second, secondTicket); status != "open" {
		t.Fatalf("other/lib status=%s", status)
	}
}

func TestGitHubWebhook_IssueClosedBadSignature(t *testing.T) {
	h := newReportHarness(t)
	code, body := postGitHubEvent(t, h, "issues", githubIssueClosed("acme/app", 42, "completed"), "sha256=deadbeef")
	if code != 401 {
		t.Fatalf("want 401, got %d %v", code, body)
	}
}

// slowIssueCreator holds each CreateIssue until release is closed, so two
// clicks can overlap the way they did on prod (issues #100 and #101).
type slowIssueCreator struct {
	mu      sync.Mutex
	calls   int
	started chan struct{}
	release chan struct{}
}

func (f *slowIssueCreator) CreateIssue(
	ctx context.Context,
	installationID int64,
	owner, repo, title, body string,
) (application.ExternalIssue, error) {
	f.mu.Lock()
	f.calls++
	n := f.calls
	f.mu.Unlock()
	select {
	case f.started <- struct{}{}:
	default:
	}
	<-f.release
	if err := ctx.Err(); err != nil {
		return application.ExternalIssue{}, err
	}
	return application.ExternalIssue{
		Number:  40 + n,
		HTMLURL: fmt.Sprintf("https://github.com/%s/%s/issues/%d", owner, repo, 40+n),
	}, nil
}

func setupGitHubIssueTicket(t *testing.T, h *reportHarness) (seed seededProject, ticketID string) {
	t.Helper()
	seed = h.seedUserProject("indie")
	code, put := h.do(http.MethodPut, "/api/projects/"+seed.ProjectID+"/integrations/github_app", map[string]any{
		"config": map[string]any{
			"installation_id": 99,
			"repo_full_name":  "acme/app",
			"default_branch":  "main",
		},
	}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("put github_app: %d %v", code, put)
	}
	ticketID, _, _, _, _ = h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "double click", "platform": "web",
	})
	return seed, ticketID
}

func TestR_GHISSUE_07_ConcurrentClicksMakeOneIssue(t *testing.T) {
	h := newReportHarness(t)
	fake := &slowIssueCreator{started: make(chan struct{}, 1), release: make(chan struct{})}
	h.server.GitHubIssueCreator = fake
	seed, ticketID := setupGitHubIssueTicket(t, h)

	type result struct {
		code int
		body map[string]any
	}
	results := make(chan result, 2)
	post := func() {
		code, body := h.do(http.MethodPost, "/api/tickets/"+ticketID+"/github-issue", map[string]any{}, h.authHeaders(seed.AccessToken))
		results <- result{code, body}
	}
	go post()
	<-fake.started // first click is now inside GitHub
	go post()
	time.Sleep(300 * time.Millisecond) // second click is waiting on the lock
	close(fake.release)

	codes := map[int]int{}
	for i := 0; i < 2; i++ {
		r := <-results
		codes[r.code]++
	}
	if fake.calls != 1 {
		t.Fatalf("want exactly 1 GitHub create, got %d", fake.calls)
	}
	if codes[201] != 1 || codes[200] != 1 {
		t.Fatalf("want one 201 and one 200 (existing), got %v", codes)
	}
}

func TestR_GHISSUE_08_ClientGoneStillSavesIssue(t *testing.T) {
	h := newReportHarness(t)
	fake := &slowIssueCreator{started: make(chan struct{}, 1), release: make(chan struct{})}
	h.server.GitHubIssueCreator = fake
	seed, ticketID := setupGitHubIssueTicket(t, h)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		req := httptest.NewRequest(http.MethodPost, "/api/tickets/"+ticketID+"/github-issue", bytes.NewReader([]byte("{}"))).WithContext(ctx)
		for k, v := range h.authHeaders(seed.AccessToken) {
			req.Header.Set(k, v)
		}
		req.Header.Set("Content-Type", "application/json")
		h.router.ServeHTTP(httptest.NewRecorder(), req)
	}()
	<-fake.started
	cancel() // browser connection dropped while GitHub was creating the issue
	close(fake.release)
	<-done

	code, again := h.do(http.MethodPost, "/api/tickets/"+ticketID+"/github-issue", map[string]any{}, h.authHeaders(seed.AccessToken))
	if code != 200 || again["existing"] != true {
		t.Fatalf("retry after dropped request must return the saved issue, got %d %v", code, again)
	}
	if fake.calls != 1 {
		t.Fatalf("want 1 GitHub create, got %d", fake.calls)
	}
}
