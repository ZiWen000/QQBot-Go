package onebot

import (
	"context"
	"fmt"
)

type FriendInfo struct {
	UserID   int64  `json:"user_id"`
	Nickname string `json:"nickname"`
	Remark   string `json:"remark"`
}

type GroupInfo struct {
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name"`
}

func (c *Client) GetFriendList(ctx context.Context) ([]FriendInfo, error) {
	var resp []FriendInfo
	if err := c.Call(ctx, "get_friend_list", nil, &resp); err != nil {
		return nil, err
	}
	fmt.Println("[OneBotClient] GetFriendList called, count =", len(resp))
	return resp, nil
}

func (c *Client) GetGroupList(ctx context.Context) ([]GroupInfo, error) {
	var resp []GroupInfo
	if err := c.Call(ctx, "get_group_list", nil, &resp); err != nil {
		return nil, err
	}
	fmt.Println("[OneBotClient] GetGroupList called, count =", len(resp))
	return resp, nil
}
