package onebot

import (
	"context"
	"encoding/json"
	"fmt"
)

type HistoryMessage struct {
	MessageID   int64           `json:"message_id"`
	MessageSeq  int64           `json:"message_seq"`
	Time        int64           `json:"time"`
	MessageType string          `json:"message_type"`
	UserID      int64           `json:"user_id"`
	GroupID     int64           `json:"group_id"`
	RawMessage  string          `json:"raw_message"`
	Message     interface{}     `json:"message"`
	Sender      json.RawMessage `json:"sender"`
}

type MsgHistoryResp struct {
	Messages []HistoryMessage `json:"messages"`
}

type FriendMsgHistoryReq struct {
	UserID       string `json:"user_id"`
	MessageSeq   string `json:"message_seq,omitempty"`
	Count        int    `json:"count"`
	ReverseOrder bool   `json:"reverseOrder,omitempty"`
}

type GroupMsgHistoryReq struct {
	GroupID      string `json:"group_id"`
	MessageSeq   string `json:"message_seq,omitempty"`
	Count        int    `json:"count"`
	ReverseOrder bool   `json:"reverseOrder,omitempty"`
}

func (c *Client) GetFriendMsgHistory(ctx context.Context, userID string, messageSeq string, count int, reverseOrder bool) ([]HistoryMessage, error) {
	req := FriendMsgHistoryReq{
		UserID:       userID,
		MessageSeq:   messageSeq,
		Count:        count,
		ReverseOrder: reverseOrder,
	}
	var resp MsgHistoryResp
	if err := c.Call(ctx, "get_friend_msg_history", req, &resp); err != nil {
		return nil, err
	}
	fmt.Println("[OneBotClient] GetFriendMsgHistory called, userID =", userID, "count =", len(resp.Messages))
	return resp.Messages, nil
}

func (c *Client) GetGroupMsgHistory(ctx context.Context, groupID string, messageSeq string, count int, reverseOrder bool) ([]HistoryMessage, error) {
	req := GroupMsgHistoryReq{
		GroupID:      groupID,
		MessageSeq:   messageSeq,
		Count:        count,
		ReverseOrder: reverseOrder,
	}
	var resp MsgHistoryResp
	if err := c.Call(ctx, "get_group_msg_history", req, &resp); err != nil {
		return nil, err
	}
	fmt.Println("[OneBotClient] GetGroupMsgHistory called, groupID =", groupID, "count =", len(resp.Messages))
	return resp.Messages, nil
}
