package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type YGRController struct {
}

func (that *YGRController) CreateGuestToken(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "YGR", platform.YGRCreateGuestToken(ctx))
}

func (that *YGRController) AuthorizationToken(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "YGR", platform.YGRAuthorizationToken(ctx))
}

func (that *YGRController) GetTokenAmount(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "YGR", platform.YGRGetTokenAmount(ctx))
}

func (that *YGRController) DelToken(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "YGR", platform.YGRDelDelToken(ctx))
}

func (that *YGRController) AddGameResult(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "YGR", platform.YGRAddGameResult(ctx))
}
