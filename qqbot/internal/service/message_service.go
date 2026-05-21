package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"qqbot/internal/domain"
	"qqbot/internal/entity"
	"qqbot/internal/repository"
)

type MessageService struct {
	messageRepo *repository.MessageRepository
}

func NewMessageService(messageRepo *repository.MessageRepository) *MessageService {
	fmt.Println("[MessageService] initialized")
	return &MessageService{messageRepo: messageRepo}
}

func (s *MessageService) SaveIncomingMessage(ctx context.Context, event domain.OneBotEvent, rawBody []byte) error {
	selfID := strconv.FormatInt(event.SelfID, 10)
	messageID := strconv.FormatInt(event.MessageID, 10)

	exists, err := s.messageRepo.ExistsByMessageID(ctx, selfID, messageID)
	fmt.Println("[MessageService] ExistsByMessageID called, exists =", exists)
	if err != nil {
		return fmt.Errorf("check message exists: %w", err)
	}
	if exists {
		fmt.Println("[MessageService] duplicate message skipped, messageID =", messageID)
		return nil
	}

	groupID := ""
	if event.GroupID != 0 {
		groupID = strconv.FormatInt(event.GroupID, 10)
	}

	senderNickname := event.Sender.Nickname
	if senderNickname == "" {
		senderNickname = event.Sender.Card
	}

	message := &entity.Message{
		SelfID:         selfID,
		MessageID:      messageID,
		MessageType:    event.MessageType,
		GroupID:        groupID,
		UserID:         strconv.FormatInt(event.UserID, 10),
		SenderNickname: senderNickname,
		RawMessage:     event.RawMessage,
		MessageText:    event.RawMessage,
		RawEvent:       string(rawBody),
		MessageTime:    time.Unix(event.Time, 0),
	}

	if err := s.messageRepo.Insert(ctx, message); err != nil {
		return fmt.Errorf("insert message: %w", err)
	}
	fmt.Println("[MessageService] SaveIncomingMessage success, messageID =", messageID)
	return nil
}
