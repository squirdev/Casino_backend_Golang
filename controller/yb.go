package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type YellowBatController struct {
}

func (that *YellowBatController) Yellowbet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "yellowbet", platform.Yellowbat(ctx))
}
