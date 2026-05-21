package entity

import "time"

type Message struct {
	ID             int64     `gorm:"column:id;primaryKey"`
	SelfID         string    `gorm:"column:self_id"`
	MessageID      string    `gorm:"column:message_id"`
	MessageType    string    `gorm:"column:message_type"`
	GroupID        string    `gorm:"column:group_id"`
	UserID         string    `gorm:"column:user_id"`
	SenderNickname string    `gorm:"column:sender_nickname"`
	RawMessage     string    `gorm:"column:raw_message"`
	MessageText    string    `gorm:"column:message_text"`
	RawEvent       string    `gorm:"column:raw_event"`
	MessageTime    time.Time `gorm:"column:message_time"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (Message) TableName() string {
	return "message"
}
