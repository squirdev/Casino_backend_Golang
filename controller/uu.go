package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type UUController struct{}

func (that *UUController) Balance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UUBalance(ctx))
}

func (that *UUController) Bet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UUBet(ctx))
}

func (that *UUController) GameResult(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UUGameResult(ctx))
}

func (that *UUController) Rollback(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UURollback(ctx))
}

func (that *UUController) CashBonus(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UUCashBonus(ctx))
}

func (that *UUController) Jackpot(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UUJackpot(ctx))
}

func (that *UUController) BuyIn(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UUBuyIn(ctx))
}

func (that *UUController) Buyout(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UUBuyOut(ctx))
}

func (that *UUController) UpdateGameResult(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "UU", platform.UUUpdateGameResult(ctx))
}
