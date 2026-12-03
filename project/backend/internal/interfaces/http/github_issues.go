package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/closeloop/api/internal/application"
	"github.com/closeloop/api/internal/infrastructure/githubapp"
	"github.com/gin-gonic/gin"
)

type githubIssueCreatorAdapter struct {
	client *githubapp.Client
}

func (a githubIssueCreatorAdapter) CreateIssue(
	ctx context.Context,
	installationID int64,
	owner, repo, title, body string,
) (application.ExternalIssue, error) {
	out, err := a.client.CreateIssue(ctx, githubapp.CreateIssueInput{
		InstallationID: installationID,
		Owner:          owner,
		Repo:           repo,
		Title:          title,
		Body:           body,
	})
	if err != nil {
		return application.ExternalIssue{}, err
	}
	return application.ExternalIssue{
		Number:  out.Number,
		HTMLURL: out.HTMLURL,
	}, nil
}

func (s *Server) createGitHubIssue(c *gin.Context) {
	ticketID := c.Param("id")
	t, err := s.Store.GetTicket(c.Request.Context(), ticketID)
	if err != nil {
		mapErr(c, err)
		return
	}
	if !s.requireProjectAccess(c, t.ProjectID) {
		return
	}
	if err := s.Store.RequireIntegrationUse(c.Request.Context(), t.ProjectID, "github_issues", "github_app"); err != nil {
		s.mapErr(c, err)
		return
	}

	var creator application.GitHubIssueCreator
	if s.GitHubIssueCreator != nil {
		creator = s.GitHubIssueCreator
	} else {
		client, err := s.githubAppClient()
		if err != nil {
			writeErr(c, 503, "NOT_CONFIGURED", "GitHub App is not configured on server")
			return
		}
		creator = githubIssueCreatorAdapter{client: client}
	}

	result, err := s.Store.CreateGitHubIssueForTicket(c.Request.Context(), ticketID, s.Cfg.WebURL, creator)
	if err != nil {
		if errors.Is(err, application.ErrInvalidInput) || errors.Is(err, application.ErrNotFound) {
			mapErr(c, err)
			return
		}
		writeErr(c, 502, "UPSTREAM_ERROR", err.Error())
		return
	}
	status := 201
	if result.Existing {
		status = 200
	}
	c.JSON(status, gin.H{"issue": result.Issue, "existing": result.Existing})
}

type gitHubIssueEvent struct {
	Action      string
	Number      int
	StateReason string
	Repo        string
}

func parseGitHubIssueEvent(body []byte) (gitHubIssueEvent, error) {
	var payload struct {
		Action string `json:"action"`
		Issue  struct {
			Number      int    `json:"number"`
			StateReason string `json:"state_reason"`
		} `json:"issue"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return gitHubIssueEvent{}, err
	}
	return gitHubIssueEvent{
		Action:      payload.Action,
		Number:      payload.Issue.Number,
		StateReason: payload.Issue.StateReason,
		Repo:        payload.Repository.FullName,
	}, nil
}

func gitHubIssueCloseMarksFixed(event gitHubIssueEvent) bool {
	return event.Action == "closed" && !strings.EqualFold(event.StateReason, "not_planned")
}

func (s *Server) handleGitHubIssuesEvent(c *gin.Context, body []byte) {
	event, err := parseGitHubIssueEvent(body)
	if err != nil || !gitHubIssueCloseMarksFixed(event) {
		c.JSON(200, gin.H{"ok": true, "ignored": true})
		return
	}
	ticketID, err := s.Store.FindTicketIDByGitHubIssue(c.Request.Context(), event.Repo, event.Number)
	if err != nil {
		c.JSON(200, gin.H{"ok": true, "ignored": true})
		return
	}
	if err := s.Store.SyncTicketFixedFromExternal(c.Request.Context(), ticketID, "github"); err != nil {
		mapErr(c, err)
		return
	}
	c.JSON(200, gin.H{"ok": true, "ticket_id": ticketID})
}
