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

func (r *MessageRepository) InsertOrIgnore(ctx context.Context, message *entity.MessageDO) (bool, error) {
	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "self_id"}, {Name: "message_id"}},
			DoNothing: true,
		}).
		Create(message)
	if result.Error != nil {
		return false, result.Error
	}

	inserted := result.RowsAffected > 0
	fmt.Println("[MessageRepository] InsertOrIgnore called, messageID =", message.MessageID, "inserted =", inserted)
	return inserted, nil
}

func (r *MessageRepository) ListRecentContext(
	ctx context.Context,
	selfID string,
	messageType string,
	targetID string,
	groupID string,
	limit int,
) ([]entity.MessageDO, error) {
	if limit <= 0 {
		return nil, nil
	}

	query := r.db.WithContext(ctx).
		Where("self_id = ? and message_type = ?", selfID, messageType)
	if messageType == "group" {
		query = query.Where("group_id = ?", groupID)
	} else {
		query = query.Where("target_id = ?", targetID)
	}

	var messages []entity.MessageDO
	if err := query.Order("message_time desc, id desc").Limit(limit).Find(&messages).Error; err != nil {
		return nil, err
	}
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	fmt.Println("[MessageRepository] ListRecentContext called, messageType =", messageType, "count =", len(messages))
	return messages, nil
}
