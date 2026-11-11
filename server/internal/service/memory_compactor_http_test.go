package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"qingzhou/server/internal/model"
)

func TestSummarizeMemoryUsesWorldModelOverrideAndConfiguredAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path=%s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("authorization=%q", got)
		}
		var body struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if body.Model != "world-model" {
			t.Errorf("model=%q, want world-model", body.Model)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"已保存的角色记忆摘要"}}]}`))
	}))
	defer server.Close()

	settings := &model.Settings{BaseURL: server.URL, APIKey: "test-key", Model: "global-model"}
	got, err := NewLLMService().SummarizeMemory(context.Background(), settings, "world-model", "旧摘要", []string{"一段旧记忆"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "已保存的角色记忆摘要" {
		t.Fatalf("summary=%q", got)
	}
}

func TestSummarizeMemoryRejectsMissingModelConfiguration(t *testing.T) {
	_, err := NewLLMService().SummarizeMemory(context.Background(), &model.Settings{MockMode: true}, "", "", nil)
	if err == nil {
		t.Fatal("expected summarization to fail without an active model configuration")
	}
}
