package types

type CommonResp struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

type SyncFriendHistoryReq struct {
	UserID string `json:"user_id"`
	Count  int    `json:"count"`
}

type SyncGroupHistoryReq struct {
	GroupID string `json:"group_id"`
	Count   int    `json:"count"`
}

type SyncHistoryResp struct {
	SyncedCount int `json:"synced_count"`
}

type SetReplyModeReq struct {
	Mode string `json:"mode"`
}

type ReplyModeData struct {
	Mode string `json:"mode"`
}

type EventHandleData struct {
	Status  string `json:"status"`
	Replied bool   `json:"replied"`
}
