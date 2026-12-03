package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/closeloop/api/internal/infrastructure/polar"
)

type Config struct {
	DatabaseURL             string
	JWTSecret               string
	StorageRoot             string
	APIURL                  string
	WebURL                  string
	APIAddr                 string
	EmailFrom               string
	ResendKey               string
	GoogleClientID          string
	GoogleClientSecret      string
	GitHubAppID             string
	GitHubAppSlug           string
	GitHubAppWebhookSecret  string
	GitHubAppPrivateKey     string
	GitHubAppPrivateKeyPath string
	AnthropicAPIKey         string
	OmniRouteBaseURL        string
	OmniRouteAPIKey         string
	OmniRouteDefaultModel   string
	SlackClientID           string
	SlackClientSecret       string
	SlackAPIBase            string // https://slack.com unless overridden (tests)
	PolarAccessToken        string
	PolarWebhookSecret      string
	PolarAPIBase            string // from POLAR_SERVER; empty when that value is invalid
	PolarProducts           polar.Products
	// AutoPREnabled turns the Auto PR runner on (AUTOPR_ENABLED=true). Off by default:
	// the runner only commits a placeholder note today, so it stays hidden until it writes real fixes.
	AutoPREnabled bool
	// AdminExemptOrgIDs are workspace IDs skipped by require-manual-subscribe (internal/test orgs).
	AdminExemptOrgIDs []string
	// Observability: each is off when its key/DSN is empty.
	SentryDSN              string
	SentryEnvironment      string
	SentryRelease          string
	SentryTracesSampleRate float64
	PostHogKey             string
	PostHogHost            string
}

func Load() Config {
	storage := env("STORAGE_ROOT", "./.data/uploads")
	if !filepath.IsAbs(storage) {
		if wd, err := os.Getwd(); err == nil {
			storage = filepath.Join(wd, storage)
		}
	}
	return Config{
		DatabaseURL:             env("DATABASE_URL", "postgres://localhost:5432/closeloop?sslmode=disable"),
		JWTSecret:               env("JWT_SECRET", "dev-jwt-secret-change-me-in-production"),
		StorageRoot:             storage,
		APIURL:                  env("API_URL", "http://localhost:8080"),
		WebURL:                  env("WEB_URL", "http://localhost:3000"),
		APIAddr:                 env("API_ADDR", ":8080"),
		EmailFrom:               env("EMAIL_FROM", "Saidloop <noreply@saidloop.com>"),
		ResendKey:               os.Getenv("RESEND_API_KEY"),
		GoogleClientID:          os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:      os.Getenv("GOOGLE_CLIENT_SECRET"),
		GitHubAppID:             os.Getenv("GITHUB_APP_ID"),
		GitHubAppSlug:           env("GITHUB_APP_SLUG", "saidloop-auto-pr"),
		GitHubAppWebhookSecret:  os.Getenv("GITHUB_APP_WEBHOOK_SECRET"),
		GitHubAppPrivateKey:     os.Getenv("GITHUB_APP_PRIVATE_KEY"),
		GitHubAppPrivateKeyPath: os.Getenv("GITHUB_APP_PRIVATE_KEY_PATH"),
		SlackClientID:           os.Getenv("SLACK_CLIENT_ID"),
		SlackClientSecret:       os.Getenv("SLACK_CLIENT_SECRET"),
		SlackAPIBase:            env("SLACK_API_BASE", "https://slack.com"),
		AnthropicAPIKey:         os.Getenv("ANTHROPIC_API_KEY"),
		OmniRouteBaseURL:        env("OMNIROUTE_BASE_URL", "http://127.0.0.1:20128/v1"),
		OmniRouteAPIKey:         trimmedEnv("OMNIROUTE_API_KEY"),
		OmniRouteDefaultModel:   trimmedEnv("OMNIROUTE_DEFAULT_MODEL"),
		AutoPREnabled:           strings.EqualFold(trimmedEnv("AUTOPR_ENABLED"), "true"),
		PolarAccessToken:        trimmedEnv("POLAR_ACCESS_TOKEN"),
		PolarWebhookSecret:      trimmedEnv("POLAR_WEBHOOK_SECRET"),
		PolarAPIBase:            polar.BaseURL(os.Getenv("POLAR_SERVER")),
		SentryDSN:               trimmedEnv("SENTRY_DSN"),
		SentryEnvironment:       env("SENTRY_ENVIRONMENT", "development"),
		SentryRelease:           trimmedEnv("SENTRY_RELEASE"),
		SentryTracesSampleRate:  floatEnv("SENTRY_TRACES_SAMPLE_RATE", 0),
		PostHogKey:              trimmedEnv("POSTHOG_KEY"),
		PostHogHost:             env("POSTHOG_HOST", "https://us.i.posthog.com"),
		PolarProducts: polar.Products{
			IndieMonthly:  trimmedEnv("POLAR_PRODUCT_INDIE_MONTHLY"),
			IndieYearly:   trimmedEnv("POLAR_PRODUCT_INDIE_YEARLY"),
			StudioMonthly: trimmedEnv("POLAR_PRODUCT_STUDIO_MONTHLY"),
			StudioYearly:  trimmedEnv("POLAR_PRODUCT_STUDIO_YEARLY"),
		},
		AdminExemptOrgIDs: splitCSV(os.Getenv("ADMIN_EXEMPT_ORG_IDS")),
	}
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if id := strings.TrimSpace(p); id != "" {
			out = append(out, id)
		}
	}
	return out
}

func trimmedEnv(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// floatEnv reads a 0..1 rate; anything unparsable or out of range falls back.
func floatEnv(key string, fallback float64) float64 {
	v, err := strconv.ParseFloat(trimmedEnv(key), 64)
	if err != nil || v < 0 || v > 1 {
		return fallback
	}
	return v
}
