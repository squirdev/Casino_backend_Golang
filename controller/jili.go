package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type JILIController struct{}

// Auth
func (that *JILIController) Auth(ctx *fasthttp.RequestCtx) {
	//fmt.Println("JILI Auth", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "JILI", platform.JILIAuth(ctx))
}

// Bet
func (that *JILIController) Bet(ctx *fasthttp.RequestCtx) {
	//fmt.Println("JILI Bet", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "JILI", platform.JILIBet(ctx))
}

// CancelBet
func (that *JILIController) CancelBet(ctx *fasthttp.RequestCtx) {
	//fmt.Println("JILI CancelBet", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "JILI", platform.JILICancelBet(ctx))
}

// SessionBet
func (that *JILIController) SessionBet(ctx *fasthttp.RequestCtx) {
	//fmt.Println("JILI SessionBet", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "JILI", platform.JILISessionBet(ctx))
}

// CancelSessionBet
func (that *JILIController) CancelSessionBet(ctx *fasthttp.RequestCtx) {
	//fmt.Println("JILI CancelSessionBet", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "JILI", platform.JILISessionCancelBet(ctx))
}
