package application

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/closeloop/api/internal/infrastructure/githubapp"
)

// githubIssueCloseTimeout bounds one best-effort close so a slow GitHub never
// leaves a goroutine hanging after the status change already succeeded.
const githubIssueCloseTimeout = 30 * time.Second

const githubIssueCloseActor = "system"

// GitHubIssueCloser closes a GitHub issue as completed. closed is false when
// GitHub reports the issue was already closed, which is a no-op, not an error.
type GitHubIssueCloser interface {
	CloseIssueCompleted(ctx context.Context, installationID int64, owner, repo string, number int) (closed bool, err error)
}

// GitHubAppIssueCloser closes issues through the GitHub App installation token.
type GitHubAppIssueCloser struct {
	Client *githubapp.Client
}

func (c GitHubAppIssueCloser) CloseIssueCompleted(ctx context.Context, installationID int64, owner, repo string, number int) (bool, error) {
	return c.Client.CloseIssueCompleted(ctx, githubapp.CloseIssueInput{
		InstallationID: installationID,
		Owner:          owner,
		Repo:           repo,
		Number:         number,
	})
}

type githubIssueCloseTarget struct {
	installationID int64
	owner          string
	repo           string
	number         int
}

// startGitHubIssueClose runs the close after the status change has been saved.
// Only the transition into fixed reaches here, and never from the GitHub
// webhook (see syncTicketFixed), so closing cannot echo back into a loop.
func (s *Store) startGitHubIssueClose(ticket Ticket) {
	if s.GitHubIssueCloser == nil {
		return
	}
	run := s.BackgroundRunner
	if run == nil {
		run = func(task func()) { go task() }
	}
	run(func() {
		ctx, cancel := context.WithTimeout(context.Background(), githubIssueCloseTimeout)
		defer cancel()
		s.closeLinkedGitHubIssue(ctx, ticket)
	})
}

func (s *Store) closeLinkedGitHubIssue(ctx context.Context, ticket Ticket) {
	issue, linked, err := s.ExistingGitHubIssue(ctx, ticket.ID)
	if err != nil {
		slog.Error("github issue close: read linked issue", "ticket_id", ticket.ID, "err", err)
		return
	}
	if !linked {
		return
	}
	if err := s.RequireIntegrationUse(ctx, ticket.ProjectID, "github_issues", "github_app"); err != nil {
		return
	}
	target, ok := s.githubIssueCloseTarget(ctx, ticket.ProjectID, issue)
	if !ok {
		return
	}

	closed, err := s.GitHubIssueCloser.CloseIssueCompleted(ctx, target.installationID, target.owner, target.repo, target.number)
	if err != nil {
		slog.Warn("github issue close failed", "ticket_id", ticket.ID, "issue", issue.Number, "err", err)
		s.addGitHubIssueCloseNote(ctx, ticket.ID, fmt.Sprintf("Could not close GitHub issue #%d", issue.Number))
		return
	}
	if closed {
		s.addGitHubIssueCloseNote(ctx, ticket.ID, fmt.Sprintf("GitHub issue #%d closed", issue.Number))
	}
}

func (s *Store) addGitHubIssueCloseNote(ctx context.Context, ticketID, body string) {
	if err := s.AddNote(ctx, ticketID, githubIssueCloseActor, body); err != nil {
		slog.Warn("github issue close: save note", "ticket_id", ticketID, "err", err)
	}
}

// githubIssueCloseTarget resolves the installation and owner/repo for the linked
// issue. The repo stored on the issue event wins; the installation comes from the
// project's connected repo, falling back to the GitHub App integration.
func (s *Store) githubIssueCloseTarget(ctx context.Context, projectID string, issue ExternalIssue) (githubIssueCloseTarget, bool) {
	owner, repo, found := strings.Cut(strings.TrimSpace(issue.Repo), "/")
	if !found || owner == "" || repo == "" || issue.Number <= 0 {
		return githubIssueCloseTarget{}, false
	}
	raw, err := s.GetIntegrationConfig(ctx, projectID, "github_app")
	if err != nil {
		return githubIssueCloseTarget{}, false
	}
	cfg, err := ParseGitHubAppConfig(raw)
	if err != nil {
		return githubIssueCloseTarget{}, false
	}
	installationID := cfg.InstallationID
	if projectRepo, err := s.ProjectRepoByFullName(ctx, projectID, issue.Repo); err == nil && projectRepo.InstallationID != 0 {
		installationID = projectRepo.InstallationID
	}
	if installationID == 0 {
		return githubIssueCloseTarget{}, false
	}
	return githubIssueCloseTarget{installationID: installationID, owner: owner, repo: repo, number: issue.Number}, true
}
