package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type PGController struct{}

func (that *PGController) VerifySession(ctx *fasthttp.RequestCtx) {
	//fmt.Println("pg VerifySession callback", ctx.PostArgs().String())
	platform.JsonResponse(ctx, "pg", platform.PGVerifySession(ctx))
}

func (that *PGController) CashGet(ctx *fasthttp.RequestCtx) {
	//fmt.Println("pg CashGet callback", ctx.PostArgs().String())
	platform.JsonResponse(ctx, "pg", platform.PGCashGet(ctx))
}

func (that *PGController) CashTransferInOut(ctx *fasthttp.RequestCtx) {
	//fmt.Println("pg CashTransferInOut callback", ctx.PostArgs().String())
	platform.JsonResponse(ctx, "pg", platform.PGCashTransferInOut(ctx))
}

func (that *PGController) CashAdjustment(ctx *fasthttp.RequestCtx) {
	//fmt.Println("pg CashAdjustment callback", ctx.PostArgs().String())
	platform.JsonResponse(ctx, "pg", platform.PGCashAdjustment(ctx))
}
