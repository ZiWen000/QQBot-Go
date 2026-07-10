package handler

import (
	"fmt"
	"net/http"

	"qqbot/internal/logic"
	"qqbot/internal/svc"
	"qqbot/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func SyncFriendHistoryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[SyncFriendHistoryHandler] receive request")

		var req types.SyncFriendHistoryReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		fmt.Println("[SyncFriendHistoryHandler] httpx.Parse called, userID =", req.UserID, "count =", req.Count)

		l := logic.NewSyncFriendHistoryLogic(r.Context(), svcCtx)
		resp, err := l.SyncFriendHistory(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func SyncGroupHistoryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[SyncGroupHistoryHandler] receive request")

		var req types.SyncGroupHistoryReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		fmt.Println("[SyncGroupHistoryHandler] httpx.Parse called, groupID =", req.GroupID, "count =", req.Count)

		l := logic.NewSyncGroupHistoryLogic(r.Context(), svcCtx)
		resp, err := l.SyncGroupHistory(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
