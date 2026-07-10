package onebot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

type CommonResp struct {
	Status  string          `json:"status"`
	RetCode int             `json:"retcode"`
	Msg     string          `json:"msg"`
	Wording string          `json:"wording"`
	Data    json.RawMessage `json:"data"`
}

func NewClient(baseURL string, token string) *Client {
	fmt.Println("[OneBotClient] initialized, baseURL =", baseURL)
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) Call(ctx context.Context, action string, req any, respData any) error {
	body := []byte("{}")
	if req != nil {
		var err error
		body, err = json.Marshal(req)
		if err != nil {
			return fmt.Errorf("marshal onebot request: %w", err)
		}
	}

	url := c.baseURL + "/" + action
	fmt.Println("[OneBotClient] call action =", action)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("new onebot request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.token)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("call onebot action %s: %w", action, err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return fmt.Errorf("read onebot response: %w", err)
	}
	fmt.Println("[OneBotClient] response body =", string(respBody))

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return fmt.Errorf("onebot action %s http status %d: %s", action, httpResp.StatusCode, string(respBody))
	}

	var commonResp CommonResp
	if err := json.Unmarshal(respBody, &commonResp); err != nil {
		return fmt.Errorf("unmarshal onebot common response: %w", err)
	}
	if commonResp.Status != "" && commonResp.Status != "ok" {
		return fmt.Errorf("onebot action %s failed, status=%s retcode=%d msg=%s wording=%s", action, commonResp.Status, commonResp.RetCode, commonResp.Msg, commonResp.Wording)
	}
	if respData == nil || len(commonResp.Data) == 0 || string(commonResp.Data) == "null" {
		return nil
	}
	if err := json.Unmarshal(commonResp.Data, respData); err != nil {
		return fmt.Errorf("unmarshal onebot data: %w", err)
	}
	return nil
}
