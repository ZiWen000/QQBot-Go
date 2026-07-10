package entity

import "time"

type MessageDO struct {
	ID             int64     `gorm:"column:id;primaryKey"`
	SelfID         string    `gorm:"column:self_id"`
	MessageID      string    `gorm:"column:message_id"`
	MessageSeq     string    `gorm:"column:message_seq"`
	MessageType    string    `gorm:"column:message_type"`
	GroupID        string    `gorm:"column:group_id"`
	UserID         string    `gorm:"column:user_id"`
	TargetID       string    `gorm:"column:target_id"`
	SenderNickname string    `gorm:"column:sender_nickname"`
	RawMessage     string    `gorm:"column:raw_message"`
	MessageText    string    `gorm:"column:message_text"`
	RawEvent       string    `gorm:"column:raw_event"`
	MessageTime    time.Time `gorm:"column:message_time"`
	SourceType     string    `gorm:"column:source_type"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (MessageDO) TableName() string {
	return "message"
}
