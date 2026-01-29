package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type TPGController struct{}

func (that *TPGController) Tpg(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "TPG", platform.Tpg(ctx))
}
