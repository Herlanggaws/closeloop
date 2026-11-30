package httpapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/closeloop/api/internal/application"
)

func TestRequireManualSubscribe_DryRunChangesNothing(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	seed := h.seedUserProject("indie")

	result, err := application.RequireManualSubscribe{
		Store:  h.store,
		Mail:   h.mailer,
		WebURL: "https://saidloop.test",
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Listed < 1 || result.Notified != 0 || result.Enforced != 0 {
		t.Fatalf("result = %+v", result)
	}
	if n := len(h.mailer.Sent()); n != 0 {
		t.Fatalf("dry-run sent %d emails", n)
	}
	var deadline *time.Time
	var plan string
	if err := h.db.QueryRow(`SELECT plan, subscribe_deadline_at FROM organizations WHERE id=$1`, seed.OrgID).
		Scan(&plan, &deadline); err != nil {
		t.Fatal(err)
	}
	if plan != "indie" || deadline != nil {
		t.Fatalf("org changed: plan=%s deadline=%v", plan, deadline)
	}
}

func TestRequireManualSubscribe_ExemptSkipped(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	seed := h.seedUserProject("studio")

	result, err := application.RequireManualSubscribe{
		Store:     h.store,
		Mail:      h.mailer,
		WebURL:    "https://saidloop.test",
		ExemptIDs: application.ExemptSet([]string{seed.OrgID}),
		Notify:    true,
		Enforce:   true,
		Now:       func() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) },
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Listed != 0 || result.Notified != 0 || result.Enforced != 0 {
		t.Fatalf("exempt org should be invisible: %+v", result)
	}
	if len(h.mailer.Sent()) != 0 {
		t.Fatal("exempt org must not be emailed")
	}
	var plan string
	if err := h.db.QueryRow(`SELECT plan FROM organizations WHERE id=$1`, seed.OrgID).Scan(&plan); err != nil {
		t.Fatal(err)
	}
	if plan != "studio" {
		t.Fatalf("plan = %s", plan)
	}
}

func TestRequireManualSubscribe_NotifySetsDeadlineAndSkipsSecondRun(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	seed := h.seedUserProject("indie")
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	result, err := application.RequireManualSubscribe{
		Store:  h.store,
		Mail:   h.mailer,
		WebURL: "https://saidloop.test",
		Notify: true,
		Now:    func() time.Time { return now },
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Notified != 1 || result.Skipped != 0 {
		t.Fatalf("result = %+v", result)
	}
	sent := h.mailer.Sent()
	if len(sent) != 1 || sent[0].To != seed.Email {
		t.Fatalf("sent = %+v", sent)
	}
	if sent[0].Subject != "Action needed: subscribe to keep your Saidloop plan" {
		t.Fatalf("subject = %q", sent[0].Subject)
	}
	for _, want := range []string{"EARLY50", "https://saidloop.test/pricing?code=EARLY50", "December 8, 2026"} {
		if !strings.Contains(sent[0].HTML, want) {
			t.Fatalf("html missing %q", want)
		}
	}

	var deadline time.Time
	if err := h.db.QueryRow(`SELECT subscribe_deadline_at FROM organizations WHERE id=$1`, seed.OrgID).
		Scan(&deadline); err != nil {
		t.Fatal(err)
	}
	wantDeadline := now.Add(7 * 24 * time.Hour)
	if !deadline.Equal(wantDeadline) {
		t.Fatalf("deadline = %s want %s", deadline, wantDeadline)
	}

	h.mailer.Reset()
	again, err := application.RequireManualSubscribe{
		Store:  h.store,
		Mail:   h.mailer,
		WebURL: "https://saidloop.test",
		Notify: true,
		Now:    func() time.Time { return now },
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again.Notified != 0 || again.Skipped != 1 || len(h.mailer.Sent()) != 0 {
		t.Fatalf("second notify should skip: %+v sent=%d", again, len(h.mailer.Sent()))
	}
}

func TestRequireManualSubscribe_EnforceOnlyPastDeadline(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	past := h.seedUserProject("indie")
	future := h.seedUserProject("studio")
	subscribed := h.seedUserProject("indie")
	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

	if _, err := h.db.Exec(`UPDATE organizations SET subscribe_deadline_at=$2 WHERE id=$1`,
		past.OrgID, now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`UPDATE organizations SET subscribe_deadline_at=$2 WHERE id=$1`,
		future.OrgID, now.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`
		INSERT INTO billing_subscriptions(
			subscription_id, org_id, customer_id, product_id, plan, billing_interval,
			status, cancel_at_period_end, current_period_end, source_updated_at)
		VALUES ($1,$2,'cus','prod','indie','month','active',false,NULL,$3)`,
		"sub-live", subscribed.OrgID, now); err != nil {
		t.Fatal(err)
	}

	result, err := application.RequireManualSubscribe{
		Store:   h.store,
		Mail:    h.mailer,
		WebURL:  "https://saidloop.test",
		Enforce: true,
		Now:     func() time.Time { return now },
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Enforced != 1 {
		t.Fatalf("enforced = %d want 1 (%+v)", result.Enforced, result)
	}

	var pastPlan string
	var pastDeadline *time.Time
	if err := h.db.QueryRow(`SELECT plan, subscribe_deadline_at FROM organizations WHERE id=$1`, past.OrgID).
		Scan(&pastPlan, &pastDeadline); err != nil {
		t.Fatal(err)
	}
	if pastPlan != "free" || pastDeadline != nil {
		t.Fatalf("past org = plan=%s deadline=%v", pastPlan, pastDeadline)
	}

	var futurePlan string
	if err := h.db.QueryRow(`SELECT plan FROM organizations WHERE id=$1`, future.OrgID).Scan(&futurePlan); err != nil {
		t.Fatal(err)
	}
	if futurePlan != "studio" {
		t.Fatalf("future org plan = %s", futurePlan)
	}

	var subPlan string
	if err := h.db.QueryRow(`SELECT plan FROM organizations WHERE id=$1`, subscribed.OrgID).Scan(&subPlan); err != nil {
		t.Fatal(err)
	}
	if subPlan != "indie" {
		t.Fatalf("subscribed org plan = %s", subPlan)
	}
	if len(h.mailer.Sent()) != 0 {
		t.Fatal("enforce must not send mail")
	}
}

func TestRequireManualSubscribe_SubscribedNeverListed(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	seed := h.seedUserProject("indie")
	if _, err := h.db.Exec(`
		INSERT INTO billing_subscriptions(
			subscription_id, org_id, customer_id, product_id, plan, billing_interval,
			status, cancel_at_period_end, current_period_end, source_updated_at)
		VALUES ($1,$2,'cus','prod','indie','month','active',false,NULL,now())`,
		"sub-only", seed.OrgID); err != nil {
		t.Fatal(err)
	}

	listed, err := h.store.ListManualUnpaidOrgs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, org := range listed {
		if org.OrgID == seed.OrgID {
			t.Fatal("subscribed org must not be listed")
		}
	}
}

type failOnceMailer struct {
	err  error
	sent []recordedMail
}

func (m *failOnceMailer) Send(to, subject, html string) error {
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, recordedMail{To: to, Subject: subject, HTML: html})
	return nil
}

func TestRequireManualSubscribe_EmailFailureDoesNotSetDeadline(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	failing := h.seedUserProject("indie")
	ok := h.seedUserProject("indie")
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	mailer := &failOnceMailer{err: errors.New("smtp down")}
	logs := &strings.Builder{}
	result, err := application.RequireManualSubscribe{
		Store:  h.store,
		Mail:   mailer,
		WebURL: "https://saidloop.test",
		Notify: true,
		Now:    func() time.Time { return now },
		Printf: func(format string, args ...any) { fmt.Fprintf(logs, format, args...) },
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Notified != 0 {
		t.Fatalf("notified = %d want 0 (%+v)", result.Notified, result)
	}
	if !strings.Contains(logs.String(), "email failed (deadline not set)") {
		t.Fatalf("expected failure log, got %q", logs.String())
	}

	for _, orgID := range []string{failing.OrgID, ok.OrgID} {
		var deadline *time.Time
		if err := h.db.QueryRow(`SELECT subscribe_deadline_at FROM organizations WHERE id=$1`, orgID).
			Scan(&deadline); err != nil {
			t.Fatal(err)
		}
		if deadline != nil {
			t.Fatalf("org %s deadline set after email failure: %v", orgID, deadline)
		}
	}

	mailer.err = nil
	retry, err := application.RequireManualSubscribe{
		Store:  h.store,
		Mail:   mailer,
		WebURL: "https://saidloop.test",
		Notify: true,
		Now:    func() time.Time { return now },
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if retry.Notified < 2 {
		t.Fatalf("retry notified = %d want >=2 (%+v)", retry.Notified, retry)
	}
}

func TestRequireManualSubscribe_SkipOrgWithoutOwnerEmail(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	noEmail := h.seedUserProject("indie")
	withEmail := h.seedUserProject("indie")
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	if _, err := h.db.Exec(`
		UPDATE users SET email='' WHERE id=(
			SELECT user_id FROM memberships WHERE org_id=$1 AND role='owner' LIMIT 1
		)`, noEmail.OrgID); err != nil {
		t.Fatal(err)
	}

	logs := &strings.Builder{}
	result, err := application.RequireManualSubscribe{
		Store:  h.store,
		Mail:   h.mailer,
		WebURL: "https://saidloop.test",
		Notify: true,
		Now:    func() time.Time { return now },
		Printf: func(format string, args ...any) { fmt.Fprintf(logs, format, args...) },
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Notified < 1 || result.Skipped < 1 {
		t.Fatalf("result = %+v", result)
	}
	if !strings.Contains(logs.String(), "skip notify (no owner email): "+noEmail.OrgID) {
		t.Fatalf("expected skip log, got %q", logs.String())
	}

	var noEmailDeadline *time.Time
	if err := h.db.QueryRow(`SELECT subscribe_deadline_at FROM organizations WHERE id=$1`, noEmail.OrgID).
		Scan(&noEmailDeadline); err != nil {
		t.Fatal(err)
	}
	if noEmailDeadline != nil {
		t.Fatalf("no-email org deadline = %v", noEmailDeadline)
	}

	var withDeadline time.Time
	if err := h.db.QueryRow(`SELECT subscribe_deadline_at FROM organizations WHERE id=$1`, withEmail.OrgID).
		Scan(&withDeadline); err != nil {
		t.Fatal(err)
	}
	if withDeadline.IsZero() {
		t.Fatal("org with email should get a deadline")
	}
}

func TestRequireManualSubscribe_StudioEmailOmitsEarlyAccessCode(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	studio := h.seedUserProject("studio")
	indie := h.seedUserProject("indie")
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	result, err := application.RequireManualSubscribe{
		Store:  h.store,
		Mail:   h.mailer,
		WebURL: "https://saidloop.test",
		Notify: true,
		Now:    func() time.Time { return now },
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Notified < 2 {
		t.Fatalf("result = %+v", result)
	}

	sent := h.mailer.Sent()
	var studioHTML, indieHTML string
	for _, mail := range sent {
		switch mail.To {
		case studio.Email:
			studioHTML = mail.HTML
		case indie.Email:
			indieHTML = mail.HTML
		}
	}
	if studioHTML == "" || indieHTML == "" {
		t.Fatalf("missing mails: studio=%t indie=%t sent=%d", studioHTML != "", indieHTML != "", len(sent))
	}
	for _, banned := range []string{"EARLY50", "code=EARLY50"} {
		if strings.Contains(studioHTML, banned) {
			t.Fatalf("studio email must not include %q", banned)
		}
	}
	if !strings.Contains(studioHTML, "https://saidloop.test/pricing") {
		t.Fatal("studio email missing pricing link")
	}
	for _, want := range []string{"EARLY50", "https://saidloop.test/pricing?code=EARLY50"} {
		if !strings.Contains(indieHTML, want) {
			t.Fatalf("indie email missing %q", want)
		}
	}
}
