package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type HabaneroController struct {
}

func (that *HabaneroController) Auth(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "habanero", platform.HabaneroAuthRequest(ctx))
}

func (that *HabaneroController) Transaction(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "habanero", platform.HabaneroTxRequest(ctx))
}

func (that *HabaneroController) Query(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "habanero", platform.HabaneroQueryRequest(ctx))
}

func (that *HabaneroController) AlternateFunds(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "habanero", platform.HabaneroAlternateFundsRequest(ctx))
}
