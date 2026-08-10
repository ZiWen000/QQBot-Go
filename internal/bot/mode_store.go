package bot

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

const replyModeKey = "qqbot:reply:mode"

type ReplyModeStore struct {
	redisClient *redis.Redis
	defaultMode ReplyMode
}

func NewReplyModeStore(redisClient *redis.Redis, defaultMode ReplyMode) *ReplyModeStore {
	fmt.Println("[ReplyModeStore] initialized, defaultMode =", defaultMode)
	return &ReplyModeStore{redisClient: redisClient, defaultMode: defaultMode}
}

func (s *ReplyModeStore) Get(ctx context.Context) (ReplyMode, error) {
	value, err := s.redisClient.GetCtx(ctx, replyModeKey)
	if err != nil {
		return "", fmt.Errorf("get reply mode from redis: %w", err)
	}
	if value == "" {
		return s.defaultMode, nil
	}

	mode, err := ParseReplyMode(value)
	if err != nil {
		return "", fmt.Errorf("parse stored reply mode: %w", err)
	}
	fmt.Println("[ReplyModeStore] Get called, mode =", mode)
	return mode, nil
}

func (s *ReplyModeStore) Set(ctx context.Context, mode ReplyMode) error {
	if _, err := ParseReplyMode(string(mode)); err != nil {
		return err
	}
	if err := s.redisClient.SetCtx(ctx, replyModeKey, string(mode)); err != nil {
		return fmt.Errorf("set reply mode to redis: %w", err)
	}
	fmt.Println("[ReplyModeStore] Set called, mode =", mode)
	return nil
}
