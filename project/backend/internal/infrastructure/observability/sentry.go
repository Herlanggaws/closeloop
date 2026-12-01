// Package observability wires optional error reporting (Sentry) and product
// analytics (PostHog). Both stay off when their env vars are empty.
package observability

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
)

// SentryConfig comes from SENTRY_DSN, SENTRY_ENVIRONMENT, SENTRY_RELEASE and
// SENTRY_TRACES_SAMPLE_RATE.
type SentryConfig struct {
	DSN              string
	Environment      string
	Release          string
	TracesSampleRate float64
}

// sentryOn is set once InitSentry succeeds; the middleware is only mounted then.
var sentryOn bool

// InitSentry starts the Sentry client. It returns a flush func to defer, and
// false when no DSN is set (Sentry stays off).
func InitSentry(cfg SentryConfig) (func(), bool) {
	if cfg.DSN == "" {
		return func() {}, false
	}
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              cfg.DSN,
		Environment:      cfg.Environment,
		Release:          cfg.Release,
		EnableTracing:    cfg.TracesSampleRate > 0,
		TracesSampleRate: cfg.TracesSampleRate,
		DataCollection:   dataCollection(),
		BeforeSend:       scrubEvent,
	})
	if err != nil {
		slog.Error("sentry init failed", "err", err)
		return func() {}, false
	}
	sentryOn = true
	slog.Info("sentry enabled", "environment", cfg.Environment)
	return func() { sentry.Flush(2 * time.Second) }, true
}

// dataCollection turns off everything the SDK would collect on its own: no auto
// user info (IP), cookies, headers, bodies or query params. We only attach the user id.
func dataCollection() *sentry.DataCollection {
	off := &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff}
	return &sentry.DataCollection{
		UserInfo:    sentry.Option[bool]{Value: false, IsSet: true},
		Cookies:     off,
		HTTPHeaders: &sentry.HeaderCollectionConfig{Request: off, Response: off},
		HTTPBodies:  []sentry.BodyType{},
		QueryParams: off,
	}
}

// scrubEvent drops request bodies and query strings, which can carry emails or tokens.
func scrubEvent(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
	if event.Request != nil {
		event.Request.Data = ""
		event.Request.QueryString = ""
		event.Request.Cookies = ""
	}
	if event.User.ID != "" {
		event.User = sentry.User{ID: event.User.ID}
	} else {
		event.User = sentry.User{}
	}
	return event
}

// GinMiddleware reports panics (then re-panics so gin's Recovery still answers 500)
// and 5xx responses. Returns nil when Sentry is off.
func GinMiddleware() []gin.HandlerFunc {
	if !sentryOn {
		return nil
	}
	return []gin.HandlerFunc{
		sentrygin.New(sentrygin.Options{Repanic: true, Timeout: 2 * time.Second}),
		capture5xx,
	}
}

func capture5xx(c *gin.Context) {
	c.Next()
	status := c.Writer.Status()
	if status < http.StatusInternalServerError {
		return
	}
	hub := sentrygin.GetHubFromContext(c)
	if hub == nil {
		return
	}
	route := c.FullPath()
	if route == "" {
		route = "unmatched"
	}
	hub.WithScope(func(scope *sentry.Scope) {
		scope.SetTag("http.route", route)
		scope.SetTag("http.status_code", http.StatusText(status))
		scope.SetFingerprint([]string{"http-5xx", c.Request.Method, route})
		if len(c.Errors) > 0 {
			hub.CaptureException(c.Errors.Last().Err)
			return
		}
		hub.CaptureMessage(c.Request.Method + " " + route + " returned " + http.StatusText(status))
	})
}

// SetUser tags the request's Sentry scope with the signed-in user id (no email).
func SetUser(c *gin.Context, userID string) {
	if hub := sentrygin.GetHubFromContext(c); hub != nil && userID != "" {
		hub.Scope().SetUser(sentry.User{ID: userID})
	}
}
