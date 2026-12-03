package sentry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://sentry.io"
	euBaseURL      = "https://de.sentry.io"
	requestTimeout = 10 * time.Second
)

var (
	ErrUnauthorized = errors.New("sentry: unauthorized")
	ErrNotFound     = errors.New("sentry: not found")
)

type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("sentry: rate limited (retry after %s)", e.RetryAfter)
}

type Config struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func DefaultBaseURL(region string) string {
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "eu", "de":
		return euBaseURL
	default:
		return defaultBaseURL
	}
}

func isDisallowedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return true
	}
	if ip.IsLoopback() {
		return os.Getenv("GIN_MODE") == "release" || os.Getenv("APP_ENV") == "production"
	}
	return false
}

func ValidateBaseURL(raw string) (string, error) {
	base := strings.TrimSpace(raw)
	if base == "" {
		return defaultBaseURL, nil
	}
	base = strings.TrimRight(base, "/")
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid sentry base_url")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("invalid sentry base_url")
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return "", fmt.Errorf("sentry base_url cannot target local or internal hosts")
	}
	if ip := net.ParseIP(host); ip != nil {
		if isDisallowedIP(ip) {
			return "", fmt.Errorf("sentry base_url cannot target private, loopback, or link-local addresses")
		}
		if ip.IsLoopback() {
			if u.Scheme != "http" && u.Scheme != "https" {
				return "", fmt.Errorf("sentry base_url must use https")
			}
			return base, nil
		}
	}
	if u.Scheme != "https" {
		return "", fmt.Errorf("sentry base_url must use https")
	}
	return base, nil
}

func New(cfg Config) (*Client, error) {
	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return nil, fmt.Errorf("sentry token is required")
	}
	base, err := ValidateBaseURL(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	httpClient := cfg.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: requestTimeout}
	}
	return &Client{baseURL: base, token: token, http: httpClient}, nil
}

func (c *Client) ValidateOrg(ctx context.Context, org string) error {
	org = strings.TrimSpace(org)
	if org == "" {
		return fmt.Errorf("sentry org is required")
	}
	_, err := c.get(ctx, fmt.Sprintf("/api/0/organizations/%s/", url.PathEscape(org)))
	return err
}

type ResolveEventResult struct {
	ProjectSlug string
	GroupID     string
}

func (c *Client) ResolveEventID(ctx context.Context, org, eventID string) (ResolveEventResult, error) {
	org = strings.TrimSpace(org)
	eventID = strings.TrimSpace(eventID)
	if org == "" || eventID == "" {
		return ResolveEventResult{}, fmt.Errorf("org and event id are required")
	}
	path := fmt.Sprintf("/api/0/organizations/%s/eventids/%s/", url.PathEscape(org), url.PathEscape(eventID))
	raw, err := c.get(ctx, path)
	if err != nil {
		return ResolveEventResult{}, err
	}
	var out struct {
		ProjectSlug string `json:"projectSlug"`
		GroupID     string `json:"groupId"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return ResolveEventResult{}, err
	}
	return ResolveEventResult{ProjectSlug: out.ProjectSlug, GroupID: out.GroupID}, nil
}

type Issue struct {
	ID           string    `json:"id"`
	ShortID      string    `json:"shortId"`
	Title        string    `json:"title"`
	Culprit      string    `json:"culprit"`
	Level        string    `json:"level"`
	Count        string    `json:"count"`
	UserCount    int       `json:"userCount"`
	FirstSeen    time.Time `json:"firstSeen"`
	LastSeen     time.Time `json:"lastSeen"`
	FirstRelease *Release  `json:"firstRelease"`
	Permalink    string    `json:"permalink"`
}

type Release struct {
	Version string `json:"version"`
}

type Frame struct {
	Filename    string `json:"filename"`
	Function    string `json:"function"`
	LineNo      int    `json:"lineno"`
	ContextLine string `json:"context_line"`
}

type Breadcrumb struct {
	Category  string    `json:"category"`
	Message   string    `json:"message"`
	Level     string    `json:"level"`
	Timestamp time.Time `json:"timestamp"`
}

type EventContext struct {
	Frames      []Frame      `json:"frames"`
	Breadcrumbs []Breadcrumb `json:"breadcrumbs"`
	ProjectSlug string       `json:"-"`
}

func (c *Client) GetIssue(ctx context.Context, org, issueID string) (Issue, error) {
	org = strings.TrimSpace(org)
	issueID = strings.TrimSpace(issueID)
	if org == "" || issueID == "" {
		return Issue{}, fmt.Errorf("org and issue id are required")
	}
	path := fmt.Sprintf("/api/0/organizations/%s/issues/%s/", url.PathEscape(org), url.PathEscape(issueID))
	raw, err := c.get(ctx, path)
	if err != nil {
		return Issue{}, err
	}
	var issue Issue
	if err := json.Unmarshal(raw, &issue); err != nil {
		return Issue{}, err
	}
	return issue, nil
}

func (c *Client) GetLatestEvent(ctx context.Context, org, issueID string) (EventContext, error) {
	org = strings.TrimSpace(org)
	issueID = strings.TrimSpace(issueID)
	if org == "" || issueID == "" {
		return EventContext{}, fmt.Errorf("org and issue id are required")
	}
	path := fmt.Sprintf("/api/0/organizations/%s/issues/%s/events/latest/", url.PathEscape(org), url.PathEscape(issueID))
	raw, err := c.get(ctx, path)
	if err != nil {
		return EventContext{}, err
	}
	return parseEventContext(raw)
}

func (c *Client) GetEvent(ctx context.Context, org, project, eventID string) (EventContext, error) {
	org = strings.TrimSpace(org)
	project = strings.TrimSpace(project)
	eventID = strings.TrimSpace(eventID)
	if org == "" || project == "" || eventID == "" {
		return EventContext{}, fmt.Errorf("org, project, and event id are required")
	}
	path := fmt.Sprintf(
		"/api/0/projects/%s/%s/events/%s/",
		url.PathEscape(org),
		url.PathEscape(project),
		url.PathEscape(eventID),
	)
	raw, err := c.get(ctx, path)
	if err != nil {
		return EventContext{}, err
	}
	ev, err := parseEventContext(raw)
	if err != nil {
		return EventContext{}, err
	}
	ev.ProjectSlug = project
	return ev, nil
}

type IssueSummary struct {
	ID       string    `json:"id"`
	ShortID  string    `json:"shortId"`
	Title    string    `json:"title"`
	Culprit  string    `json:"culprit"`
	LastSeen time.Time `json:"lastSeen"`
}

func (c *Client) SearchIssuesByUser(ctx context.Context, org, projectSlug, userID string, start, end time.Time) ([]IssueSummary, error) {
	org = strings.TrimSpace(org)
	projectSlug = strings.TrimSpace(projectSlug)
	userID = strings.TrimSpace(userID)
	if org == "" || projectSlug == "" || userID == "" {
		return nil, fmt.Errorf("org, project, and user id are required")
	}
	q := fmt.Sprintf(`user.id:"%s"`, userID)
	u, err := url.Parse(c.baseURL + fmt.Sprintf("/api/0/organizations/%s/issues/", url.PathEscape(org)))
	if err != nil {
		return nil, err
	}
	params := u.Query()
	params.Set("query", q)
	params.Set("project", projectSlug)
	params.Set("start", start.UTC().Format(time.RFC3339))
	params.Set("end", end.UTC().Format(time.RFC3339))
	params.Set("limit", "3")
	params.Set("sort", "date")
	u.RawQuery = params.Encode()

	raw, err := c.getURL(ctx, u.String())
	if err != nil {
		return nil, err
	}
	var list []IssueSummary
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	if len(list) > 3 {
		list = list[:3]
	}
	return list, nil
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	return c.getURL(ctx, c.baseURL+path)
}

func (c *Client) getURL(ctx context.Context, fullURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	switch res.StatusCode {
	case http.StatusOK, http.StatusCreated:
		return body, nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, ErrUnauthorized
	case http.StatusNotFound:
		return nil, ErrNotFound
	case http.StatusTooManyRequests:
		retry := parseRetryAfter(res.Header.Get("Retry-After"))
		return nil, &RateLimitedError{RetryAfter: retry}
	default:
		if res.StatusCode >= 400 && res.StatusCode < 500 {
			msg := apiDetailMessage(body)
			if msg == "" {
				msg = fmt.Sprintf("sentry api returned %d", res.StatusCode)
			}
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, fmt.Errorf("sentry api returned %d", res.StatusCode)
	}
}

func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 60 * time.Second
	}
	if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		d := time.Until(t)
		if d > 0 {
			return d
		}
	}
	return 60 * time.Second
}

func apiDetailMessage(body []byte) string {
	var wrap struct {
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(body, &wrap); err == nil && strings.TrimSpace(wrap.Detail) != "" {
		return strings.TrimSpace(wrap.Detail)
	}
	return ""
}

func parseEventContext(raw []byte) (EventContext, error) {
	var payload struct {
		Entries []struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return EventContext{}, err
	}
	var frames []Frame
	var crumbs []Breadcrumb
	for _, ent := range payload.Entries {
		switch ent.Type {
		case "exception", "stacktrace":
			frames = append(frames, parseInAppFrames(ent.Data)...)
		case "breadcrumbs":
			crumbs = parseBreadcrumbs(ent.Data)
		}
	}
	frames = trimFrames(frames, 20)
	crumbs = trimBreadcrumbs(crumbs, 10)
	return EventContext{Frames: frames, Breadcrumbs: crumbs}, nil
}

func parseInAppFrames(data json.RawMessage) []Frame {
	var raw []rawFrame
	var asException struct {
		Values []struct {
			Stacktrace *struct {
				Frames []rawFrame `json:"frames"`
			} `json:"stacktrace"`
		} `json:"values"`
	}
	if json.Unmarshal(data, &asException) == nil {
		for _, v := range asException.Values {
			if v.Stacktrace != nil {
				raw = append(raw, v.Stacktrace.Frames...)
			}
		}
	}
	var asStack struct {
		Frames []rawFrame `json:"frames"`
	}
	if len(raw) == 0 && json.Unmarshal(data, &asStack) == nil {
		raw = asStack.Frames
	}

	out := make([]Frame, 0, len(raw))
	for i := len(raw) - 1; i >= 0; i-- {
		f := raw[i]
		if !f.InApp {
			continue
		}
		out = append(out, Frame{
			Filename:    f.Filename,
			Function:    f.Function,
			LineNo:      f.LineNo,
			ContextLine: strings.TrimSpace(f.ContextLine),
		})
	}
	return out
}

type rawFrame struct {
	Filename    string `json:"filename"`
	Function    string `json:"function"`
	LineNo      int    `json:"lineno"`
	ContextLine string `json:"contextLine"`
	InApp       bool   `json:"inApp"`
}

func parseBreadcrumbs(data json.RawMessage) []Breadcrumb {
	var wrap struct {
		Values []rawCrumb `json:"values"`
	}
	if err := json.Unmarshal(data, &wrap); err != nil {
		return nil
	}
	out := make([]Breadcrumb, 0, len(wrap.Values))
	for _, c := range wrap.Values {
		ts, _ := time.Parse(time.RFC3339Nano, c.Timestamp)
		if ts.IsZero() {
			ts, _ = time.Parse(time.RFC3339, c.Timestamp)
		}
		out = append(out, Breadcrumb{
			Category:  c.Category,
			Message:   c.Message,
			Level:     c.Level,
			Timestamp: ts,
		})
	}
	return out
}

type rawCrumb struct {
	Category  string `json:"category"`
	Message   string `json:"message"`
	Level     string `json:"level"`
	Timestamp string `json:"timestamp"`
}

func trimFrames(frames []Frame, max int) []Frame {
	if len(frames) <= max {
		return frames
	}
	return frames[:max]
}

func trimBreadcrumbs(crumbs []Breadcrumb, max int) []Breadcrumb {
	if len(crumbs) <= max {
		return crumbs
	}
	start := len(crumbs) - max
	return crumbs[start:]
}
