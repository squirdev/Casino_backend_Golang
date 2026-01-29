package controller

import (
	"game/platform"
	"github.com/valyala/fasthttp"
)

type GeminiController struct{}

// Balance
func (that *GeminiController) Balance(ctx *fasthttp.RequestCtx) {
	//fmt.Println("Gemini Balance", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "Gemini", platform.GeminiBalance(ctx))
}

// Bet
func (that *GeminiController) Bet(ctx *fasthttp.RequestCtx) {
	//fmt.Println("Gemini Bet", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "Gemini", platform.GeminiBet(ctx))
}

// CancelBet
func (that *GeminiController) CancelBet(ctx *fasthttp.RequestCtx) {
	//fmt.Println("Gemini CancelBet", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "Gemini", platform.GeminiCancelBet(ctx))
}

// Settle
func (that *GeminiController) Settle(ctx *fasthttp.RequestCtx) {
	//fmt.Println("Gemini SessionBet", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "Gemini", platform.GeminiSettle(ctx))
}

// Check
func (that *GeminiController) Check(ctx *fasthttp.RequestCtx) {
	//fmt.Println("Gemini Balance", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "Gemini", platform.GeminiCheck(ctx))
}

// Jackpot
func (that *GeminiController) Jackpot(ctx *fasthttp.RequestCtx) {
	//fmt.Println("Gemini CancelSessionBet", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "Gemini", platform.GeminiJackpot(ctx))
}

// TableStatus
func (that *GeminiController) TableStatus(ctx *fasthttp.RequestCtx) {
	//fmt.Println("Gemini Balance", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "Gemini", platform.GeminiTableStatus(ctx))
}

// ReSettle
func (that *GeminiController) ReSettle(ctx *fasthttp.RequestCtx) {
	//fmt.Println("Gemini Balance", string(ctx.PostBody()))
	platform.JsonResponse(ctx, "Gemini", platform.GeminiReSettle(ctx))
}
