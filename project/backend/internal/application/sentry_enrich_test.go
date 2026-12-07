package application

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/closeloop/api/internal/infrastructure/sentry"
)

func TestSentryEnrichRetryDelay(t *testing.T) {
	if sentryEnrichRetryDelay(2) != time.Minute {
		t.Fatalf("attempt 2: got %v", sentryEnrichRetryDelay(2))
	}
	if sentryEnrichRetryDelay(3) != 5*time.Minute {
		t.Fatalf("attempt 3: got %v", sentryEnrichRetryDelay(3))
	}
	if sentryEnrichRetryDelay(4) != 30*time.Minute {
		t.Fatalf("attempt 4: got %v", sentryEnrichRetryDelay(4))
	}
}

func TestShouldScheduleSentryEnrichRetry(t *testing.T) {
	if !shouldScheduleSentryEnrichRetry(nil) {
		t.Fatal("no-match without error should retry")
	}
	var rl sentry.RateLimitedError
	if !shouldScheduleSentryEnrichRetry(&rl) {
		t.Fatal("rate limit should retry")
	}
	if !shouldScheduleSentryEnrichRetry(fmt.Errorf("sentry api returned 502")) {
		t.Fatal("5xx should retry")
	}
	if shouldScheduleSentryEnrichRetry(fmt.Errorf("sentry api returned 400")) {
		t.Fatal("400 should not retry")
	}
	if shouldScheduleSentryEnrichRetry(errors.New("invalid character")) {
		t.Fatal("decode error should not retry")
	}
}
