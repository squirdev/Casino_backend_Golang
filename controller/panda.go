package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type PandaController struct{}

func (that *PandaController) PandaGetBalance(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "panda", platform.PandaGetBalance(ctx))
}

func (that *PandaController) PandaDebit(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "panda", platform.PandaDebit(ctx))
}

func (that *PandaController) PandaCreditAndSettle(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "panda", platform.PandaCreditAndSettle(ctx))
}

func (that *PandaController) PandaCredit(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "panda", platform.PandaCredit(ctx))
}

func (that *PandaController) PandaSettle(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "panda", platform.PandaSettle(ctx))
}

func (that *PandaController) PandaErrorNotify(ctx *fasthttp.RequestCtx) {
	platform.JsonResponse(ctx, "panda", platform.PandaErrorNotify(ctx))
}
