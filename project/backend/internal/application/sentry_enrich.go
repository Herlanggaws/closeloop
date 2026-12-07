package application

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/closeloop/api/internal/infrastructure/sentry"
)

const sentryEnrichMaxAttempts = 3

type TicketSentryLink struct {
	ID            string          `json:"id"`
	TicketID      string          `json:"ticket_id"`
	ReportID      *string         `json:"report_id,omitempty"`
	ProjectID     string          `json:"project_id"`
	SentryIssueID string          `json:"sentry_issue_id"`
	SentryShortID string          `json:"sentry_short_id,omitempty"`
	Title         string          `json:"title,omitempty"`
	Culprit       string          `json:"culprit,omitempty"`
	Level         string          `json:"level,omitempty"`
	EventCount    *int64          `json:"event_count,omitempty"`
	UserCount     *int64          `json:"user_count,omitempty"`
	FirstSeen     *time.Time      `json:"first_seen,omitempty"`
	LastSeen      *time.Time      `json:"last_seen,omitempty"`
	FirstRelease  string          `json:"first_release,omitempty"`
	Permalink     string          `json:"permalink,omitempty"`
	Frames        json.RawMessage `json:"frames,omitempty"`
	Breadcrumbs   json.RawMessage `json:"breadcrumbs,omitempty"`
	MatchMethod   string          `json:"match_method"`
	FetchedAt     time.Time       `json:"fetched_at"`
}

type sentryEnrichReport struct {
	ReportID       string
	TicketID       string
	ProjectID      string
	OrgID          string
	CreatedAt      time.Time
	Context        map[string]any
	ExternalUserID string
}

type sentryIntegration struct {
	Org     string
	Project string
	Token   string
	BaseURL string
	Region  string
}

func (s *Store) EnqueueSentryEnrichIfConfigured(ctx context.Context, projectID, reportID string) error {
	cfg, err := s.loadSentryIntegration(ctx, projectID)
	if err != nil || cfg == nil || cfg.Token == "" {
		return nil
	}
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO jobs(kind, payload) VALUES ('sentry_enrich', $1)`,
		mustJSON(map[string]any{"report_id": reportID, "attempt": 1}))
	return err
}

func (s *Store) enqueueSentryEnrichAt(ctx context.Context, reportID string, attempt int, runAt time.Time) error {
	if attempt > sentryEnrichMaxAttempts {
		return nil
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO jobs(kind, payload, run_at) VALUES ('sentry_enrich', $1, $2)`,
		mustJSON(map[string]any{"report_id": reportID, "attempt": attempt}), runAt.UTC())
	return err
}

func sentryEnrichRetryDelay(nextAttempt int) time.Duration {
	switch nextAttempt {
	case 2:
		return time.Minute
	case 3:
		return 5 * time.Minute
	default:
		return 30 * time.Minute
	}
}

func (s *Store) loadSentryIntegration(ctx context.Context, projectID string) (*sentryIntegration, error) {
	raw, err := s.GetIntegrationConfig(ctx, projectID, "sentry")
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	out := &sentryIntegration{
		Org:     strings.TrimSpace(stringFromCfg(cfg, "org")),
		Project: strings.TrimSpace(stringFromCfg(cfg, "project")),
		Token:   strings.TrimSpace(stringFromCfg(cfg, "token")),
		BaseURL: strings.TrimSpace(stringFromCfg(cfg, "base_url")),
		Region:  strings.TrimSpace(stringFromCfg(cfg, "region")),
	}
	if out.BaseURL == "" {
		out.BaseURL = sentry.DefaultBaseURL(out.Region)
	}
	if out.Org == "" {
		return out, nil
	}
	return out, nil
}

func stringFromCfg(cfg map[string]any, key string) string {
	v, _ := cfg[key].(string)
	return v
}

func (s *Store) reportForSentryEnrich(ctx context.Context, reportID string) (sentryEnrichReport, error) {
	var (
		row            sentryEnrichReport
		ctxRaw         json.RawMessage
		externalUserID sql.NullString
	)
	err := s.DB.QueryRowContext(ctx, `
		SELECT r.id, r.ticket_id, t.project_id, p.org_id, r.created_at, r.context, rep.external_user_id
		FROM reports r
		JOIN tickets t ON t.id = r.ticket_id
		JOIN projects p ON p.id = t.project_id
		LEFT JOIN reporters rep ON rep.id = r.reporter_id
		WHERE r.id = $1`, reportID).Scan(
		&row.ReportID, &row.TicketID, &row.ProjectID, &row.OrgID, &row.CreatedAt, &ctxRaw, &externalUserID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return sentryEnrichReport{}, ErrNotFound
	}
	if err != nil {
		return sentryEnrichReport{}, err
	}
	row.Context = map[string]any{}
	if len(ctxRaw) > 0 {
		_ = json.Unmarshal(ctxRaw, &row.Context)
	}
	if externalUserID.Valid {
		row.ExternalUserID = strings.TrimSpace(externalUserID.String)
	}
	return row, nil
}

type SentryClientFactory func(cfg sentry.Config) (*sentry.Client, error)

func defaultSentryFactory(cfg sentry.Config) (*sentry.Client, error) {
	return sentry.New(cfg)
}

func ProcessSentryEnrich(ctx context.Context, store *Store, payload json.RawMessage, factory SentryClientFactory, httpClient *http.Client) error {
	var p struct {
		ReportID string `json:"report_id"`
		Attempt  int    `json:"attempt"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	if p.ReportID == "" {
		return nil
	}
	if p.Attempt <= 0 {
		p.Attempt = 1
	}
	if factory == nil {
		factory = defaultSentryFactory
	}

	report, err := store.reportForSentryEnrich(ctx, p.ReportID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	integ, err := store.loadSentryIntegration(ctx, report.ProjectID)
	if err != nil || integ == nil || integ.Token == "" || integ.Org == "" {
		return nil
	}

	cfg := sentry.Config{BaseURL: integ.BaseURL, Token: integ.Token, HTTP: httpClient}
	client, err := factory(cfg)
	if err != nil {
		return err
	}

	matched, stop, retryAfter, runErr := enrichSentryForReport(ctx, store, client, integ, report)

	if stop {
		return nil
	}
	if runErr != nil {
		if isSentryUnauthorizedOrNotFound(runErr) {
			return nil
		}
	}
	if matched || !shouldScheduleSentryEnrichRetry(runErr) {
		return nil
	}
	if p.Attempt >= sentryEnrichMaxAttempts {
		return nil
	}
	delay := sentryEnrichRetryDelay(p.Attempt + 1)
	if retryAfter > delay {
		delay = retryAfter
	}
	return store.enqueueSentryEnrichAt(ctx, p.ReportID, p.Attempt+1, time.Now().Add(delay))
}

func shouldScheduleSentryEnrichRetry(runErr error) bool {
	if runErr == nil {
		return true
	}
	return isSentryRetryable(runErr)
}

func isSentryUnauthorizedOrNotFound(err error) bool {
	return errors.Is(err, sentry.ErrUnauthorized) || errors.Is(err, sentry.ErrNotFound)
}

func isSentryRetryable(err error) bool {
	if err == nil {
		return false
	}
	var rl *sentry.RateLimitedError
	if errors.As(err, &rl) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	return strings.Contains(err.Error(), "sentry api returned 5")
}

func enrichSentryForReport(
	ctx context.Context,
	store *Store,
	client *sentry.Client,
	integ *sentryIntegration,
	report sentryEnrichReport,
) (matched bool, stop bool, retryAfter time.Duration, err error) {
	eventID := strings.TrimSpace(stringFromCtx(report.Context, "sentry_event_id"))
	if eventID != "" {
		resolved, err := client.ResolveEventID(ctx, integ.Org, eventID)
		if err != nil {
			if isSentryUnauthorizedOrNotFound(err) {
				return false, true, 0, err
			}
			if isSentryRetryable(err) {
				var rl *sentry.RateLimitedError
				if errors.As(err, &rl) {
					return false, false, rl.RetryAfter, err
				}
				return false, false, 0, err
			}
			return false, false, 0, err
		}
		issue, err := client.GetIssue(ctx, integ.Org, resolved.GroupID)
		if err != nil {
			if isSentryUnauthorizedOrNotFound(err) {
				return false, true, 0, err
			}
			if isSentryRetryable(err) {
				return false, false, rateLimitDelay(err), err
			}
			return false, false, 0, err
		}
		ev, err := client.GetEvent(ctx, integ.Org, resolved.ProjectSlug, eventID)
		if err != nil {
			if isSentryUnauthorizedOrNotFound(err) {
				return false, true, 0, err
			}
			if isSentryRetryable(err) {
				return false, false, rateLimitDelay(err), err
			}
			return false, false, 0, err
		}
		if err := store.upsertTicketSentryLink(ctx, report, issue, ev, "event_id"); err != nil {
			return false, false, 0, err
		}
		return true, false, 0, nil
	}

	if report.ExternalUserID == "" {
		return false, false, 0, nil
	}

	start := report.CreatedAt.Add(-10 * time.Minute)
	end := report.CreatedAt.Add(2 * time.Minute)
	summaries, err := client.SearchIssuesByUser(ctx, integ.Org, integ.Project, report.ExternalUserID, start, end)
	if err != nil {
		if isSentryUnauthorizedOrNotFound(err) {
			return false, true, 0, err
		}
		if isSentryRetryable(err) {
			return false, false, rateLimitDelay(err), err
		}
		return false, false, 0, err
	}
	if len(summaries) == 0 {
		return false, false, 0, nil
	}

	for _, sum := range summaries {
		issue, err := client.GetIssue(ctx, integ.Org, sum.ID)
		if err != nil {
			if isSentryUnauthorizedOrNotFound(err) {
				return false, true, 0, err
			}
			if isSentryRetryable(err) {
				return false, false, rateLimitDelay(err), err
			}
			return false, false, 0, err
		}
		ev, err := client.GetLatestEvent(ctx, integ.Org, sum.ID)
		if err != nil {
			if isSentryUnauthorizedOrNotFound(err) {
				return false, true, 0, err
			}
			if isSentryRetryable(err) {
				return false, false, rateLimitDelay(err), err
			}
			return false, false, 0, err
		}
		if err := store.upsertTicketSentryLink(ctx, report, issue, ev, "user_time"); err != nil {
			return false, false, 0, err
		}
		matched = true
	}
	return matched, false, 0, nil
}

func rateLimitDelay(err error) time.Duration {
	var rl *sentry.RateLimitedError
	if errors.As(err, &rl) {
		return rl.RetryAfter
	}
	return 0
}

func stringFromCtx(ctx map[string]any, key string) string {
	v, ok := ctx[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

func parseSentryIssueCount(raw string) *int64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}

func (s *Store) upsertTicketSentryLink(
	ctx context.Context,
	report sentryEnrichReport,
	issue sentry.Issue,
	ev sentry.EventContext,
	matchMethod string,
) error {
	frames, _ := json.Marshal(ev.Frames)
	if len(frames) == 0 {
		frames = json.RawMessage(`[]`)
	}
	crumbs, _ := json.Marshal(ev.Breadcrumbs)
	if len(crumbs) == 0 {
		crumbs = json.RawMessage(`[]`)
	}
	eventCount := parseSentryIssueCount(issue.Count)
	uc := int64(issue.UserCount)
	userCount := &uc
	firstRelease := ""
	if issue.FirstRelease != nil {
		firstRelease = issue.FirstRelease.Version
	}
	var firstSeen, lastSeen *time.Time
	if !issue.FirstSeen.IsZero() {
		t := issue.FirstSeen
		firstSeen = &t
	}
	if !issue.LastSeen.IsZero() {
		t := issue.LastSeen
		lastSeen = &t
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO ticket_sentry_links(
			ticket_id, report_id, project_id, sentry_issue_id, sentry_short_id,
			title, culprit, level, event_count, user_count,
			first_seen, last_seen, first_release, permalink,
			frames, breadcrumbs, match_method, fetched_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,now())
		ON CONFLICT (ticket_id, sentry_issue_id) DO UPDATE SET
			report_id = EXCLUDED.report_id,
			sentry_short_id = EXCLUDED.sentry_short_id,
			title = EXCLUDED.title,
			culprit = EXCLUDED.culprit,
			level = EXCLUDED.level,
			event_count = EXCLUDED.event_count,
			user_count = EXCLUDED.user_count,
			first_seen = EXCLUDED.first_seen,
			last_seen = EXCLUDED.last_seen,
			first_release = EXCLUDED.first_release,
			permalink = EXCLUDED.permalink,
			frames = EXCLUDED.frames,
			breadcrumbs = EXCLUDED.breadcrumbs,
			match_method = EXCLUDED.match_method,
			fetched_at = now()`,
		report.TicketID, report.ReportID, report.ProjectID, issue.ID, issue.ShortID,
		issue.Title, issue.Culprit, issue.Level, eventCount, userCount,
		firstSeen, lastSeen, nullStr(firstRelease), issue.Permalink,
		frames, crumbs, matchMethod,
	)
	return err
}

func (s *Store) ListTicketSentryLinks(ctx context.Context, ticketID string) ([]TicketSentryLink, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, ticket_id, report_id, project_id, sentry_issue_id, sentry_short_id,
			title, culprit, level, event_count, user_count,
			first_seen, last_seen, first_release, permalink,
			frames, breadcrumbs, match_method, fetched_at
		FROM ticket_sentry_links
		WHERE ticket_id = $1
		ORDER BY fetched_at DESC`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TicketSentryLink
	for rows.Next() {
		var link TicketSentryLink
		var reportID sql.NullString
		var shortID, title, culprit, level, firstRelease, permalink sql.NullString
		var eventCount, userCount sql.NullInt64
		var firstSeen, lastSeen sql.NullTime
		var framesRaw, crumbsRaw []byte
		if err := rows.Scan(
			&link.ID, &link.TicketID, &reportID, &link.ProjectID, &link.SentryIssueID, &shortID,
			&title, &culprit, &level, &eventCount, &userCount,
			&firstSeen, &lastSeen, &firstRelease, &permalink,
			&framesRaw, &crumbsRaw, &link.MatchMethod, &link.FetchedAt,
		); err != nil {
			return nil, err
		}
		if reportID.Valid {
			link.ReportID = &reportID.String
		}
		link.SentryShortID = shortID.String
		link.Title = title.String
		link.Culprit = culprit.String
		link.Level = level.String
		if eventCount.Valid {
			link.EventCount = &eventCount.Int64
		}
		if userCount.Valid {
			link.UserCount = &userCount.Int64
		}
		if firstSeen.Valid {
			t := firstSeen.Time
			link.FirstSeen = &t
		}
		if lastSeen.Valid {
			t := lastSeen.Time
			link.LastSeen = &t
		}
		link.FirstRelease = firstRelease.String
		link.Permalink = permalink.String
		if len(framesRaw) > 0 {
			link.Frames = json.RawMessage(framesRaw)
		} else {
			link.Frames = json.RawMessage(`[]`)
		}
		if len(crumbsRaw) > 0 {
			link.Breadcrumbs = json.RawMessage(crumbsRaw)
		} else {
			link.Breadcrumbs = json.RawMessage(`[]`)
		}
		out = append(out, link)
	}
	if out == nil {
		out = []TicketSentryLink{}
	}
	return out, rows.Err()
}

func (s *Store) CountOtherTicketsForSentryIssue(ctx context.Context, projectID, sentryIssueID, excludeTicketID string) (int, error) {
	counts, err := s.CountOtherTicketsForSentryIssuesOnTicket(ctx, projectID, excludeTicketID, []string{sentryIssueID})
	if err != nil {
		return 0, err
	}
	return counts[sentryIssueID], nil
}

// OtherTicketIDsForSentryIssuesOnTicket lists distinct other ticket IDs per Sentry issue in one query.
func (s *Store) OtherTicketIDsForSentryIssuesOnTicket(
	ctx context.Context, projectID, excludeTicketID string, sentryIssueIDs []string,
) (map[string][]string, error) {
	out := make(map[string][]string)
	if len(sentryIssueIDs) == 0 {
		return out, nil
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT sentry_issue_id, array_agg(DISTINCT ticket_id::text ORDER BY ticket_id::text)
		FROM ticket_sentry_links
		WHERE project_id = $1 AND sentry_issue_id = ANY($2::text[]) AND ticket_id <> $3
		GROUP BY sentry_issue_id`, projectID, asArray(sentryIssueIDs), excludeTicketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var issueID string
		var idArr StringArray
		if err := rows.Scan(&issueID, &idArr); err != nil {
			return nil, err
		}
		out[issueID] = []string(idArr)
	}
	return out, rows.Err()
}

// CountOtherTicketsForSentryIssuesOnTicket returns distinct other-ticket counts per issue ID in one query.
func (s *Store) CountOtherTicketsForSentryIssuesOnTicket(
	ctx context.Context, projectID, excludeTicketID string, sentryIssueIDs []string,
) (map[string]int, error) {
	out := make(map[string]int)
	if len(sentryIssueIDs) == 0 {
		return out, nil
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT sentry_issue_id, COUNT(DISTINCT ticket_id)
		FROM ticket_sentry_links
		WHERE project_id = $1 AND sentry_issue_id = ANY($2::text[]) AND ticket_id <> $3
		GROUP BY sentry_issue_id`, projectID, asArray(sentryIssueIDs), excludeTicketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var issueID string
		var n int
		if err := rows.Scan(&issueID, &n); err != nil {
			return nil, err
		}
		out[issueID] = n
	}
	return out, rows.Err()
}

func (s *Store) MaxSentryUserCountsForTickets(ctx context.Context, projectID string, ticketIDs []string) (map[string]int64, error) {
	out := make(map[string]int64)
	if len(ticketIDs) == 0 {
		return out, nil
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT ticket_id, MAX(user_count)
		FROM ticket_sentry_links
		WHERE project_id = $1 AND ticket_id = ANY($2::uuid[]) AND user_count IS NOT NULL
		GROUP BY ticket_id`, projectID, asArray(ticketIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ticketID string
		var maxUsers int64
		if err := rows.Scan(&ticketID, &maxUsers); err != nil {
			return nil, err
		}
		out[ticketID] = maxUsers
	}
	return out, rows.Err()
}

func (s *Store) RefreshStaleSentryLinks(ctx context.Context, ticketID string) error {
	t, err := s.GetTicket(ctx, ticketID)
	if err != nil {
		return err
	}
	integ, err := s.loadSentryIntegration(ctx, t.ProjectID)
	if err != nil || integ == nil || integ.Token == "" || integ.Org == "" {
		return nil
	}
	client, err := sentry.New(sentry.Config{
		BaseURL: integ.BaseURL,
		Token:   integ.Token,
	})
	if err != nil {
		return err
	}
	cutoff := time.Now().Add(-time.Hour)
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, sentry_issue_id
		FROM ticket_sentry_links
		WHERE ticket_id = $1 AND fetched_at < $2`, ticketID, cutoff)
	if err != nil {
		return err
	}
	defer rows.Close()
	type stale struct {
		id      string
		issueID string
	}
	var staleLinks []stale
	for rows.Next() {
		var item stale
		if err := rows.Scan(&item.id, &item.issueID); err != nil {
			return err
		}
		staleLinks = append(staleLinks, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, item := range staleLinks {
		issue, err := client.GetIssue(ctx, integ.Org, item.issueID)
		if errors.Is(err, sentry.ErrUnauthorized) {
			return nil
		}
		if errors.Is(err, sentry.ErrNotFound) || err != nil {
			continue
		}
		eventCount := parseSentryIssueCount(issue.Count)
		uc := int64(issue.UserCount)
		userCount := &uc
		_, err = s.DB.ExecContext(ctx, `
			UPDATE ticket_sentry_links
			SET event_count = $2, user_count = $3, fetched_at = now()
			WHERE id = $1`, item.id, eventCount, userCount)
		if err != nil {
			return err
		}
	}
	return nil
}
