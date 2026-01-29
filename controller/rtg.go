package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type RtgController struct{}

func (that *RtgController) GetBalance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "rtg", platform.RtgGetBalance(ctx))
}

func (that *RtgController) PlaceBet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "rtg", platform.RtgPlaceBet(ctx))
}

func (that *RtgController) CancelBet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "rtg", platform.RtgCancelBet(ctx))
}

func (that *RtgController) Settlement(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "rtg", platform.RtgSettlement(ctx))
}
