package repository

import (
	"context"
	"fmt"

	"qqbot/internal/entity"

	"gorm.io/gorm"
)

type AuditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) *AuditRepository {
	fmt.Println("[AuditRepository] initialized")
	return &AuditRepository{db: db}
}

func (r *AuditRepository) InsertBotReply(ctx context.Context, log *entity.BotReplyLogDO) error {
	err := r.db.WithContext(ctx).Create(log).Error
	fmt.Println("[AuditRepository] InsertBotReply called, triggerMessageID =", log.TriggerMessageID, "status =", log.Status)
	return err
}

func (r *AuditRepository) UpdateBotReplyResult(
	ctx context.Context,
	id int64,
	status string,
	errorMessage string,
	durationMS int64,
) error {
	err := r.db.WithContext(ctx).
		Model(&entity.BotReplyLogDO{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        status,
			"error_message": errorMessage,
			"duration_ms":   durationMS,
		}).Error
	fmt.Println("[AuditRepository] UpdateBotReplyResult called, id =", id, "status =", status)
	return err
}

func (r *AuditRepository) InsertLLMCall(ctx context.Context, log *entity.LLMCallLogDO) error {
	err := r.db.WithContext(ctx).Create(log).Error
	fmt.Println("[AuditRepository] InsertLLMCall called, triggerMessageID =", log.TriggerMessageID, "status =", log.Status)
	return err
}

func (r *AuditRepository) InsertOperation(ctx context.Context, log *entity.OperationAuditLogDO) error {
	err := r.db.WithContext(ctx).Create(log).Error
	fmt.Println("[AuditRepository] InsertOperation called, action =", log.Action, "actor =", log.Actor)
	return err
}
