package application

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const githubIssueCreatedKind = "github_issue_created"

// githubIssueCreateTimeout bounds the GitHub calls (token + create issue) for
// one "Create issue" click, so the API answers before nginx gives up at 60s.
const githubIssueCreateTimeout = 45 * time.Second

type ExternalIssue struct {
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	Repo    string `json:"repo"`
}

type GitHubIssueCreator interface {
	CreateIssue(ctx context.Context, installationID int64, owner, repo, title, body string) (ExternalIssue, error)
}

type GitHubIssueResult struct {
	Issue    ExternalIssue `json:"issue"`
	Existing bool          `json:"existing"`
}

func (s *Store) ExistingGitHubIssue(ctx context.Context, ticketID string) (ExternalIssue, bool, error) {
	events, err := s.ListTicketEvents(ctx, ticketID)
	if err != nil {
		return ExternalIssue{}, false, err
	}
	for _, ev := range slices.Backward(events) {
		if ev.Kind != githubIssueCreatedKind {
			continue
		}
		var payload struct {
			Number  int    `json:"number"`
			HTMLURL string `json:"html_url"`
			Repo    string `json:"repo"`
		}
		if err := json.Unmarshal(ev.Payload, &payload); err != nil {
			continue
		}
		if payload.HTMLURL == "" || payload.Number == 0 {
			continue
		}
		return ExternalIssue{
			Number:  payload.Number,
			HTMLURL: payload.HTMLURL,
			Repo:    payload.Repo,
		}, true, nil
	}
	return ExternalIssue{}, false, nil
}

// FindTicketIDByGitHubIssue resolves the ticket linked to a GitHub issue.
// Issue numbers repeat across repositories, so the match is repo plus number.
func (s *Store) FindTicketIDByGitHubIssue(ctx context.Context, repo string, number int) (string, error) {
	repo = strings.TrimSpace(repo)
	if repo == "" || number <= 0 {
		return "", ErrNotFound
	}
	var ticketID string
	err := s.DB.QueryRowContext(ctx, `
		SELECT ticket_id FROM ticket_events
		WHERE kind = $1
		  AND payload->>'repo' = $2
		  AND payload->>'number' = $3
		ORDER BY created_at DESC
		LIMIT 1`, githubIssueCreatedKind, repo, strconv.Itoa(number)).Scan(&ticketID)
	if err != nil {
		return "", ErrNotFound
	}
	return ticketID, nil
}

func (s *Store) CreateGitHubIssueForTicket(
	ctx context.Context,
	ticketID, webURL string,
	creator GitHubIssueCreator,
) (GitHubIssueResult, error) {
	if creator == nil {
		return GitHubIssueResult{}, fmt.Errorf("%w: GitHub Issues creator not configured", ErrInvalidInput)
	}
	ticket, err := s.GetTicket(ctx, ticketID)
	if err != nil {
		return GitHubIssueResult{}, err
	}

	// One create per ticket at a time. Without this, a second click while the
	// first request is still talking to GitHub misses the not-yet-saved event
	// and opens a duplicate issue (seen on prod 2026-12-07, #100 and #101).
	// The browser going away must not stop us either: once GitHub has the issue
	// we have to save the link, or the next click makes a duplicate. So the
	// transaction runs on a context that ignores client cancel, capped below
	// nginx's 60s proxy_read_timeout.
	work, cancel := context.WithTimeout(context.WithoutCancel(ctx), githubIssueCreateTimeout)
	defer cancel()
	tx, err := s.DB.BeginTx(work, nil)
	if err != nil {
		return GitHubIssueResult{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(work,
		`SELECT pg_advisory_xact_lock(hashtextextended('github_issue:' || $1::text, 0))`, ticketID); err != nil {
		return GitHubIssueResult{}, err
	}

	if existing, ok, err := s.ExistingGitHubIssue(ctx, ticketID); err != nil {
		return GitHubIssueResult{}, err
	} else if ok {
		return GitHubIssueResult{Issue: existing, Existing: true}, nil
	}

	raw, err := s.GetIntegrationConfig(ctx, ticket.ProjectID, "github_app")
	if err != nil {
		return GitHubIssueResult{}, fmt.Errorf("%w: connect GitHub App first", ErrInvalidInput)
	}
	ghCfg, err := ParseGitHubAppConfig(raw)
	// R5 / US-59: issues go to the ticket's repo; the old single repo is the fallback.
	if err == nil && ticket.RepoFullName != "" {
		ghCfg.RepoFullName = ticket.RepoFullName
		if r, rerr := s.ProjectRepoByFullName(ctx, ticket.ProjectID, ticket.RepoFullName); rerr == nil && r.InstallationID != 0 {
			ghCfg.InstallationID = r.InstallationID
		}
	} else if err == nil {
		// No repo on the ticket yet: use the project's fallback repo when there is one.
		if repos, rerr := s.ListProjectRepos(ctx, ticket.ProjectID); rerr == nil {
			for _, r := range repos {
				if r.IsFallback {
					ghCfg.RepoFullName = r.FullName
					if r.InstallationID != 0 {
						ghCfg.InstallationID = r.InstallationID
					}
					break
				}
			}
		}
	}
	if err != nil || ghCfg.InstallationID == 0 || strings.TrimSpace(ghCfg.RepoFullName) == "" {
		return GitHubIssueResult{}, fmt.Errorf("%w: add a repository in Integrations, or pick a repo for this ticket", ErrInvalidInput)
	}
	parts := strings.SplitN(ghCfg.RepoFullName, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return GitHubIssueResult{}, fmt.Errorf("%w: invalid GitHub App repository", ErrInvalidInput)
	}
	owner, repo := parts[0], parts[1]

	message := ticket.Title
	if reports, err := s.TicketReports(ctx, ticketID); err == nil && len(reports) > 0 {
		if msg := strings.TrimSpace(reports[0].Message); msg != "" {
			message = msg
		}
	}
	ticketURL := strings.TrimRight(webURL, "/") + "/app/tickets/" + ticket.ID
	body := fmt.Sprintf(`## %s

%s

---
Created from Saidloop ticket [%s](%s).
`, ticket.Title, message, ticket.ID, ticketURL)

	issue, err := creator.CreateIssue(work, ghCfg.InstallationID, owner, repo, ticket.Title, body)
	if err != nil {
		return GitHubIssueResult{}, err
	}
	issue.Repo = ghCfg.RepoFullName

	if _, err := tx.ExecContext(work, `
		INSERT INTO ticket_events(ticket_id, actor, kind, payload)
		VALUES ($1,'user',$2,$3)`,
		ticketID, githubIssueCreatedKind, mustJSON(map[string]any{
			"number":   issue.Number,
			"html_url": issue.HTMLURL,
			"repo":     issue.Repo,
		})); err != nil {
		return GitHubIssueResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return GitHubIssueResult{}, err
	}
	return GitHubIssueResult{Issue: issue, Existing: false}, nil
}
