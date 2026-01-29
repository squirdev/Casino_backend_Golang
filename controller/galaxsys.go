package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type GalaxsysController struct{}

// Authenticate 用户认证
func (that *GalaxsysController) Authenticate(ctx *fasthttp.RequestCtx) {
	platform.GalaxsysJsonResponse(ctx, platform.GalaxsysAuth(ctx))
}

// GetBalance 获取余额
func (that *GalaxsysController) GetBalance(ctx *fasthttp.RequestCtx) {
	platform.GalaxsysJsonResponse(ctx, platform.GalaxsysBalance(ctx))
}

// Bet 投注
func (that *GalaxsysController) Bet(ctx *fasthttp.RequestCtx) {
	platform.GalaxsysJsonResponse(ctx, platform.GalaxsysBet(ctx))
}

// Result 结果
func (that *GalaxsysController) Result(ctx *fasthttp.RequestCtx) {
	platform.GalaxsysJsonResponse(ctx, platform.GalaxsysResult(ctx))
}

// BetAndResult 投注和结果
func (that *GalaxsysController) BetAndResult(ctx *fasthttp.RequestCtx) {
	platform.GalaxsysJsonResponse(ctx, platform.GalaxsysBetAndResult(ctx))
}

// Cancel 取消
func (that *GalaxsysController) Cancel(ctx *fasthttp.RequestCtx) {
	platform.GalaxsysJsonResponse(ctx, platform.GalaxsysCancel(ctx))
}

// PromoWin 促销获胜
func (that *GalaxsysController) PromoWin(ctx *fasthttp.RequestCtx) {
	platform.GalaxsysJsonResponse(ctx, platform.GalaxsysPromoWin(ctx))
}
