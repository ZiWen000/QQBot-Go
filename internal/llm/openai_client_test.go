package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOpenAIClientChat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization header %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices":[{"message":{"role":"assistant","content":"测试回复"}}],
			"usage":{"prompt_tokens":12,"completion_tokens":4}
		}`))
	}))
	defer server.Close()

	client := NewOpenAIClient(server.URL+"/v1", "test-key", "test-model", time.Second)
	result, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "你好"}})
	if err != nil {
		t.Fatalf("chat returned error: %v", err)
	}
	if result.Content != "测试回复" {
		t.Fatalf("unexpected content %q", result.Content)
	}
	if result.PromptTokens != 12 || result.CompletionTokens != 4 {
		t.Fatalf("unexpected token usage: %+v", result)
	}
}

func TestOpenAIClientRequiresConfiguration(t *testing.T) {
	client := NewOpenAIClient("", "", "", time.Second)
	if err := client.Ready(); err == nil {
		t.Fatal("expected incomplete configuration error")
	}
}
