package omniroute

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientDisabledWithoutKey(t *testing.T) {
	c := New(Config{BaseURL: "http://omniroute:20128/v1"})
	if c.Enabled() {
		t.Fatal("expected Enabled() == false when APIKey is empty")
	}
	if _, err := c.ListModels(context.Background()); err == nil {
		t.Fatal("expected error calling ListModels without APIKey")
	}
}

func TestNormalizeBaseURL(t *testing.T) {
	cases := map[string]string{
		"":                                     DefaultBaseURL,
		"http://omniroute:20128/v1/":           "http://omniroute:20128/v1",
		"http://omniroute:20128/v1/chat/completions": "http://omniroute:20128/v1",
		"https://f8c157c0a.saidloop.com/v1/models":   "https://f8c157c0a.saidloop.com/v1",
	}
	for in, want := range cases {
		if got := New(Config{BaseURL: in, APIKey: "k"}).BaseURL(); got != want {
			t.Fatalf("BaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestListModelsAndChat(t *testing.T) {
	var gotModelsAuth, gotChatAuth string
	var gotChatReq ChatRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			gotModelsAuth = r.Header.Get("Authorization")
			_, _ = w.Write([]byte(`{"data":[{"id":"claude-sonnet-4-5","owned_by":"anthropic"},{"id":"gpt-4.1-mini","owned_by":"openai"}]}`))
		case "/v1/chat/completions":
			gotChatAuth = r.Header.Get("Authorization")
			if err := json.NewDecoder(r.Body).Decode(&gotChatReq); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{
				"model": "claude-sonnet-4-5",
				"choices": [{"message": {"content": "{\"ok\":true}"}}],
				"usage": {"prompt_tokens": 1200, "completion_tokens": 400, "total_tokens": 1600, "total_cost": 0.042}
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := New(Config{BaseURL: srv.URL + "/v1", APIKey: "sk-omni-test"})
	models, err := c.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if gotModelsAuth != "Bearer sk-omni-test" {
		t.Fatalf("models auth = %q", gotModelsAuth)
	}
	if len(models) != 2 || models[0].ID != "claude-sonnet-4-5" {
		t.Fatalf("unexpected models: %+v", models)
	}

	temp := 0.1
	resp, err := c.Chat(context.Background(), ChatRequest{
		Model:       "claude-sonnet-4-5",
		Temperature: &temp,
		Messages: []Message{
			{Role: "user", Content: "ping"},
		},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if gotChatAuth != "Bearer sk-omni-test" {
		t.Fatalf("chat auth = %q", gotChatAuth)
	}
	if gotChatReq.Model != "claude-sonnet-4-5" || len(gotChatReq.Messages) != 1 {
		t.Fatalf("unexpected chat req: %+v", gotChatReq)
	}
	if resp.Content != `{"ok":true}` || resp.Usage.CostCents != 4 || resp.Usage.TotalTokens != 1600 {
		t.Fatalf("unexpected chat resp: %+v", resp)
	}
}

func TestExtractJSONObject(t *testing.T) {
	raw := "<think>reasoning</think>\n```json\n{\"summary\":\"fixed\"}\n```"
	if got := ExtractJSONObject(raw); got != `{"summary":"fixed"}` {
		t.Fatalf("ExtractJSONObject = %q", got)
	}
}

