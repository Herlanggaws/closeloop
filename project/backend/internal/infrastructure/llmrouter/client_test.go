package llmrouter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateFix_OpenAICompatibleRouter(t *testing.T) {
	var gotModel, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model": "claude-opus-4-5",
			"choices": [{
				"message": {
					"content": "~~~json\n{\"explanation\":\"Fixed checkout button handler\",\"sequence_diagram\":\"sequenceDiagram\\n    User->>UI: Click\",\"acceptance_criteria\":\"- [x] Works\",\"unit_test_proof\":\"PASS: pnpm test\",\"smoke_test_proof\":\"PASS: smoke\",\"files\":[{\"path\":\"src/components/Btn.tsx\",\"content\":\"export const Btn = () => null;\"}]}\n~~~"
				}
			}],
			"usage": {
				"prompt_tokens": 2000,
				"completion_tokens": 1000,
				"total_cost": 1.35
			}
		}`))
	}))
	defer srv.Close()

	client := New(Config{BaseURL: srv.URL, APIKey: "rk-9router-test"})
	out, err := client.GenerateFix(context.Background(), GenerateFixInput{
		Model:         "claude-opus-4-5",
		PlanTierLabel: "Flagship Reasoning (Business)",
		RepoFullName:  "bear/web",
		BaseBranch:    "dev",
		GitFlowBranch: "fix/checkout-1234",
		TicketID:      "1234",
		TicketType:    "bug",
		TicketTitle:   "Checkout button broken",
	})
	if err != nil {
		t.Fatalf("GenerateFix: %v", err)
	}
	_ = gotModel
	if gotAuth != "Bearer rk-9router-test" {
		t.Fatalf("unexpected auth header %q", gotAuth)
	}
	if out.ModelUsed != "claude-opus-4-5" || out.CostCents != 135 || len(out.Files) != 1 {
		t.Fatalf("unexpected output: %+v", out)
	}
}

