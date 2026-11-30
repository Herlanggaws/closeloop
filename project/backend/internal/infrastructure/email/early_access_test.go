package email

import (
	"strings"
	"testing"
)

func TestEarlyAccessInviteSubject(t *testing.T) {
	want := "You're in: Saidloop Indie free for 3 months"
	if got := EarlyAccessInviteSubject(); got != want {
		t.Fatalf("subject = %q want %q", got, want)
	}
}

func TestRenderEarlyAccessInviteHTML(t *testing.T) {
	html := RenderEarlyAccessInviteHTML(EarlyAccessInviteMail{
		To:           "builder@example.com",
		GreetingName: "Rina",
		PricingURL:   "https://saidloop.com/pricing?code=EARLY50",
	})
	for _, want := range []string{
		"You&#39;re in: Saidloop Indie free for 3 months",
		"Hi Rina, you're in.",
		"EARLY50",
		"https://saidloop.com/pricing?code=EARLY50",
		"$15/month",
		"Cancel anytime",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("html missing %q:\n%s", want, html)
		}
	}
	for _, banned := range []string{"Polar", "Business", "Auto PR"} {
		if strings.Contains(html, banned) {
			t.Fatalf("html must not mention %q", banned)
		}
	}
}
