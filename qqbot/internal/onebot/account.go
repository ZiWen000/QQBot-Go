package onebot

import (
	"context"
	"fmt"
)

type LoginInfo struct {
	UserID   int64  `json:"user_id"`
	Nickname string `json:"nickname"`
}

func (c *Client) GetLoginInfo(ctx context.Context) (*LoginInfo, error) {
	var resp LoginInfo
	if err := c.Call(ctx, "get_login_info", nil, &resp); err != nil {
		return nil, err
	}
	fmt.Println("[OneBotClient] GetLoginInfo called, userID =", resp.UserID)
	return &resp, nil
}
