package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/closeloop/api/internal/config"
	"github.com/closeloop/api/internal/infrastructure/auth"
	"github.com/closeloop/api/internal/infrastructure/omniroute"
)

func TestAIStatus(t *testing.T) {
	cfg := config.Config{
		JWTSecret:             "test-secret-omniroute",
		OmniRouteDefaultModel: "claude-sonnet-4-5",
	}
	srv := New(cfg, nil, nil, nil)
	router := srv.Router()

	token, err := auth.IssueAccess(cfg.JWTSecret, "user-1", "test@saidloop.com", time.Hour)
	if err != nil {
		t.Fatalf("issue access: %v", err)
	}

	call := func(withAuth bool) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/ai/status", nil)
		if withAuth {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode (%d): %v body=%s", rec.Code, err, rec.Body.String())
		}
		return rec.Code, out
	}

	// 1. Requires authentication.
	if code, _ := call(false); code != 401 {
		t.Fatalf("want 401 without token, got %d", code)
	}

	// 2. Unconfigured when OMNIROUTE_API_KEY is empty.
	code, body := call(true)
	if code != 200 || body["configured"] != false || body["ok"] != false {
		t.Fatalf("unconfigured status: %d %v", code, body)
	}

	// 3. Connected to mock OmniRoute.
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "Bearer sk-omni" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"claude-sonnet-4-5"},{"id":"fable"}]}`))
	}))
	defer mock.Close()

	srv.OmniRoute = omniroute.New(omniroute.Config{
		BaseURL: mock.URL + "/v1",
		APIKey:  "sk-omni",
	})
	code, body = call(true)
	if code != 200 || body["configured"] != true || body["ok"] != true {
		t.Fatalf("connected status: %d %v", code, body)
	}
	models, _ := body["models"].([]any)
	if len(models) != 2 || models[0] != "claude-sonnet-4-5" {
		t.Fatalf("unexpected models: %v", body)
	}

	// 4. Unreachable / rejected key returns ok=false without leaking internal URL or key.
	srv.OmniRoute = omniroute.New(omniroute.Config{
		BaseURL: mock.URL + "/v1",
		APIKey:  "wrong-key",
	})
	code, body = call(true)
	if code != 200 || body["configured"] != true || body["ok"] != false || body["error"] != "omniroute unreachable" {
		t.Fatalf("unreachable status: %d %v", code, body)
	}
}
