package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type CQ9Controller struct{}

func (that *CQ9Controller) Check(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9Check(ctx))
}

func (that *CQ9Controller) Balance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9Balance(ctx))
}

func (that *CQ9Controller) Bet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9Bet(ctx))
}

func (that *CQ9Controller) Rollout(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9RollOut(ctx))
}

func (that *CQ9Controller) TakeAll(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9TakeAll(ctx))
}

func (that *CQ9Controller) EndRound(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9EndRound(ctx))
}

func (that *CQ9Controller) Refund(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9Refund(ctx))
}

func (that *CQ9Controller) Rollin(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.Rollin(ctx))
}

func (that *CQ9Controller) Debit(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9Resettle(ctx, "debit"))
}

func (that *CQ9Controller) Credit(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9Resettle(ctx, "credit"))
}

func (that *CQ9Controller) Payoff(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "CQ9", platform.CQ9Payoff(ctx))
}
