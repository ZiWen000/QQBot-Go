package entity

import "time"

type LLMCallLogDO struct {
	ID               int64     `gorm:"column:id;primaryKey"`
	SelfID           string    `gorm:"column:self_id"`
	TriggerMessageID string    `gorm:"column:trigger_message_id"`
	MessageType      string    `gorm:"column:message_type"`
	GroupID          string    `gorm:"column:group_id"`
	UserID           string    `gorm:"column:user_id"`
	Model            string    `gorm:"column:model"`
	ContextCount     int       `gorm:"column:context_count"`
	Status           string    `gorm:"column:status"`
	PromptTokens     int       `gorm:"column:prompt_tokens"`
	CompletionTokens int       `gorm:"column:completion_tokens"`
	DurationMS       int64     `gorm:"column:duration_ms"`
	ErrorMessage     string    `gorm:"column:error_message"`
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (LLMCallLogDO) TableName() string {
	return "llm_call_log"
}
