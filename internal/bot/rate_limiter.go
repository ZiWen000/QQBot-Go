package bot

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

type RateLimiter struct {
	redisClient *redis.Redis
	userLimit   int
	groupLimit  int
}

func NewRateLimiter(redisClient *redis.Redis, userLimit int, groupLimit int) *RateLimiter {
	fmt.Println("[RateLimiter] initialized, userLimit =", userLimit, "groupLimit =", groupLimit)
	return &RateLimiter{
		redisClient: redisClient,
		userLimit:   userLimit,
		groupLimit:  groupLimit,
	}
}

func (l *RateLimiter) AllowPrivate(ctx context.Context, userID string) (bool, error) {
	return l.allow(ctx, "user", userID, l.userLimit)
}

func (l *RateLimiter) AllowGroup(ctx context.Context, userID string, groupID string) (bool, error) {
	userAllowed, err := l.allow(ctx, "user", userID, l.userLimit)
	if err != nil || !userAllowed {
		return userAllowed, err
	}
	return l.allow(ctx, "group", groupID, l.groupLimit)
}

func (l *RateLimiter) allow(ctx context.Context, scope string, id string, limit int) (bool, error) {
	if limit <= 0 {
		return false, fmt.Errorf("%s rate limit must be greater than zero", scope)
	}

	window := time.Now().UTC().Format("200601021504")
	key := fmt.Sprintf("qqbot:rate:%s:%s:%s", scope, id, window)
	count, err := l.redisClient.IncrCtx(ctx, key)
	if err != nil {
		return false, fmt.Errorf("increment %s rate limit: %w", scope, err)
	}
	if count == 1 {
		if err := l.redisClient.ExpireCtx(ctx, key, 120); err != nil {
			return false, fmt.Errorf("expire %s rate limit: %w", scope, err)
		}
	}

	allowed := count <= int64(limit)
	fmt.Println("[RateLimiter] allow checked, scope =", scope, "id =", id, "count =", count, "allowed =", allowed)
	return allowed, nil
}
