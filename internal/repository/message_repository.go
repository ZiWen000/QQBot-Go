package repository

import (
	"context"
	"fmt"

	"qqbot/internal/entity"

	"gorm.io/gorm"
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
		Model(&entity.MessageDO{}).
		Where("self_id = ? and message_id = ?", selfID, messageID).
		Count(&count).Error
	fmt.Println("[MessageRepository] ExistsByMessageID executed, selfID =", selfID, "messageID =", messageID, "count =", count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *MessageRepository) Insert(ctx context.Context, message *entity.MessageDO) error {
	err := r.db.WithContext(ctx).Create(message).Error
	fmt.Println("[MessageRepository] Insert called, messageID =", message.MessageID)
	return err
}

func (r *MessageRepository) InsertIfNotExists(ctx context.Context, message *entity.MessageDO) error {
	exists, err := r.ExistsByMessageID(ctx, message.SelfID, message.MessageID)
	fmt.Println("[MessageRepository] ExistsByMessageID called, exists =", exists)
	if err != nil {
		return err
	}
	if exists {
		fmt.Println("[MessageRepository] duplicate message, selfID =", message.SelfID, "messageID =", message.MessageID)
		return nil
	}
	if err := r.Insert(ctx, message); err != nil {
		return err
	}
	fmt.Println("[MessageRepository] InsertIfNotExists success, messageID =", message.MessageID)
	return nil
}
