package omniroute

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

const DefaultBaseURL = "http://127.0.0.1:20128/v1"

// Config configures a connection to an OmniRoute (or any OpenAI-compatible) LLM gateway.
type Config struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

// Client talks to OmniRoute over its OpenAI-compatible HTTP API (/v1/models, /v1/chat/completions).
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// New creates an OmniRoute client. When APIKey is empty, Enabled() returns false.
func New(cfg Config) *Client {
	base := normalizeBaseURL(cfg.BaseURL)
	httpClient := cfg.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 2 * time.Minute}
	}
	return &Client{
		baseURL: base,
		apiKey:  strings.TrimSpace(cfg.APIKey),
		http:    httpClient,
	}
}

func normalizeBaseURL(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if base == "" {
		return DefaultBaseURL
	}
	base = strings.TrimSuffix(base, "/chat/completions")
	base = strings.TrimSuffix(base, "/models")
	return strings.TrimRight(base, "/")
}

// BaseURL returns the normalized base URL (without trailing slash).
func (c *Client) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

// Enabled reports whether the client has an API key configured.
func (c *Client) Enabled() bool {
	return c != nil && c.baseURL != "" && c.apiKey != ""
}

// Model represents one model or alias exposed by OmniRoute's /v1/models endpoint.
type Model struct {
	ID      string `json:"id"`
	OwnedBy string `json:"owned_by,omitempty"`
}

// ListModels queries GET {baseURL}/models to verify connectivity and discover available models.
func (c *Client) ListModels(ctx context.Context) ([]Model, error) {
	if !c.Enabled() {
		return nil, fmt.Errorf("omniroute api key not configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/models", nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req, false)

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("omniroute models status %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	var envelope struct {
		Data []Model `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode omniroute models: %w", err)
	}
	if envelope.Data == nil {
		return []Model{}, nil
	}
	return envelope.Data, nil
}

// Message is one chat turn sent to /v1/chat/completions.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest holds parameters for POST {baseURL}/chat/completions.
type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature *float64  `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

// Usage reports token counts and optional cost returned by OmniRoute.
type Usage struct {
	PromptTokens     int     `json:"prompt_tokens"`
	CompletionTokens int     `json:"completion_tokens"`
	TotalTokens      int     `json:"total_tokens"`
	CostUSD          float64 `json:"cost_usd,omitempty"`
	CostCents        int     `json:"cost_cents"`
}

// ChatResponse is the parsed result of a /v1/chat/completions call.
type ChatResponse struct {
	Model   string `json:"model"`
	Content string `json:"content"`
	Usage   Usage  `json:"usage"`
}

// Chat sends a chat completion request to OmniRoute.
func (c *Client) Chat(ctx context.Context, in ChatRequest) (ChatResponse, error) {
	if !c.Enabled() {
		return ChatResponse{}, fmt.Errorf("omniroute api key not configured")
	}
	if strings.TrimSpace(in.Model) == "" {
		return ChatResponse{}, fmt.Errorf("omniroute model is required")
	}
	if len(in.Messages) == 0 {
		return ChatResponse{}, fmt.Errorf("omniroute messages are required")
	}

	rawReq, err := json.Marshal(in)
	if err != nil {
		return ChatResponse{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(rawReq))
	if err != nil {
		return ChatResponse{}, err
	}
	c.setHeaders(req, true)

	res, err := c.http.Do(req)
	if err != nil {
		return ChatResponse{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return ChatResponse{}, err
	}
	if res.StatusCode >= 300 {
		return ChatResponse{}, fmt.Errorf("omniroute chat status %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	var envelope struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int     `json:"prompt_tokens"`
			CompletionTokens int     `json:"completion_tokens"`
			TotalTokens      int     `json:"total_tokens"`
			TotalCostUSD     float64 `json:"total_cost"`
			CostUSD          float64 `json:"cost"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return ChatResponse{}, fmt.Errorf("decode omniroute chat response: %w", err)
	}
	if len(envelope.Choices) == 0 {
		return ChatResponse{}, fmt.Errorf("omniroute returned no choices")
	}

	modelUsed := strings.TrimSpace(envelope.Model)
	if modelUsed == "" {
		modelUsed = strings.TrimSpace(in.Model)
	}
	costUSD := envelope.Usage.TotalCostUSD
	if costUSD <= 0 {
		costUSD = envelope.Usage.CostUSD
	}
	costCents := 0
	if costUSD > 0 {
		costCents = int(math.Max(1, math.Round(costUSD*100)))
	} else if envelope.Usage.PromptTokens > 0 || envelope.Usage.CompletionTokens > 0 {
		costCents = EstimateCostCents(modelUsed, envelope.Usage.PromptTokens, envelope.Usage.CompletionTokens, 0)
	}

	return ChatResponse{
		Model:   modelUsed,
		Content: envelope.Choices[0].Message.Content,
		Usage: Usage{
			PromptTokens:     envelope.Usage.PromptTokens,
			CompletionTokens: envelope.Usage.CompletionTokens,
			TotalTokens:      envelope.Usage.TotalTokens,
			CostUSD:          costUSD,
			CostCents:        costCents,
		},
	}, nil
}

func (c *Client) setHeaders(req *http.Request, hasBody bool) {
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("HTTP-Referer", "https://saidloop.com")
	req.Header.Set("X-Title", "Saidloop")
}

// EstimateCostCents estimates run cost in cents from token usage when the gateway omits USD cost.
func EstimateCostCents(model string, promptTokens, completionTokens, fallbackCents int) int {
	if promptTokens == 0 && completionTokens == 0 {
		return fallbackCents
	}
	m := strings.ToLower(model)
	inRateCentsPer1M := 300.0
	outRateCentsPer1M := 1500.0
	switch {
	case strings.Contains(m, "opus") || strings.Contains(m, "o1") || strings.Contains(m, "o3") || strings.Contains(m, "fable") || strings.Contains(m, "pro"):
		inRateCentsPer1M = 1500.0
		outRateCentsPer1M = 7500.0
	case strings.Contains(m, "haiku") || strings.Contains(m, "mini") || strings.Contains(m, "flash"):
		inRateCentsPer1M = 80.0
		outRateCentsPer1M = 400.0
	}
	cents := (float64(promptTokens)*inRateCentsPer1M + float64(completionTokens)*outRateCentsPer1M) / 1_000_000.0
	if fallbackCents > 0 && cents < float64(fallbackCents) {
		return fallbackCents
	}
	return int(math.Max(1, math.Ceil(cents)))
}

// ExtractJSONObject strips markdown fences or reasoning preamble around a JSON object.
func ExtractJSONObject(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx >= 0 {
			s = s[idx+1:]
		}
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
		s = strings.TrimSpace(s)
	}
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

