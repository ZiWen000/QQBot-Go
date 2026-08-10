package llm

import "context"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatResult struct {
	Content          string
	PromptTokens     int
	CompletionTokens int
}

type Client interface {
	Chat(ctx context.Context, messages []Message) (*ChatResult, error)
	Model() string
	Ready() error
}
