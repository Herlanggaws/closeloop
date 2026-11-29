package llmrouter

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

// Client speaks the standard OpenAI-compatible /v1/chat/completions protocol supported by
// 9router, KeiRouter, OmniRouter, OpenRouter, LiteLLM, and direct providers.
type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

type Config struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func New(cfg Config) *Client {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	httpClient := cfg.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 2 * time.Minute}
	}
	return &Client{
		BaseURL: base,
		APIKey:  strings.TrimSpace(cfg.APIKey),
		HTTP:    httpClient,
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.APIKey != ""
}

type FileSnippet struct {
	Path    string `json:"path"`
	Summary string `json:"summary"`
	Content string `json:"content,omitempty"`
}

type GenerateFixInput struct {
	Model           string
	PlanTierLabel   string
	RepoFullName    string
	BaseBranch      string
	GitFlowBranch   string
	TicketID        string
	TicketType      string
	TicketTitle     string
	ReportURL       string
	ReportSelector  string
	AppSummary      string
	BusinessRules   string
	OffLimits       string
	VerifyCommand   string
	MatchedFiles    []FileSnippet
	DefaultCostCent int
}

type GeneratedFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type GenerateFixOutput struct {
	ModelUsed          string          `json:"model_used"`
	Explanation        string          `json:"explanation"`
	SequenceDiagram    string          `json:"sequence_diagram"`
	AcceptanceCriteria string          `json:"acceptance_criteria"`
	UnitTestProof      string          `json:"unit_test_proof"`
	SmokeTestProof     string          `json:"smoke_test_proof"`
	Files              []GeneratedFile `json:"files"`
	NeedsReroute       bool            `json:"needs_reroute"`
	SuggestedRepo      string          `json:"suggested_repo"`
	RerouteReason      string          `json:"reroute_reason"`
	PromptTokens       int             `json:"prompt_tokens"`
	CompletionTokens   int             `json:"completion_tokens"`
	CostCents          int             `json:"cost_cents"`
}

func (c *Client) GenerateFix(ctx context.Context, in GenerateFixInput) (GenerateFixOutput, error) {
	if !c.Enabled() {
		return GenerateFixOutput{}, fmt.Errorf("llm router api key not configured")
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		model = "claude-sonnet-4-5"
	}

	systemPrompt := `You are Saidloop Auto PR, an autonomous senior software engineer.
You receive:
1. The repository's confirmed App Brief & Business Rules (written by the product owner).
2. Strict Off-Limits Areas that you MUST NEVER modify.
3. Matched code files from the repository's hybrid Vector + Route index.
4. The bug or feature ticket reported by a user.

Respond ONLY with a valid JSON object matching this exact schema:
{
  "explanation": "Plain-English explanation of what you changed and why",
  "sequence_diagram": "sequenceDiagram\n    participant User\n    ...",
  "acceptance_criteria": "- [x] Criterion 1\n- [x] Criterion 2",
  "unit_test_proof": "PASS: unit test assertion summary",
  "smoke_test_proof": "PASS: smoke test verification summary",
  "files": [
    {"path": "relative/path/to/file", "content": "full updated file content"}
  ],
  "needs_reroute": false,
  "suggested_repo": "",
  "reroute_reason": ""
}`

	userPayload, _ := json.MarshalIndent(map[string]any{
		"repo":             in.RepoFullName,
		"base_branch":      in.BaseBranch,
		"git_flow_branch":  in.GitFlowBranch,
		"plan_tier":        in.PlanTierLabel,
		"ticket_id":        in.TicketID,
		"ticket_type":      in.TicketType,
		"ticket_title":     in.TicketTitle,
		"report_url":       in.ReportURL,
		"report_selector":  in.ReportSelector,
		"app_summary":      in.AppSummary,
		"business_rules":   in.BusinessRules,
		"off_limits":       in.OffLimits,
		"verify_command":   in.VerifyCommand,
		"matched_files":    in.MatchedFiles,
	}, "", "  ")

	reqBody := map[string]any{
		"model":       model,
		"temperature": 0.1,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": string(userPayload)},
		},
	}
	rawReq, err := json.Marshal(reqBody)
	if err != nil {
		return GenerateFixOutput{}, err
	}

	endpoint := c.BaseURL
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawReq))
	if err != nil {
		return GenerateFixOutput{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://saidloop.com")
	req.Header.Set("X-Title", "Saidloop Auto PR")

	res, err := c.HTTP.Do(req)
	if err != nil {
		return GenerateFixOutput{}, err
	}
	defer res.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if res.StatusCode >= 300 {
		return GenerateFixOutput{}, fmt.Errorf("llm router status %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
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
			TotalCostUSD     float64 `json:"total_cost"`
			CostUSD          float64 `json:"cost"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return GenerateFixOutput{}, fmt.Errorf("decode llm router response: %w", err)
	}
	if len(envelope.Choices) == 0 {
		return GenerateFixOutput{}, fmt.Errorf("llm router returned no choices")
	}

	rawContent := extractJSONObject(envelope.Choices[0].Message.Content)
	var out GenerateFixOutput
	if err := json.Unmarshal([]byte(rawContent), &out); err != nil {
		return GenerateFixOutput{}, fmt.Errorf("parse llm fix json: %w", err)
	}
	out.ModelUsed = model
	if strings.TrimSpace(envelope.Model) != "" {
		out.ModelUsed = strings.TrimSpace(envelope.Model)
	}
	out.PromptTokens = envelope.Usage.PromptTokens
	out.CompletionTokens = envelope.Usage.CompletionTokens

	costUSD := envelope.Usage.TotalCostUSD
	if costUSD <= 0 {
		costUSD = envelope.Usage.CostUSD
	}
	if costUSD > 0 {
		out.CostCents = int(math.Max(1, math.Round(costUSD*100)))
	} else {
		out.CostCents = EstimateCostCents(model, out.PromptTokens, out.CompletionTokens, in.DefaultCostCent)
	}
	return out, nil
}

// EstimateCostCents calculates the run cost in cents based on model tier pricing when the router
// does not return an explicit USD cost field.
func EstimateCostCents(model string, promptTokens, completionTokens, fallbackCents int) int {
	if promptTokens == 0 && completionTokens == 0 {
		if fallbackCents > 0 {
			return fallbackCents
		}
		return 25
	}
	m := strings.ToLower(model)
	// Per-1M token rates in cents:
	inRateCentsPer1M := 300.0   // $3.00 / 1M default (Sonnet / GPT-4o tier)
	outRateCentsPer1M := 1500.0 // $15.00 / 1M default
	switch {
	case strings.Contains(m, "opus") || strings.Contains(m, "o1") || strings.Contains(m, "gpt-4.5") || strings.Contains(m, "pro"):
		inRateCentsPer1M = 1500.0  // $15 / 1M
		outRateCentsPer1M = 7500.0 // $75 / 1M
	case strings.Contains(m, "haiku") || strings.Contains(m, "mini") || strings.Contains(m, "flash"):
		inRateCentsPer1M = 80.0   // $0.80 / 1M
		outRateCentsPer1M = 400.0 // $4.00 / 1M
	}
	cents := (float64(promptTokens)*inRateCentsPer1M + float64(completionTokens)*outRateCentsPer1M) / 1_000_000.0
	if cents < float64(fallbackCents) && fallbackCents > 0 {
		return fallbackCents
	}
	return int(math.Max(1, math.Ceil(cents)))
}

func extractJSONObject(s string) string {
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

