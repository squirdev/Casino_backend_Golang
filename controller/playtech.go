package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type PlaytechController struct{}

func (that *PlaytechController) Authenticate(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechAuth(ctx))
}

func (that *PlaytechController) Bet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechBet(ctx))
}

func (that *PlaytechController) Gameroundresult(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechBetResult(ctx))
}

func (that *PlaytechController) Getbalance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechGetBalance(ctx))
}

func (that *PlaytechController) Healthcheck(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechHealthcheck(ctx))
}

func (that *PlaytechController) Keepalive(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechKeepalive(ctx))
}

func (that *PlaytechController) Logout(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechLogout(ctx))
}

func (that *PlaytechController) NotifyBonusEvent(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechNotifyBonusEvent(ctx))
}

func (that *PlaytechController) Transferfunds(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playtech", platform.PlaytechTransferFunds(ctx))
}
