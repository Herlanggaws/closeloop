package observability

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
)

func TestNewPostHogOffWhenKeyEmpty(t *testing.T) {
	if p := NewPostHog("  ", ""); p != nil {
		t.Fatal("expected nil client without a key")
	}
	var p *PostHog
	p.Capture("u1", "user_signed_up", nil) // must not panic
}

func TestPostHogCaptureSendsEvent(t *testing.T) {
	got := make(chan map[string]any, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/i/v0/e/" {
			t.Errorf("path = %s", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		got <- m
	}))
	defer srv.Close()

	NewPostHog("phc_test", srv.URL+"/").Capture("user-1", "user_signed_up", map[string]any{"method": "password"})
	select {
	case m := <-got:
		if m["api_key"] != "phc_test" || m["event"] != "user_signed_up" || m["distinct_id"] != "user-1" {
			t.Fatalf("bad payload: %v", m)
		}
		props := m["properties"].(map[string]any)
		if props["method"] != "password" || props["source"] != "api" {
			t.Fatalf("bad props: %v", props)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no event received")
	}
}

func TestInitSentryOffWithoutDSN(t *testing.T) {
	flush, on := InitSentry(SentryConfig{})
	flush()
	if on {
		t.Fatal("sentry should be off without DSN")
	}
	if GinMiddleware() != nil {
		t.Fatal("no middleware expected when sentry is off")
	}
}

func TestScrubEventKeepsOnlyUserID(t *testing.T) {
	ev := &sentry.Event{
		User:    sentry.User{ID: "u1", Email: "a@b.co", IPAddress: "1.2.3.4"},
		Request: &sentry.Request{Data: `{"email":"a@b.co"}`, QueryString: "token=x", Cookies: "s=1"},
	}
	out := scrubEvent(ev, nil)
	if out.User.Email != "" || out.User.IPAddress != "" || out.User.ID != "u1" {
		t.Fatalf("user not scrubbed: %+v", out.User)
	}
	if out.Request.Data != "" || out.Request.QueryString != "" || out.Request.Cookies != "" {
		t.Fatalf("request not scrubbed: %+v", out.Request)
	}
}

func TestDataCollectionIsOff(t *testing.T) {
	dc := dataCollection()
	if !dc.UserInfo.IsSet || dc.UserInfo.Value {
		t.Fatal("auto user info must be off")
	}
	if dc.HTTPBodies == nil || len(dc.HTTPBodies) != 0 {
		t.Fatal("bodies must be an empty, non-nil list (nil means collect all)")
	}
	for name, b := range map[string]*sentry.KeyValueCollectionBehavior{
		"cookies": dc.Cookies, "query": dc.QueryParams,
		"req headers": dc.HTTPHeaders.Request, "resp headers": dc.HTTPHeaders.Response,
	} {
		if b == nil || b.Mode != sentry.CollectionOff {
			t.Fatalf("%s must be off", name)
		}
	}
}
