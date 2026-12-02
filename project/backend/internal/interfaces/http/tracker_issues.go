package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/closeloop/api/internal/application"
	"github.com/closeloop/api/internal/infrastructure/jira"
	"github.com/closeloop/api/internal/infrastructure/linear"
	"github.com/gin-gonic/gin"
)

type linearCreatorAdapter struct {
	client *linear.Client
}

func (a linearCreatorAdapter) CreateLinearIssue(
	ctx context.Context, apiKey, teamID, title, body string,
) (application.TrackerIssue, error) {
	out, err := a.client.CreateIssue(ctx, linear.CreateIssueInput{
		APIKey: apiKey, TeamID: teamID, Title: title, Body: body,
	})
	if err != nil {
		return application.TrackerIssue{}, err
	}
	return application.TrackerIssue{ID: out.ID, Key: out.Identifier, URL: out.URL, Provider: "linear"}, nil
}

type jiraCreatorAdapter struct {
	client *jira.Client
}

func (a jiraCreatorAdapter) CreateJiraIssue(
	ctx context.Context, email, apiToken, site, projectKey, title, body string,
) (application.TrackerIssue, error) {
	out, err := a.client.CreateIssue(ctx, jira.CreateIssueInput{
		Email: email, APIToken: apiToken, Site: site, ProjectKey: projectKey, Title: title, Body: body,
	})
	if err != nil {
		return application.TrackerIssue{}, err
	}
	return application.TrackerIssue{ID: out.ID, Key: out.Key, URL: out.URL, Provider: "jira"}, nil
}

func (s *Server) createLinearIssue(c *gin.Context) {
	s.createTrackerIssue(c, "linear")
}

func (s *Server) createJiraIssue(c *gin.Context) {
	s.createTrackerIssue(c, "jira")
}

func (s *Server) createTrackerIssue(c *gin.Context, provider string) {
	ticketID := c.Param("id")
	t, err := s.Store.GetTicket(c.Request.Context(), ticketID)
	if err != nil {
		mapErr(c, err)
		return
	}
	if !s.requireTicketWrite(c, t.ProjectID) {
		return
	}
	if err := s.Store.RequireIntegrationUse(c.Request.Context(), t.ProjectID, provider, provider); err != nil {
		s.mapErr(c, err)
		return
	}

	var result application.TrackerIssueResult
	switch provider {
	case "linear":
		result, err = s.Store.CreateLinearIssueForTicket(
			c.Request.Context(), ticketID, s.Cfg.WebURL, linearCreatorAdapter{client: linear.NewClient()},
		)
	case "jira":
		result, err = s.Store.CreateJiraIssueForTicket(
			c.Request.Context(), ticketID, s.Cfg.WebURL, jiraCreatorAdapter{client: jira.NewClient()},
		)
	default:
		writeErr(c, 400, "INVALID_INPUT", "unknown provider")
		return
	}
	if err != nil {
		if errors.Is(err, application.ErrInvalidInput) || errors.Is(err, application.ErrNotFound) {
			mapErr(c, err)
			return
		}
		writeErr(c, 502, "UPSTREAM_ERROR", err.Error())
		return
	}
	if org, _, err := s.Store.PrimaryOrg(c.Request.Context(), c.GetString("userID")); err == nil {
		s.writeAudit(c, org.ID, "", provider+".issue_created", ticketID, map[string]any{
			"url": result.Issue.URL, "key": result.Issue.Key,
		})
	}
	status := 201
	if result.Existing {
		status = 200
	}
	c.JSON(status, gin.H{"issue": result.Issue, "existing": result.Existing})
}

// trackerWebhookMaxAge bounds how old a signed Linear delivery may be, so a captured
// request cannot be replayed later.
const trackerWebhookMaxAge = 5 * time.Minute

// jiraNotFixedResolutions are Jira resolutions that close an issue without fixing it.
var jiraNotFixedResolutions = map[string]bool{
	"won't do": true, "won't fix": true, "wont do": true, "wont fix": true,
	"duplicate": true, "cannot reproduce": true, "declined": true, "incomplete": true,
}

func validHexHMAC(secret string, body []byte, sig string) bool {
	want, err := hex.DecodeString(strings.TrimSpace(sig))
	if err != nil || len(want) == 0 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(mac.Sum(nil), want)
}

// syncSignedTrackerClose marks fixed every linked ticket whose project webhook secret
// verifies the delivery. It answers 401 when tickets match but no secret verifies.
func (s *Server) syncSignedTrackerClose(
	c *gin.Context, provider, kind string, verify func(secret string) bool, externalIDs ...string,
) {
	ctx := c.Request.Context()
	candidates, err := s.Store.FindTicketsByExternalIssue(ctx, kind, externalIDs...)
	if err != nil {
		mapErr(c, err)
		return
	}
	if len(candidates) == 0 {
		c.JSON(200, gin.H{"ok": true, "ignored": true})
		return
	}
	var synced []string
	for _, t := range candidates {
		secret := s.Store.TrackerWebhookSecret(ctx, t.ProjectID, provider)
		if secret == "" || !verify(secret) {
			continue
		}
		if err := s.Store.SyncTicketFixedFromExternal(ctx, t.TicketID, provider); err != nil {
			mapErr(c, err)
			return
		}
		synced = append(synced, t.TicketID)
	}
	if len(synced) == 0 {
		writeErr(c, 401, "INVALID_SIGNATURE", "webhook signature does not match a connected project")
		return
	}
	c.JSON(200, gin.H{"ok": true, "ticket_id": synced[0], "ticket_ids": synced})
}

func (s *Server) linearWebhook(c *gin.Context) {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad body")
		return
	}
	var payload struct {
		Action           string `json:"action"`
		Type             string `json:"type"`
		WebhookTimestamp int64  `json:"webhookTimestamp"`
		Data             struct {
			ID    string `json:"id"`
			State struct {
				Type string `json:"type"`
				Name string `json:"name"`
			} `json:"state"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad json")
		return
	}
	// Only a completed state means fixed. Canceled issues were dropped, not fixed.
	completed := strings.EqualFold(payload.Data.State.Type, "completed")
	if !completed || payload.Data.ID == "" {
		c.JSON(200, gin.H{"ok": true, "ignored": true})
		return
	}
	sentAt := time.UnixMilli(payload.WebhookTimestamp)
	if payload.WebhookTimestamp <= 0 || time.Since(sentAt).Abs() > trackerWebhookMaxAge {
		writeErr(c, 401, "INVALID_SIGNATURE", "webhook timestamp missing or too old")
		return
	}
	sig := c.GetHeader("Linear-Signature")
	s.syncSignedTrackerClose(c, "linear", application.LinearIssueCreatedKind, func(secret string) bool {
		return validHexHMAC(secret, raw, sig)
	}, payload.Data.ID)
}

func (s *Server) jiraWebhook(c *gin.Context) {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad body")
		return
	}
	var payload struct {
		WebhookEvent string `json:"webhookEvent"`
		Issue        struct {
			ID     string `json:"id"`
			Key    string `json:"key"`
			Fields struct {
				Resolution *struct {
					Name string `json:"name"`
				} `json:"resolution"`
			} `json:"fields"`
		} `json:"issue"`
		Changelog struct {
			Items []struct {
				Field    string `json:"field"`
				ToString string `json:"toString"`
			} `json:"items"`
		} `json:"changelog"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		writeErr(c, 400, "INVALID_INPUT", "bad json")
		return
	}
	closed := false
	for _, item := range payload.Changelog.Items {
		if !strings.EqualFold(item.Field, "status") {
			continue
		}
		to := strings.ToLower(strings.TrimSpace(item.ToString))
		if to == "done" || to == "closed" || to == "resolved" || to == "complete" || to == "completed" {
			closed = true
			break
		}
	}
	if res := payload.Issue.Fields.Resolution; res != nil &&
		jiraNotFixedResolutions[strings.ToLower(strings.TrimSpace(res.Name))] {
		closed = false
	}
	if !closed || (payload.Issue.Key == "" && payload.Issue.ID == "") {
		c.JSON(200, gin.H{"ok": true, "ignored": true})
		return
	}
	// Jira Cloud sends X-Hub-Signature: sha256=<hex HMAC of the body> when the
	// webhook has a secret.
	sig := strings.TrimPrefix(strings.TrimSpace(c.GetHeader("X-Hub-Signature")), "sha256=")
	s.syncSignedTrackerClose(c, "jira", application.JiraIssueCreatedKind, func(secret string) bool {
		return validHexHMAC(secret, raw, sig)
	}, payload.Issue.Key, payload.Issue.ID)
}
