package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type FastspinController struct{}

func (that *FastspinController) GameAction(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Fastspin", platform.FastspinGameAction(ctx))
}

func (that *FastspinController) Getbalance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Fastspin", platform.FastspinGetbalance(ctx))
}

func (that *FastspinController) GameTransfer(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Fastspin", platform.FastspinGameTransfer(ctx))
}
