package logic

import (
	"context"
	"encoding/json"
	"fmt"

	"qqbot/internal/domain"
	"qqbot/internal/svc"
	"qqbot/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReceiveOneBotEventLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReceiveOneBotEventLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReceiveOneBotEventLogic {
	fmt.Println("[ReceiveOneBotEventLogic] created")
	return &ReceiveOneBotEventLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReceiveOneBotEventLogic) ReceiveOneBotEvent(rawBody []byte) (*types.CommonResp, error) {
	var event domain.OneBotEvent
	if err := json.Unmarshal(rawBody, &event); err != nil {
		fmt.Println("[ReceiveOneBotEventLogic] json.Unmarshal failed, err =", err)
		return nil, fmt.Errorf("unmarshal onebot event: %w", err)
	}
	fmt.Println("[ReceiveOneBotEventLogic] json.Unmarshal called, postType =", event.PostType)

	if event.PostType != "message" {
		fmt.Println("[ReceiveOneBotEventLogic] ignored non-message event, postType =", event.PostType)
		return &types.CommonResp{Code: 0, Msg: "ignored"}, nil
	}

	if err := l.svcCtx.MessageService.SaveIncomingMessage(l.ctx, event, rawBody); err != nil {
		return nil, err
	}
	fmt.Println("[ReceiveOneBotEventLogic] SaveIncomingMessage called")

	return &types.CommonResp{Code: 0, Msg: "success"}, nil
}
