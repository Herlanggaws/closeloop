package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/closeloop/api/internal/application"
)

func TestEarly50PromoAndSignupGrant(t *testing.T) {
	h := newReportHarness(t)

	// Initially all 50 slots are available and the literal code is never leaked.
	code, body := h.do(http.MethodGet, "/api/promo/early50", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /api/promo/early50 status=%d body=%v", code, body)
	}
	raw, _ := json.Marshal(body)
	if strings.Contains(strings.ToUpper(string(raw)), "EARLY50") {
		t.Fatalf("public promo endpoint must not expose literal coupon code: %s", string(raw))
	}
	if body["limit"] != float64(application.Early50GrantLimit) ||
		body["claimed"] != float64(0) ||
		body["remaining"] != float64(50) ||
		body["available"] != true {
		t.Fatalf("unexpected initial promo state: %v", body)
	}

	// Registering a new user claims slot #1 and emails the EARLY50 coupon link.
	code, body = h.do(http.MethodPost, "/api/auth/register", map[string]any{
		"email":    "builder1@example.com",
		"password": "password123",
		"name":     "Rina",
	}, nil)
	if code != http.StatusOK {
		t.Fatalf("POST /api/auth/register status=%d body=%v", code, body)
	}
	sent := h.mailer.Sent()
	if len(sent) != 1 {
		t.Fatalf("expected 1 coupon email sent on signup, got %d", len(sent))
	}
	if sent[0].To != "builder1@example.com" || !strings.Contains(sent[0].HTML, "EARLY50") || !strings.Contains(sent[0].HTML, "/pricing?code=EARLY50") {
		t.Fatalf("unexpected coupon email: to=%s html=%s", sent[0].To, sent[0].HTML)
	}

	// Promo endpoint now reports 1 claimed / 49 remaining.
	code, body = h.do(http.MethodGet, "/api/promo/early50", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /api/promo/early50 after signup status=%d body=%v", code, body)
	}
	if body["claimed"] != float64(1) || body["remaining"] != float64(49) || body["available"] != true {
		t.Fatalf("expected 1 claimed / 49 remaining, got %v", body)
	}

	// Fill remaining 49 slots directly, then verify the 51st signup gets no coupon email.
	ctx := context.Background()
	for i := 2; i <= application.Early50GrantLimit; i++ {
		u, _, err := h.store.Register(ctx, fmt.Sprintf("u%d@example.com", i), "password123", "User")
		if err != nil {
			t.Fatalf("seed user %d: %v", i, err)
		}
		granted, _, err := h.store.ClaimEarly50Grant(ctx, u.ID, u.Email, application.Early50GrantLimit)
		if err != nil || !granted {
			t.Fatalf("claim slot %d: granted=%v err=%v", i, granted, err)
		}
	}

	code, body = h.do(http.MethodPost, "/api/auth/register", map[string]any{
		"email":    "builder51@example.com",
		"password": "password123",
		"name":     "Late",
	}, nil)
	if code != http.StatusOK {
		t.Fatalf("51st signup failed: status=%d body=%v", code, body)
	}
	if len(h.mailer.Sent()) != 1 {
		t.Fatalf("51st signup should not receive EARLY50 email; total sent=%d", len(h.mailer.Sent()))
	}

	code, body = h.do(http.MethodGet, "/api/promo/early50", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /api/promo/early50 when full status=%d body=%v", code, body)
	}
	if body["claimed"] != float64(50) || body["remaining"] != float64(0) || body["available"] != false {
		t.Fatalf("expected 50 claimed / 0 remaining / unavailable, got %v", body)
	}
}
