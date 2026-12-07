package httpapi

import (
	"context"

	"github.com/closeloop/api/internal/application"
)

func ticketSentryPayload(
	ctx context.Context,
	store *application.Store,
	ticket application.Ticket,
	reports []application.Report,
) []map[string]any {
	refreshCtx, cancel := context.WithTimeout(ctx, mcpSentryRefreshTimeout)
	_ = store.RefreshStaleSentryLinks(refreshCtx, ticket.ID)
	cancel()

	links, err := store.ListTicketSentryLinks(ctx, ticket.ID)
	if err != nil {
		return []map[string]any{}
	}
	out := buildMCPSentryPayload(ctx, store, ticket, reports, links)
	if len(out) == 0 {
		return out
	}

	issueIDs := make([]string, len(links))
	for i, link := range links {
		issueIDs[i] = link.SentryIssueID
	}
	idsByIssue, idsErr := store.OtherTicketIDsForSentryIssuesOnTicket(ctx, ticket.ProjectID, ticket.ID, issueIDs)
	for i, item := range out {
		if idsErr != nil {
			continue
		}
		if ids := idsByIssue[links[i].SentryIssueID]; len(ids) > 0 {
			item["other_ticket_ids"] = ids
		}
	}
	return out
}
