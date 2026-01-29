package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type JDBController struct{}

func (that *JDBController) JDB(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "JDB", platform.Jdb(ctx))
}
