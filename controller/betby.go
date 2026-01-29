package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type BetbyController struct{}

func (that *BetbyController) Ping(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyPing(ctx))
}

func (that *BetbyController) BetMake(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyBetMake(ctx))
}

func (that *BetbyController) BetCommit(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyBetCommit(ctx))
}

func (that *BetbyController) BetSettlement(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyBetSettlement(ctx))
}

func (that *BetbyController) BetRefund(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyBetCancel(ctx))
}

func (that *BetbyController) BetWin(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyBetWin(ctx))
}

func (that *BetbyController) BetLost(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyBetLost(ctx))
}

func (that *BetbyController) BetDiscard(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyBetDiscard(ctx))
}

func (that *BetbyController) BetRollback(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyBetRollback(ctx))
}

func (that *BetbyController) PlayerSegment(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Betby", platform.BetbyPlayerSegment(ctx))
}
