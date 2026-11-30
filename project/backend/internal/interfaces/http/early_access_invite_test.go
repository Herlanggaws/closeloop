package httpapi

import (
	"context"
	"strings"
	"testing"

	"github.com/closeloop/api/internal/application"
)

func TestEarlyAccessInvite_DryRunSendsNothing(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	if _, _, err := h.store.AddWaitlist(ctx, "one@example.com", "landing"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := h.store.AddWaitlist(ctx, "two@example.com", "landing"); err != nil {
		t.Fatal(err)
	}

	result, err := application.EarlyAccessInviter{
		Store:  h.store,
		Mail:   h.mailer,
		WebURL: "https://saidloop.test",
		Send:   false,
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Pending != 2 || result.Sent != 0 {
		t.Fatalf("result = %+v", result)
	}
	if n := len(h.mailer.Sent()); n != 0 {
		t.Fatalf("dry-run sent %d emails", n)
	}
	pending, err := h.store.ListWaitlistPendingEarlyAccess(ctx)
	if err != nil || len(pending) != 2 {
		t.Fatalf("pending after dry-run = %v (%v)", pending, err)
	}
}

func TestEarlyAccessInvite_SendMarksAndSkipsAlreadyInvited(t *testing.T) {
	h := newReportHarness(t)
	ctx := context.Background()
	if _, _, err := h.store.AddWaitlist(ctx, "fresh@example.com", "landing"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := h.store.AddWaitlist(ctx, "done@example.com", "landing"); err != nil {
		t.Fatal(err)
	}
	if err := h.store.MarkWaitlistEarlyAccessInvited(ctx, "done@example.com"); err != nil {
		t.Fatal(err)
	}

	result, err := application.EarlyAccessInviter{
		Store:  h.store,
		Mail:   h.mailer,
		WebURL: "https://saidloop.test",
		Send:   true,
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Pending != 1 || result.Sent != 1 {
		t.Fatalf("result = %+v", result)
	}
	sent := h.mailer.Sent()
	if len(sent) != 1 || sent[0].To != "fresh@example.com" {
		t.Fatalf("sent = %+v", sent)
	}
	if sent[0].Subject != "You're in: Saidloop Indie free for 3 months" {
		t.Fatalf("subject = %q", sent[0].Subject)
	}
	if !containsAll(sent[0].HTML, "EARLY50", "https://saidloop.test/pricing?code=EARLY50", "$15/month") {
		t.Fatalf("html = %s", sent[0].HTML)
	}

	h.mailer.Reset()
	again, err := application.EarlyAccessInviter{
		Store:  h.store,
		Mail:   h.mailer,
		WebURL: "https://saidloop.test",
		Send:   true,
	}.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again.Pending != 0 || again.Sent != 0 || len(h.mailer.Sent()) != 0 {
		t.Fatalf("second run should skip everyone: %+v sent=%d", again, len(h.mailer.Sent()))
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
