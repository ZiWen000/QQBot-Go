package domain

type OneBotEvent struct {
	Time        int64        `json:"time"`
	SelfID      int64        `json:"self_id"`
	PostType    string       `json:"post_type"`
	MessageType string       `json:"message_type"`
	SubType     string       `json:"sub_type"`
	MessageID   int64        `json:"message_id"`
	GroupID     int64        `json:"group_id"`
	UserID      int64        `json:"user_id"`
	RawMessage  string       `json:"raw_message"`
	Message     interface{}  `json:"message"`
	Sender      OneBotSender `json:"sender"`
}

type OneBotSender struct {
	UserID   int64  `json:"user_id"`
	Nickname string `json:"nickname"`
	Card     string `json:"card"`
	Role     string `json:"role"`
}
