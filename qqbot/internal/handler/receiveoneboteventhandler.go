package handler

import (
	"fmt"
	"io"
	"net/http"

	"qqbot/internal/logic"
	"qqbot/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ReceiveOneBotEventHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[ReceiveOneBotEventHandler] receive request")

		body, err := io.ReadAll(r.Body)
		fmt.Println("[ReceiveOneBotEventHandler] io.ReadAll called, bytes =", len(body))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewReceiveOneBotEventLogic(r.Context(), svcCtx)
		fmt.Println("[ReceiveOneBotEventHandler] logic created")

		resp, err := l.ReceiveOneBotEvent(body)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
