package handler

import (
	"net/http"

	"qqbot/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/onebot/events",
			Handler: ReceiveOneBotEventHandler(serverCtx),
		},
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/onebot/login-info",
			Handler: GetLoginInfoHandler(serverCtx),
		},
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/onebot/friends",
			Handler: GetFriendListHandler(serverCtx),
		},
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/onebot/groups",
			Handler: GetGroupListHandler(serverCtx),
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/history/friend/sync",
			Handler: SyncFriendHistoryHandler(serverCtx),
		},
		{
			Method:  http.MethodPost,
			Path:    "/api/v1/history/group/sync",
			Handler: SyncGroupHistoryHandler(serverCtx),
		},
		{
			Method:  http.MethodGet,
			Path:    "/api/v1/bot/reply-mode",
			Handler: GetReplyModeHandler(serverCtx),
		},
		{
			Method:  http.MethodPut,
			Path:    "/api/v1/bot/reply-mode",
			Handler: SetReplyModeHandler(serverCtx),
		},
	})
}
