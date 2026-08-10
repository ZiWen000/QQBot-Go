package logic

import (
	"context"
	"fmt"
	"strings"

	"qqbot/internal/svc"
	"qqbot/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReplyModeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReplyModeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplyModeLogic {
	fmt.Println("[ReplyModeLogic] created")
	return &ReplyModeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReplyModeLogic) Get() (*types.CommonResp, error) {
	mode, err := l.svcCtx.ReplyModeSvc.Get(l.ctx)
	if err != nil {
		return nil, err
	}
	return &types.CommonResp{
		Code: 0,
		Msg:  "success",
		Data: types.ReplyModeData{Mode: string(mode)},
	}, nil
}

func (l *ReplyModeLogic) Set(req *types.SetReplyModeReq, actor string) (*types.CommonResp, error) {
	modeValue := strings.TrimSpace(req.Mode)
	if modeValue == "" {
		return nil, fmt.Errorf("mode is required")
	}
	mode, err := l.svcCtx.ReplyModeSvc.Set(l.ctx, modeValue, actor)
	if err != nil {
		return nil, err
	}
	return &types.CommonResp{
		Code: 0,
		Msg:  "success",
		Data: types.ReplyModeData{Mode: string(mode)},
	}, nil
}
