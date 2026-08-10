package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

type OpenAIClient struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

type chatCompletionsReq struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type chatCompletionsResp struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func NewOpenAIClient(baseURL string, apiKey string, model string, timeout time.Duration) *OpenAIClient {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	fmt.Println("[OpenAIClient] initialized, baseURL =", baseURL, "model =", model)
	return &OpenAIClient{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:  strings.TrimSpace(apiKey),
		model:   strings.TrimSpace(model),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *OpenAIClient) Model() string {
	return c.model
}

func (c *OpenAIClient) Ready() error {
	if c.baseURL == "" {
		return fmt.Errorf("AI.BaseURL is required")
	}
	if c.model == "" {
		return fmt.Errorf("AI.Model is required")
	}
	return nil
}

func (c *OpenAIClient) Chat(ctx context.Context, messages []Message) (*ChatResult, error) {
	if err := c.Ready(); err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return nil, fmt.Errorf("AI messages are empty")
	}

	body, err := json.Marshal(chatCompletionsReq{Model: c.model, Messages: messages})
	if err != nil {
		return nil, fmt.Errorf("marshal AI request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create AI request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	fmt.Println("[OpenAIClient] Chat request started, model =", c.model, "messages =", len(messages))
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call AI API: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, fmt.Errorf("read AI response: %w", err)
	}
	fmt.Println("[OpenAIClient] Chat response received, status =", resp.StatusCode)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("AI API status %d: %s", resp.StatusCode, truncateForError(string(respBody)))
	}

	var result chatCompletionsResp
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal AI response: %w", err)
	}
	if result.Error != nil {
		return nil, fmt.Errorf("AI API error: %s", result.Error.Message)
	}
	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("AI API returned no choices")
	}

	content := strings.TrimSpace(result.Choices[0].Message.Content)
	if content == "" {
		return nil, fmt.Errorf("AI API returned empty content")
	}

	promptTokens := result.Usage.PromptTokens
	if promptTokens == 0 {
		promptTokens = estimateTokens(messages)
	}
	completionTokens := result.Usage.CompletionTokens
	if completionTokens == 0 {
		completionTokens = max(1, utf8.RuneCountInString(content)/4)
	}

	return &ChatResult{
		Content:          content,
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
	}, nil
}

func estimateTokens(messages []Message) int {
	runes := 0
	for _, message := range messages {
		runes += utf8.RuneCountInString(message.Content)
	}
	return max(1, runes/4)
}

func truncateForError(value string) string {
	const maxRunes = 1000
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[:maxRunes])
}
