package handler

import (
	"fmt"
	"io"
	"net/http"

	"qqbot/internal/logic"
	"qqbot/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

const maxEventBodyBytes = 2 << 20

func ReceiveOneBotEventHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[ReceiveOneBotEventHandler] receive request")
		if !bearerAuthorized(r, svcCtx.Config.NapCat.AccessToken, false) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		rawEvent, err := io.ReadAll(io.LimitReader(r.Body, maxEventBodyBytes))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("read OneBot event body: %w", err))
			return
		}
		if len(rawEvent) == 0 {
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("OneBot event body is empty"))
			return
		}
		fmt.Println("[ReceiveOneBotEventHandler] io.ReadAll called, bytes =", len(rawEvent))

		l := logic.NewReceiveOneBotEventLogic(r.Context(), svcCtx)
		resp, err := l.Receive(rawEvent)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
