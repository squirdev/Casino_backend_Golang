package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type WEController struct{}

func (that *WEController) Validate(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "WE", platform.WEValidate(ctx))
}

func (that *WEController) Balance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "WE", platform.WEBalance(ctx))
}

func (that *WEController) Debit(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "WE", platform.WEDebit(ctx))
}

func (that *WEController) Credit(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "WE", platform.WECredit(ctx))
}

func (that *WEController) Rollback(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "WE", platform.WERollback(ctx))
}

func (that *WEController) Resettlement(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "WE", platform.WEResettlement(ctx))
}

func (that *WEController) Netcheck(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "WE", platform.WENetcheck(ctx))
}
