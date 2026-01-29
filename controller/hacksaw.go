package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type HacksawController struct{}

func (that *HacksawController) Action(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "hacksaw", platform.HacksawAction(ctx))
}
