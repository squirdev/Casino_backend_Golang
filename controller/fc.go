package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type FCController struct {
}

func (that *FCController) GetBalance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FC", platform.FCGetBalance(ctx))
}

func (that *FCController) BetNInfo(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FC", platform.FCBetNInfo(ctx))
}

func (that *FCController) CancelBetNInfo(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FC", platform.FCCancelBetNInfo(ctx))
}

func (that *FCController) Bet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FC", platform.FCBet(ctx))
}

func (that *FCController) Settle(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FC", platform.FCSettle(ctx))
}

func (that *FCController) CancelBet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FC", platform.FCCancelBet(ctx))
}

func (that *FCController) EventSettle(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FC", platform.FCEventSettle(ctx))
}

func (that *FCController) FreeSpinBetNInfo(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FC", platform.FCFreeSpinBetNInfo(ctx))
}
