package controller

import (
	"fmt"
	"game/platform"

	"github.com/valyala/fasthttp"
)

type BNGController struct{}

func (that *BNGController) Bng(ctx *fasthttp.RequestCtx) {
	fmt.Println(string(ctx.PostBody()))
	platform.JsonResponse(ctx, "bng", platform.Bng(ctx))
}
