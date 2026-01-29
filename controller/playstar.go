package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type PlaystarController struct{}

func (that *PlaystarController) Authenticate(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playstar", platform.PlaystarAuthenticate(ctx))
}

func (that *PlaystarController) Bet(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playstar", platform.PlaystarBet(ctx))
}

func (that *PlaystarController) Result(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playstar", platform.PlaystarResult(ctx))
}

func (that *PlaystarController) Getbalance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playstar", platform.PlaystarGetbalance(ctx))
}

func (that *PlaystarController) Logout(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playstar", platform.PlaystarLogout(ctx))
}

func (that *PlaystarController) Refund(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playstar", platform.PlaystarRefund(ctx))
}

func (that *PlaystarController) Bonus(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "Playstar", platform.PlaystarBonus(ctx))
}
