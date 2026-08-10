package handler

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	"qqbot/internal/logic"
	"qqbot/internal/svc"
	"qqbot/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetReplyModeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[GetReplyModeHandler] receive request")
		if !bearerAuthorized(r, svcCtx.ControlToken, true) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		l := logic.NewReplyModeLogic(r.Context(), svcCtx)
		resp, err := l.Get()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func SetReplyModeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[SetReplyModeHandler] receive request")
		if !bearerAuthorized(r, svcCtx.ControlToken, true) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		var req types.SetReplyModeReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		fmt.Println("[SetReplyModeHandler] httpx.Parse called, mode =", req.Mode)

		l := logic.NewReplyModeLogic(r.Context(), svcCtx)
		resp, err := l.Set(&req, remoteActor(r))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func bearerAuthorized(r *http.Request, token string, localOnlyWhenEmpty bool) bool {
	token = strings.TrimSpace(token)
	if token == "" {
		return !localOnlyWhenEmpty || isLoopbackRequest(r)
	}
	return r.Header.Get("Authorization") == "Bearer "+token
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func remoteActor(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
