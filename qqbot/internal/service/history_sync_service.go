package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"qqbot/internal/entity"
	"qqbot/internal/onebot"
	"qqbot/internal/repository"
)

type HistorySyncService struct {
	onebotClient *onebot.Client
	messageRepo  *repository.MessageRepository
}

type historySender struct {
	Nickname string `json:"nickname"`
	Card     string `json:"card"`
}

func NewHistorySyncService(onebotClient *onebot.Client, messageRepo *repository.MessageRepository) *HistorySyncService {
	fmt.Println("[HistorySyncService] initialized")
	return &HistorySyncService{
		onebotClient: onebotClient,
		messageRepo:  messageRepo,
	}
}

func (s *HistorySyncService) SyncFriendHistory(ctx context.Context, userID string, count int) (int, error) {
	fmt.Println("[HistorySyncService] start sync friend history, userID =", userID, "count =", count)

	loginInfo, err := s.onebotClient.GetLoginInfo(ctx)
	if err != nil {
		return 0, fmt.Errorf("get login info: %w", err)
	}
	fmt.Println("[HistorySyncService] GetLoginInfo called, selfID =", loginInfo.UserID)

	messages, err := s.onebotClient.GetFriendMsgHistory(ctx, userID, "0", count, false)
	if err != nil {
		return 0, fmt.Errorf("get friend msg history: %w", err)
	}
	fmt.Println("[HistorySyncService] GetFriendMsgHistory called, messages =", len(messages))

	for _, msg := range messages {
		if err := s.saveHistoryMessage(ctx, loginInfo.UserID, "private", userID, "", msg); err != nil {
			return 0, err
		}
	}
	fmt.Println("[HistorySyncService] sync friend history success, count =", len(messages))
	return len(messages), nil
}

func (s *HistorySyncService) SyncGroupHistory(ctx context.Context, groupID string, count int) (int, error) {
	fmt.Println("[HistorySyncService] start sync group history, groupID =", groupID, "count =", count)

	loginInfo, err := s.onebotClient.GetLoginInfo(ctx)
	if err != nil {
		return 0, fmt.Errorf("get login info: %w", err)
	}
	fmt.Println("[HistorySyncService] GetLoginInfo called, selfID =", loginInfo.UserID)

	messages, err := s.onebotClient.GetGroupMsgHistory(ctx, groupID, "0", count, false)
	if err != nil {
		return 0, fmt.Errorf("get group msg history: %w", err)
	}
	fmt.Println("[HistorySyncService] GetGroupMsgHistory called, messages =", len(messages))

	for _, msg := range messages {
		if err := s.saveHistoryMessage(ctx, loginInfo.UserID, "group", groupID, groupID, msg); err != nil {
			return 0, err
		}
	}
	fmt.Println("[HistorySyncService] sync group history success, count =", len(messages))
	return len(messages), nil
}

func (s *HistorySyncService) saveHistoryMessage(ctx context.Context, selfID int64, messageType string, targetID string, groupID string, msg onebot.HistoryMessage) error {
	rawEvent, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal history message: %w", err)
	}

	messageSeq := ""
	if msg.MessageSeq != 0 {
		messageSeq = strconv.FormatInt(msg.MessageSeq, 10)
	}

	message := &entity.MessageDO{
		SelfID:         strconv.FormatInt(selfID, 10),
		MessageID:      strconv.FormatInt(msg.MessageID, 10),
		MessageSeq:     messageSeq,
		MessageType:    messageType,
		GroupID:        groupID,
		UserID:         strconv.FormatInt(msg.UserID, 10),
		TargetID:       targetID,
		SenderNickname: parseSenderNickname(msg.Sender),
		RawMessage:     msg.RawMessage,
		MessageText:    msg.RawMessage,
		RawEvent:       string(rawEvent),
		MessageTime:    time.Unix(msg.Time, 0),
		SourceType:     "history",
	}

	if err := s.messageRepo.InsertIfNotExists(ctx, message); err != nil {
		return fmt.Errorf("insert history message: %w", err)
	}
	fmt.Println("[HistorySyncService] saveHistoryMessage called, messageID =", message.MessageID)
	return nil
}

func parseSenderNickname(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}

	var sender historySender
	if err := json.Unmarshal(raw, &sender); err != nil {
		fmt.Println("[HistorySyncService] parse sender failed, err =", err)
		return ""
	}
	if sender.Nickname != "" {
		return sender.Nickname
	}
	return sender.Card
}
