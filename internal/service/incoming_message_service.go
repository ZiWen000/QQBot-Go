package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"qqbot/internal/bot"
	"qqbot/internal/entity"
	"qqbot/internal/onebot"
	"qqbot/internal/repository"
)

type IncomingMessageService struct {
	messageRepo *repository.MessageRepository
	dispatcher  *bot.Dispatcher
}

type IncomingMessageResult struct {
	Status  string
	Replied bool
}

func NewIncomingMessageService(messageRepo *repository.MessageRepository, dispatcher *bot.Dispatcher) *IncomingMessageService {
	fmt.Println("[IncomingMessageService] initialized")
	return &IncomingMessageService{messageRepo: messageRepo, dispatcher: dispatcher}
}

func (s *IncomingMessageService) Handle(ctx context.Context, event onebot.Event, rawEvent []byte) (*IncomingMessageResult, error) {
	message, err := eventToMessageDO(event, rawEvent)
	if err != nil {
		return nil, err
	}

	inserted, err := s.messageRepo.InsertOrIgnore(ctx, message)
	if err != nil {
		return nil, fmt.Errorf("insert incoming message: %w", err)
	}
	if !inserted {
		fmt.Println("[IncomingMessageService] duplicate event ignored, messageID =", event.MessageID)
		return &IncomingMessageResult{Status: "duplicate"}, nil
	}
	fmt.Println("[IncomingMessageService] incoming message saved, messageID =", event.MessageID)

	dispatchResult, err := s.dispatcher.Handle(ctx, event)
	if err != nil {
		fmt.Println("[IncomingMessageService] dispatcher failed, messageID =", event.MessageID, "err =", err)
		return &IncomingMessageResult{Status: "reply_failed"}, nil
	}
	return &IncomingMessageResult{
		Status:  dispatchResult.Status,
		Replied: dispatchResult.Replied,
	}, nil
}

func eventToMessageDO(event onebot.Event, rawEvent []byte) (*entity.MessageDO, error) {
	if event.SelfID == 0 {
		return nil, fmt.Errorf("self_id is required")
	}
	if event.MessageID == 0 {
		return nil, fmt.Errorf("message_id is required")
	}
	if event.MessageType != "private" && event.MessageType != "group" {
		return nil, fmt.Errorf("unsupported message_type %q", event.MessageType)
	}

	messageTime := time.Now()
	if event.Time > 0 {
		messageTime = time.Unix(event.Time, 0)
	}
	messageSeq := ""
	if event.MessageSeq != 0 {
		messageSeq = strconv.FormatInt(event.MessageSeq, 10)
	}
	groupID := ""
	targetID := strconv.FormatInt(event.UserID, 10)
	if event.GroupID != 0 {
		groupID = strconv.FormatInt(event.GroupID, 10)
		targetID = groupID
	}

	text := event.PlainText()
	return &entity.MessageDO{
		SelfID:         strconv.FormatInt(event.SelfID, 10),
		MessageID:      strconv.FormatInt(event.MessageID, 10),
		MessageSeq:     messageSeq,
		MessageType:    event.MessageType,
		GroupID:        groupID,
		UserID:         strconv.FormatInt(event.UserID, 10),
		TargetID:       targetID,
		SenderNickname: event.SenderDisplayName(),
		RawMessage:     event.RawMessage,
		MessageText:    text,
		RawEvent:       string(rawEvent),
		MessageTime:    messageTime,
		SourceType:     "event",
	}, nil
}
