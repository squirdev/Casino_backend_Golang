package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type FunkyController struct{}

func (that *FunkyController) GetBalance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FUNKY", platform.FunkyGetBalance(ctx))
}

func (that *FunkyController) CheckBet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FUNKY", platform.FunkyCheckBet(ctx))
}

func (that *FunkyController) PlaceBet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FUNKY", platform.FunkyPlaceBet(ctx))
}

func (that *FunkyController) SettleBet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FUNKY", platform.FunkySettleBet(ctx))
}

func (that *FunkyController) CancelBet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "FUNKY", platform.FunkyCancelBet(ctx))
}
