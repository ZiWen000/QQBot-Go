package logic

import (
	"context"
	"fmt"
	"strings"

	"qqbot/internal/svc"
	"qqbot/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SyncFriendHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSyncFriendHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SyncFriendHistoryLogic {
	fmt.Println("[SyncFriendHistoryLogic] created")
	return &SyncFriendHistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SyncFriendHistoryLogic) SyncFriendHistory(req *types.SyncFriendHistoryReq) (*types.CommonResp, error) {
	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	count := normalizeCount(req.Count)
	fmt.Println("[SyncFriendHistoryLogic] normalize count =", count)

	syncedCount, err := l.svcCtx.HistorySyncSvc.SyncFriendHistory(l.ctx, userID, count)
	if err != nil {
		return nil, err
	}
	fmt.Println("[SyncFriendHistoryLogic] SyncFriendHistory called, syncedCount =", syncedCount)
	return &types.CommonResp{
		Code: 0,
		Msg:  "success",
		Data: types.SyncHistoryResp{SyncedCount: syncedCount},
	}, nil
}

type SyncGroupHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSyncGroupHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SyncGroupHistoryLogic {
	fmt.Println("[SyncGroupHistoryLogic] created")
	return &SyncGroupHistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SyncGroupHistoryLogic) SyncGroupHistory(req *types.SyncGroupHistoryReq) (*types.CommonResp, error) {
	groupID := strings.TrimSpace(req.GroupID)
	if groupID == "" {
		return nil, fmt.Errorf("group_id is required")
	}
	count := normalizeCount(req.Count)
	fmt.Println("[SyncGroupHistoryLogic] normalize count =", count)

	syncedCount, err := l.svcCtx.HistorySyncSvc.SyncGroupHistory(l.ctx, groupID, count)
	if err != nil {
		return nil, err
	}
	fmt.Println("[SyncGroupHistoryLogic] SyncGroupHistory called, syncedCount =", syncedCount)
	return &types.CommonResp{
		Code: 0,
		Msg:  "success",
		Data: types.SyncHistoryResp{SyncedCount: syncedCount},
	}, nil
}

func normalizeCount(count int) int {
	if count <= 0 {
		return 20
	}
	if count > 100 {
		return 100
	}
	return count
}
