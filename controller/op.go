package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type OPController struct{}

func (that *OPController) Action(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "OP", platform.Action(ctx))
}
