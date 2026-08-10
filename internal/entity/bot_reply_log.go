package entity

import "time"

type BotReplyLogDO struct {
	ID               int64     `gorm:"column:id;primaryKey"`
	SelfID           string    `gorm:"column:self_id"`
	TriggerMessageID string    `gorm:"column:trigger_message_id"`
	MessageType      string    `gorm:"column:message_type"`
	GroupID          string    `gorm:"column:group_id"`
	UserID           string    `gorm:"column:user_id"`
	ReplyMode        string    `gorm:"column:reply_mode"`
	Status           string    `gorm:"column:status"`
	RequestText      string    `gorm:"column:request_text"`
	ReplyText        string    `gorm:"column:reply_text"`
	ErrorMessage     string    `gorm:"column:error_message"`
	DurationMS       int64     `gorm:"column:duration_ms"`
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (BotReplyLogDO) TableName() string {
	return "bot_reply_log"
}
