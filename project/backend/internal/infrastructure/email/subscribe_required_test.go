package email

import (
	"strings"
	"testing"
	"time"
)

func TestSubscribeRequiredSubject(t *testing.T) {
	want := "Action needed: subscribe to keep your Saidloop plan"
	if got := SubscribeRequiredSubject(); got != want {
		t.Fatalf("subject = %q want %q", got, want)
	}
}

func TestRenderSubscribeRequiredHTML(t *testing.T) {
	deadline := time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)
	html := RenderSubscribeRequiredHTML(SubscribeRequiredMail{
		To:           "owner@example.com",
		GreetingName: "Rina",
		OrgName:      "Pixel Studio",
		Plan:         "indie",
		Deadline:     deadline,
		PricingURL:   "https://saidloop.com/pricing?code=EARLY50",
	})
	for _, want := range []string{
		"Action needed: subscribe to keep your Saidloop plan",
		"Hi Rina, your plan needs a subscription.",
		"Pixel Studio",
		"indie",
		"December 7, 2026",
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
