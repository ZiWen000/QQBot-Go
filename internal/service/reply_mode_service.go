package service

import (
	"context"
	"fmt"

	"qqbot/internal/bot"
	"qqbot/internal/entity"
	"qqbot/internal/llm"
	"qqbot/internal/repository"
)

type ReplyModeService struct {
	modeStore *bot.ReplyModeStore
	llmClient llm.Client
	auditRepo *repository.AuditRepository
}

func NewReplyModeService(
	modeStore *bot.ReplyModeStore,
	llmClient llm.Client,
	auditRepo *repository.AuditRepository,
) *ReplyModeService {
	fmt.Println("[ReplyModeService] initialized")
	return &ReplyModeService{
		modeStore: modeStore,
		llmClient: llmClient,
		auditRepo: auditRepo,
	}
}

func (s *ReplyModeService) Get(ctx context.Context) (bot.ReplyMode, error) {
	return s.modeStore.Get(ctx)
}

func (s *ReplyModeService) Set(ctx context.Context, modeValue string, actor string) (bot.ReplyMode, error) {
	mode, err := bot.ParseReplyMode(modeValue)
	if err != nil {
		return "", err
	}
	if mode != bot.ReplyModeOff {
		if err := s.llmClient.Ready(); err != nil {
			return "", fmt.Errorf("AI configuration is incomplete: %w", err)
		}
	}

	previousMode, err := s.modeStore.Get(ctx)
	if err != nil {
		return "", err
	}
	if err := s.modeStore.Set(ctx, mode); err != nil {
		return "", err
	}

	audit := &entity.OperationAuditLogDO{
		Action: "set_reply_mode",
		Actor:  actor,
		Detail: fmt.Sprintf("from=%s,to=%s", previousMode, mode),
	}
	if err := s.auditRepo.InsertOperation(ctx, audit); err != nil {
		if rollbackErr := s.modeStore.Set(ctx, previousMode); rollbackErr != nil {
			fmt.Println("[ReplyModeService] rollback reply mode failed, err =", rollbackErr)
		}
		return "", fmt.Errorf("write reply mode audit log: %w", err)
	}

	fmt.Println("[ReplyModeService] Set called, previousMode =", previousMode, "mode =", mode, "actor =", actor)
	return mode, nil
}
