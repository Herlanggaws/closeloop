package httpapi

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/closeloop/api/internal/application"
	"github.com/closeloop/api/internal/infrastructure/githubapp"
)

type recordedIssuePatch struct {
	path string
	body map[string]any
}

// fakeGitHubAPI answers installation tokens and issue PATCH calls for the real
// githubapp client, so the tests see the exact request GitHub would get.
type fakeGitHubAPI struct {
	server      *httptest.Server
	mu          sync.Mutex
	patches     []recordedIssuePatch
	patchStatus int
	patchState  string
}

func newFakeGitHubAPI(t *testing.T) *fakeGitHubAPI {
	t.Helper()
	fake := &fakeGitHubAPI{patchStatus: http.StatusOK, patchState: "closed"}
	fake.server = httptest.NewServer(http.HandlerFunc(fake.handle))
	t.Cleanup(fake.server.Close)
	return fake
}

func (f *fakeGitHubAPI) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodPost && r.URL.Path == "/app/installations/99/access_tokens" {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"token": "installation-token"})
		return
	}
	if r.Method != http.MethodPatch {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	f.mu.Lock()
	f.patches = append(f.patches, recordedIssuePatch{path: r.URL.Path, body: body})
	status, state := f.patchStatus, f.patchState
	f.mu.Unlock()
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"state": state})
}

func (f *fakeGitHubAPI) recordedPatches() []recordedIssuePatch {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recordedIssuePatch(nil), f.patches...)
}

func (f *fakeGitHubAPI) respondToPatchWith(status int, state string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.patchStatus, f.patchState = status, state
}

func testGitHubAppKeyPEM(t *testing.T) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
}

// useFakeGitHubForClose wires the store to the fake GitHub API and returns a
// wait function that blocks until every background close has finished.
func useFakeGitHubForClose(t *testing.T, h *reportHarness) (fake *fakeGitHubAPI, waitForClose func()) {
	t.Helper()
	fake = newFakeGitHubAPI(t)
	client, err := githubapp.New(githubapp.Config{
		AppID:         "1",
		PrivateKeyPEM: testGitHubAppKeyPEM(t),
		APIBase:       fake.server.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	var running sync.WaitGroup
	h.store.GitHubIssueCloser = application.GitHubAppIssueCloser{Client: client}
	h.store.BackgroundRunner = func(task func()) {
		running.Add(1)
		go func() {
			defer running.Done()
			task()
		}()
	}
	return fake, running.Wait
}

func markTicketFixed(t *testing.T, h *reportHarness, seed seededProject, ticketID string) {
	t.Helper()
	code, body := h.do(http.MethodPatch, "/api/tickets/"+ticketID, map[string]any{"status": "fixed"}, h.authHeaders(seed.AccessToken))
	if code != 200 {
		t.Fatalf("mark fixed: %d %v", code, body)
	}
}

func ticketNotes(t *testing.T, h *reportHarness, ticketID string) []string {
	t.Helper()
	rows, err := h.db.Query(`
		SELECT payload->>'body' FROM ticket_events
		WHERE ticket_id=$1 AND kind='note' ORDER BY id`, ticketID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var notes []string
	for rows.Next() {
		var note string
		if err := rows.Scan(&note); err != nil {
			t.Fatal(err)
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return notes
}

func requireOnlyNote(t *testing.T, h *reportHarness, ticketID, want string) {
	t.Helper()
	notes := ticketNotes(t, h, ticketID)
	if len(notes) != 1 || notes[0] != want {
		t.Fatalf("notes=%v want [%q]", notes, want)
	}
}

func requireNoNotes(t *testing.T, h *reportHarness, ticketID string) {
	t.Helper()
	if notes := ticketNotes(t, h, ticketID); len(notes) != 0 {
		t.Fatalf("want no notes, got %v", notes)
	}
}

func TestR_GHISSUE_09_MarkFixedClosesGitHubIssue(t *testing.T) {
	h := newReportHarness(t)
	fake, waitForClose := useFakeGitHubForClose(t, h)
	seed, ticketID := linkGitHubIssue(t, h, "acme/app")

	markTicketFixed(t, h, seed, ticketID)
	waitForClose()

	patches := fake.recordedPatches()
	if len(patches) != 1 {
		t.Fatalf("want 1 PATCH, got %d", len(patches))
	}
	if patches[0].path != "/repos/acme/app/issues/42" {
		t.Fatalf("path=%q", patches[0].path)
	}
	if patches[0].body["state"] != "closed" || patches[0].body["state_reason"] != "completed" {
		t.Fatalf("body=%v", patches[0].body)
	}
	requireOnlyNote(t, h, ticketID, "GitHub issue #42 closed")
}

func TestR_GHISSUE_10_MCPMarkFixedClosesGitHubIssue(t *testing.T) {
	h := newReportHarness(t)
	fake, waitForClose := useFakeGitHubForClose(t, h)
	seed, ticketID := linkGitHubIssue(t, h, "acme/app")
	mcpToken, _ := h.createMCPToken(seed.AccessToken, seed.ProjectID)

	code, body := h.mcpCall(mcpToken, "mark_fixed", map[string]any{"ticket_id": ticketID, "note": "Fixed via MCP"})
	if text, isErr := h.mcpResultText(body); code != 200 || isErr {
		t.Fatalf("mark_fixed: %d %s", code, text)
	}
	waitForClose()

	if patches := fake.recordedPatches(); len(patches) != 1 || patches[0].body["state_reason"] != "completed" {
		t.Fatalf("patches=%v", patches)
	}
}

func TestR_GHISSUE_11_WebhookClosedDoesNotCallGitHubAgain(t *testing.T) {
	h := newReportHarness(t)
	fake, waitForClose := useFakeGitHubForClose(t, h)
	seed, ticketID := linkGitHubIssue(t, h, "acme/app")

	code, body := postGitHubEvent(t, h, "issues", githubIssueClosed("acme/app", 42, "completed"), "")
	if code != 200 {
		t.Fatalf("webhook: %d %v", code, body)
	}
	waitForClose()

	if status := ticketStatus(t, h, seed, ticketID); status != "fixed" {
		t.Fatalf("status=%s", status)
	}
	if patches := fake.recordedPatches(); len(patches) != 0 {
		t.Fatalf("webhook-originated fixed must not call GitHub, got %v", patches)
	}
	requireNoNotes(t, h, ticketID)
}

func TestR_GHISSUE_12_AlreadyClosedIssueIsNoOp(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		state     string
		wantNotes []string
	}{
		{name: "422 unprocessable", status: http.StatusUnprocessableEntity, state: "closed", wantNotes: nil},
		{name: "200 already closed", status: http.StatusOK, state: "closed", wantNotes: []string{"GitHub issue #42 closed"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newReportHarness(t)
			fake, waitForClose := useFakeGitHubForClose(t, h)
			fake.respondToPatchWith(tc.status, tc.state)
			seed, ticketID := linkGitHubIssue(t, h, "acme/app")

			markTicketFixed(t, h, seed, ticketID)
			waitForClose()

			if status := ticketStatus(t, h, seed, ticketID); status != "fixed" {
				t.Fatalf("status=%s", status)
			}
			if got := len(fake.recordedPatches()); got != 1 {
				t.Fatalf("want 1 PATCH, got %d", got)
			}
			notes := ticketNotes(t, h, ticketID)
			if len(notes) != len(tc.wantNotes) || (len(notes) == 1 && notes[0] != tc.wantNotes[0]) {
				t.Fatalf("notes=%v want %v", notes, tc.wantNotes)
			}
		})
	}
}

func TestR_GHISSUE_13_CloseFailureDoesNotBlockFixed(t *testing.T) {
	for _, failure := range []int{http.StatusInternalServerError, http.StatusForbidden, http.StatusNotFound} {
		t.Run(http.StatusText(failure), func(t *testing.T) {
			h := newReportHarness(t)
			fake, waitForClose := useFakeGitHubForClose(t, h)
			fake.respondToPatchWith(failure, "open")
			seed, ticketID := linkGitHubIssue(t, h, "acme/app")

			markTicketFixed(t, h, seed, ticketID)
			waitForClose()

			if status := ticketStatus(t, h, seed, ticketID); status != "fixed" {
				t.Fatalf("status=%s", status)
			}
			if got := len(fake.recordedPatches()); got != 1 {
				t.Fatalf("want 1 PATCH, got %d", got)
			}
			requireOnlyNote(t, h, ticketID, "Could not close GitHub issue #42")
		})
	}
}

func TestR_GHISSUE_14_NotEntitledOrgSkipsClose(t *testing.T) {
	h := newReportHarness(t)
	fake, waitForClose := useFakeGitHubForClose(t, h)
	seed, ticketID := linkGitHubIssue(t, h, "acme/app")
	if _, err := h.db.Exec(`UPDATE organizations SET plan='free' WHERE id=$1`, seed.OrgID); err != nil {
		t.Fatal(err)
	}

	markTicketFixed(t, h, seed, ticketID)
	waitForClose()

	if status := ticketStatus(t, h, seed, ticketID); status != "fixed" {
		t.Fatalf("status=%s", status)
	}
	if patches := fake.recordedPatches(); len(patches) != 0 {
		t.Fatalf("non-entitled org must not call GitHub, got %v", patches)
	}
	requireNoNotes(t, h, ticketID)
}

func TestR_GHISSUE_15_OnlyRealTransitionAndLinkedTicketsClose(t *testing.T) {
	h := newReportHarness(t)
	fake, waitForClose := useFakeGitHubForClose(t, h)
	seed, linkedID := linkGitHubIssue(t, h, "acme/app")
	unlinkedID, _, _, _, _ := h.ingestReport(seed.PublicKey, map[string]any{
		"type": "bug", "message": "no github issue here", "platform": "web",
	})

	markTicketFixed(t, h, seed, linkedID)
	markTicketFixed(t, h, seed, linkedID)
	markTicketFixed(t, h, seed, unlinkedID)
	waitForClose()

	if got := len(fake.recordedPatches()); got != 1 {
		t.Fatalf("want exactly 1 PATCH (fixed twice + unlinked ticket), got %d", got)
	}
}
