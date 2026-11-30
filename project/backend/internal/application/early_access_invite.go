package application

import (
	"context"
	"fmt"
	"strings"

	"github.com/closeloop/api/internal/infrastructure/email"
)

// EarlyAccessInviter sends the early-access Indie invite to waitlist entries.
type EarlyAccessInviter struct {
	Store  *Store
	Mail   MailSender
	WebURL string
	Send   bool // false = dry-run
	// Limit caps how many pending entries to process (oldest first). <=0 means default 50.
	Limit  int
	Printf func(format string, args ...any)
}

const defaultEarlyAccessInviteLimit = 50

type EarlyAccessInviteResult struct {
	Pending int
	Sent    int
	Skipped int
}

func (i EarlyAccessInviter) logf(format string, args ...any) {
	if i.Printf != nil {
		i.Printf(format, args...)
	}
}

func (i EarlyAccessInviter) pricingURL() string {
	base := strings.TrimRight(strings.TrimSpace(i.WebURL), "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	return base + "/pricing?code=" + email.EarlyAccessCode
}

func (i EarlyAccessInviter) limit() int {
	if i.Limit <= 0 {
		return defaultEarlyAccessInviteLimit
	}
	return i.Limit
}

// Run lists pending waitlist emails (oldest first, capped by Limit). Dry-run prints them; --send delivers and marks invited.
func (i EarlyAccessInviter) Run(ctx context.Context) (EarlyAccessInviteResult, error) {
	emails, err := i.Store.ListWaitlistPendingEarlyAccess(ctx, i.limit())
	if err != nil {
		return EarlyAccessInviteResult{}, err
	}
	result := EarlyAccessInviteResult{Pending: len(emails)}
	pricingURL := i.pricingURL()
	if !i.Send {
		for _, addr := range emails {
			i.logf("dry-run: would invite %s → %s\n", addr, pricingURL)
		}
		i.logf("dry-run: %d pending (limit %d), 0 sent (pass --send to deliver)\n", len(emails), i.limit())
		return result, nil
	}
	if i.Mail == nil {
		return result, fmt.Errorf("mailer is not configured")
	}
	for _, addr := range emails {
		mail := email.EarlyAccessInviteMail{
			To:           addr,
			GreetingName: email.GreetingFromEmail(addr),
			PricingURL:   pricingURL,
		}
		if err := i.Mail.Send(addr, email.EarlyAccessInviteSubject(), email.RenderEarlyAccessInviteHTML(mail)); err != nil {
			return result, fmt.Errorf("send to %s: %w", addr, err)
		}
		if err := i.Store.MarkWaitlistEarlyAccessInvited(ctx, addr); err != nil {
			return result, fmt.Errorf("mark invited %s: %w", addr, err)
		}
		result.Sent++
		i.logf("sent: %s\n", addr)
	}
	i.logf("done: %d sent, %d were already invited (skipped by query)\n", result.Sent, result.Skipped)
	return result, nil
}
