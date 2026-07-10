package handler

import (
	"fmt"
	"net/http"

	"qqbot/internal/logic"
	"qqbot/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetLoginInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[GetLoginInfoHandler] receive request")
		l := logic.NewGetLoginInfoLogic(r.Context(), svcCtx)

		resp, err := l.GetLoginInfo()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func GetFriendListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[GetFriendListHandler] receive request")
		l := logic.NewGetFriendListLogic(r.Context(), svcCtx)

		resp, err := l.GetFriendList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func GetGroupListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[GetGroupListHandler] receive request")
		l := logic.NewGetGroupListLogic(r.Context(), svcCtx)

		resp, err := l.GetGroupList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
