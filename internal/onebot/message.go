package onebot

import (
	"context"
	"fmt"
)

type SendMessageResp struct {
	MessageID int64 `json:"message_id"`
}

type sendPrivateMessageReq struct {
	UserID  string `json:"user_id"`
	Message string `json:"message"`
}

type sendGroupMessageReq struct {
	GroupID string        `json:"group_id"`
	Message []sendSegment `json:"message"`
}

type sendSegment struct {
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}

func (c *Client) SendPrivateMessage(ctx context.Context, userID string, text string) (*SendMessageResp, error) {
	req := sendPrivateMessageReq{UserID: userID, Message: text}
	var resp SendMessageResp
	if err := c.Call(ctx, "send_private_msg", req, &resp); err != nil {
		return nil, err
	}
	fmt.Println("[OneBotClient] SendPrivateMessage called, userID =", userID, "messageID =", resp.MessageID)
	return &resp, nil
}

func (c *Client) SendGroupMentionMessage(ctx context.Context, groupID string, userID string, text string) (*SendMessageResp, error) {
	req := sendGroupMessageReq{
		GroupID: groupID,
		Message: []sendSegment{
			{Type: "at", Data: map[string]any{"qq": userID}},
			{Type: "text", Data: map[string]any{"text": " " + text}},
		},
	}
	var resp SendMessageResp
	if err := c.Call(ctx, "send_group_msg", req, &resp); err != nil {
		return nil, err
	}
	fmt.Println("[OneBotClient] SendGroupMentionMessage called, groupID =", groupID, "userID =", userID, "messageID =", resp.MessageID)
	return &resp, nil
}
