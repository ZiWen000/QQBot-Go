package logic

import (
	"context"
	"fmt"

	"qqbot/internal/svc"
	"qqbot/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetLoginInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetLoginInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLoginInfoLogic {
	fmt.Println("[GetLoginInfoLogic] created")
	return &GetLoginInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetLoginInfoLogic) GetLoginInfo() (*types.CommonResp, error) {
	data, err := l.svcCtx.OneBotClient.GetLoginInfo(l.ctx)
	if err != nil {
		return nil, err
	}
	fmt.Println("[GetLoginInfoLogic] GetLoginInfo called")
	return &types.CommonResp{Code: 0, Msg: "success", Data: data}, nil
}

type GetFriendListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendListLogic {
	fmt.Println("[GetFriendListLogic] created")
	return &GetFriendListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFriendListLogic) GetFriendList() (*types.CommonResp, error) {
	data, err := l.svcCtx.OneBotClient.GetFriendList(l.ctx)
	if err != nil {
		return nil, err
	}
	fmt.Println("[GetFriendListLogic] GetFriendList called, count =", len(data))
	return &types.CommonResp{Code: 0, Msg: "success", Data: data}, nil
}

type GetGroupListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetGroupListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGroupListLogic {
	fmt.Println("[GetGroupListLogic] created")
	return &GetGroupListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetGroupListLogic) GetGroupList() (*types.CommonResp, error) {
	data, err := l.svcCtx.OneBotClient.GetGroupList(l.ctx)
	if err != nil {
		return nil, err
	}
	fmt.Println("[GetGroupListLogic] GetGroupList called, count =", len(data))
	return &types.CommonResp{Code: 0, Msg: "success", Data: data}, nil
}
