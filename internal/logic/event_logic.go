package logic

import (
	"context"
	"encoding/json"
	"fmt"

	"qqbot/internal/onebot"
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

func (l *ReceiveOneBotEventLogic) Receive(rawEvent []byte) (*types.CommonResp, error) {
	var event onebot.Event
	if err := json.Unmarshal(rawEvent, &event); err != nil {
		return nil, fmt.Errorf("parse OneBot event: %w", err)
	}
	fmt.Println(
		"[ReceiveOneBotEventLogic] json.Unmarshal called, postType =",
		event.PostType,
		"messageType =",
		event.MessageType,
		"messageID =",
		event.MessageID,
	)

	if !event.IsMessage() {
		fmt.Println("[ReceiveOneBotEventLogic] non-message event ignored, postType =", event.PostType)
		return &types.CommonResp{Code: 0, Msg: "ignored"}, nil
	}

	result, err := l.svcCtx.IncomingMessageSvc.Handle(l.ctx, event, rawEvent)
	if err != nil {
		return nil, err
	}
	return &types.CommonResp{
		Code: 0,
		Msg:  "success",
		Data: types.EventHandleData{
			Status:  result.Status,
			Replied: result.Replied,
		},
	}, nil
}
