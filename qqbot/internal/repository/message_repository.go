package repository

import (
	"context"
	"fmt"

	"qqbot/internal/entity"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MessageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) *MessageRepository {
	fmt.Println("[MessageRepository] initialized")
	return &MessageRepository{db: db}
}

func (r *MessageRepository) ExistsByMessageID(ctx context.Context, selfID string, messageID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Message{}).
		Where("self_id = ? and message_id = ?", selfID, messageID).
		Count(&count).Error
	fmt.Println("[MessageRepository] ExistsByMessageID executed, selfID =", selfID, "messageID =", messageID, "count =", count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *MessageRepository) Insert(ctx context.Context, message *entity.Message) error {
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(message).Error
	fmt.Println("[MessageRepository] Insert executed, messageID =", message.MessageID)
	return err
}
