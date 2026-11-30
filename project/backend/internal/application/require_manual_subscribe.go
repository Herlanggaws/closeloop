package application

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/closeloop/api/internal/infrastructure/email"
)

const subscribeGrace = 7 * 24 * time.Hour

// ManualUnpaidOrg is an Indie/Studio workspace with no live subscription.
type ManualUnpaidOrg struct {
	OrgID      string
	Name       string
	Plan       string
	CreatedAt  time.Time
	OwnerEmail string
	OwnerName  string
	Deadline   *time.Time
}

type RequireManualSubscribe struct {
	Store     *Store
	Mail      MailSender
	WebURL    string
	ExemptIDs map[string]bool
	Notify    bool
	Enforce   bool
	Now       func() time.Time
	Printf    func(format string, args ...any)
}

type RequireManualSubscribeResult struct {
	Listed   int
	Notified int
	Skipped  int // already had a deadline, or no owner email, on --notify
	Enforced int
}

func (r RequireManualSubscribe) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now().UTC()
}

func (r RequireManualSubscribe) logf(format string, args ...any) {
	if r.Printf != nil {
		r.Printf(format, args...)
	}
}

func (r RequireManualSubscribe) isExempt(orgID string) bool {
	return r.ExemptIDs != nil && r.ExemptIDs[orgID]
}

func ExemptSet(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			out[id] = true
		}
	}
	return out
}

func (r RequireManualSubscribe) pricingURL(plan string) string {
	base := strings.TrimRight(strings.TrimSpace(r.WebURL), "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	if strings.EqualFold(strings.TrimSpace(plan), "indie") {
		return base + "/pricing?code=" + email.EarlyAccessPromoCode
	}
	return base + "/pricing"
}

func (r RequireManualSubscribe) subscribeMail(org ManualUnpaidOrg, deadline time.Time) email.SubscribeRequiredMail {
	mail := email.SubscribeRequiredMail{
		To:           org.OwnerEmail,
		GreetingName: email.GreetingFromEmail(org.OwnerEmail),
		OrgName:      org.Name,
		Plan:         org.Plan,
		Deadline:     deadline,
		PricingURL:   r.pricingURL(org.Plan),
	}
	if strings.EqualFold(strings.TrimSpace(org.Plan), "indie") {
		mail.PromoCode = email.EarlyAccessPromoCode
	}
	return mail
}

// ListManualUnpaidOrgs returns Indie/Studio orgs without an entitled subscription.
func (s *Store) ListManualUnpaidOrgs(ctx context.Context) ([]ManualUnpaidOrg, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT o.id, o.name, o.plan, o.created_at, o.subscribe_deadline_at,
			COALESCE(u.email, ''), COALESCE(u.name, '')
		FROM organizations o
		LEFT JOIN LATERAL (
			SELECT u.email, u.name
			FROM memberships m
			JOIN users u ON u.id = m.user_id
			WHERE m.org_id = o.id AND m.role = 'owner'
			ORDER BY u.created_at, u.id
			LIMIT 1
		) u ON true
		WHERE o.plan IN ('indie', 'studio')
		  AND NOT EXISTS (
			SELECT 1 FROM billing_subscriptions bs
			WHERE bs.org_id = o.id AND `+entitledSQL+`
		  )
		ORDER BY o.created_at ASC, o.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ManualUnpaidOrg
	for rows.Next() {
		var row ManualUnpaidOrg
		var deadline sql.NullTime
		if err := rows.Scan(&row.OrgID, &row.Name, &row.Plan, &row.CreatedAt, &deadline,
			&row.OwnerEmail, &row.OwnerName); err != nil {
			return nil, err
		}
		if deadline.Valid {
			t := deadline.Time.UTC()
			row.Deadline = &t
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (s *Store) SetSubscribeDeadline(ctx context.Context, orgID string, deadline time.Time) error {
	res, err := s.DB.ExecContext(ctx, `
		UPDATE organizations
		SET subscribe_deadline_at = $2
		WHERE id = $1 AND subscribe_deadline_at IS NULL`, orgID, deadline.UTC())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ClearSubscribeDeadline(ctx context.Context, orgID string) error {
	_, err := s.DB.ExecContext(ctx, `
		UPDATE organizations SET subscribe_deadline_at = NULL WHERE id = $1`, orgID)
	return err
}

// Run lists unpaid manual orgs; with Notify/Enforce it writes and emails.
func (r RequireManualSubscribe) Run(ctx context.Context) (RequireManualSubscribeResult, error) {
	all, err := r.Store.ListManualUnpaidOrgs(ctx)
	if err != nil {
		return RequireManualSubscribeResult{}, err
	}
	var candidates []ManualUnpaidOrg
	for _, org := range all {
		if r.isExempt(org.OrgID) {
			continue
		}
		candidates = append(candidates, org)
	}
	result := RequireManualSubscribeResult{Listed: len(candidates)}

	if !r.Notify && !r.Enforce {
		for _, org := range candidates {
			deadline := "-"
			if org.Deadline != nil {
				deadline = org.Deadline.Format(time.RFC3339)
			}
			r.logf("org=%s name=%q plan=%s created=%s owner=%s deadline=%s\n",
				org.OrgID, org.Name, org.Plan, org.CreatedAt.UTC().Format(time.RFC3339),
				org.OwnerEmail, deadline)
		}
		r.logf("dry-run: %d unpaid manual org(s) (pass --notify and/or --enforce to act)\n", len(candidates))
		return result, nil
	}

	now := r.now()
	if r.Notify {
		if r.Mail == nil {
			return result, fmt.Errorf("mailer is not configured")
		}
		for _, org := range candidates {
			if org.Deadline != nil {
				result.Skipped++
				r.logf("skip notify (deadline set): %s\n", org.OrgID)
				continue
			}
			if org.OwnerEmail == "" {
				result.Skipped++
				r.logf("skip notify (no owner email): %s\n", org.OrgID)
				continue
			}
			deadline := now.Add(subscribeGrace)
			mail := r.subscribeMail(org, deadline)
			if err := r.Mail.Send(org.OwnerEmail, email.SubscribeRequiredSubject(), email.RenderSubscribeRequiredHTML(mail)); err != nil {
				r.logf("email failed (deadline not set): org=%s owner=%s err=%v\n", org.OrgID, org.OwnerEmail, err)
				continue
			}
			if err := r.Store.SetSubscribeDeadline(ctx, org.OrgID, deadline); err != nil {
				return result, fmt.Errorf("set deadline %s: %w", org.OrgID, err)
			}
			result.Notified++
			r.logf("notified: %s owner=%s deadline=%s\n", org.OrgID, org.OwnerEmail, deadline.Format(time.RFC3339))
		}
	}

	if r.Enforce {
		// Re-list so deadlines set in this run (or earlier) are visible.
		fresh, err := r.Store.ListManualUnpaidOrgs(ctx)
		if err != nil {
			return result, err
		}
		for _, org := range fresh {
			if r.isExempt(org.OrgID) {
				continue
			}
			if org.Deadline == nil || !org.Deadline.Before(now) {
				continue
			}
			if _, err := r.Store.ForceOrgPlan(ctx, org.OrgID, "free"); err != nil {
				return result, fmt.Errorf("force free %s: %w", org.OrgID, err)
			}
			if err := r.Store.ClearSubscribeDeadline(ctx, org.OrgID); err != nil {
				return result, fmt.Errorf("clear deadline %s: %w", org.OrgID, err)
			}
			result.Enforced++
			r.logf("enforced free: %s (was %s, deadline %s)\n",
				org.OrgID, org.Plan, org.Deadline.Format(time.RFC3339))
		}
	}

	r.logf("done: listed=%d notified=%d skipped=%d enforced=%d\n",
		result.Listed, result.Notified, result.Skipped, result.Enforced)
	return result, nil
}
