package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type PPController struct{}

func (that *PPController) Authenticate(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPAuthenticate(ctx))
}

func (that *PPController) Balance(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPBalance(ctx))
}

func (that *PPController) Bet(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPBet(ctx))
}

func (that *PPController) Result(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPResult(ctx))
}

func (that *PPController) BonusWin(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPBonusWin(ctx))
}

func (that *PPController) JackpotWin(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPJackpotWin(ctx))
}

func (that *PPController) EndRound(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPEndRound(ctx))
}

func (that *PPController) Refund(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPRefund(ctx))
}

func (that *PPController) PromoWin(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPPromoWin(ctx))
}

func (that *PPController) Adjustment(ctx *fasthttp.RequestCtx) {
	//fmt.Println(ctx.PostArgs().String())
	platform.JsonResponse(ctx, "PP", platform.PPAdjustment(ctx))
}
