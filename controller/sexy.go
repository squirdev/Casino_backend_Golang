package controller

import (
	"fmt"
	"game/platform"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fastjson"
)

type SexyController struct{}

func (that *SexyController) Sexy(ctx *fasthttp.RequestCtx) {

	key := string(ctx.PostArgs().Peek("key"))
	message := ctx.PostArgs().Peek("message")
	date := ctx.Time().In(platform.SexyLoc).Format(platform.SexyFormat)
	if len(date) < len(platform.SexyFormat) {
		if len(platform.SexyFormat)-len(date) == 1 {
			date = date[:22] + "0" + date[22:]
		}
		if len(platform.SexyFormat)-len(date) == 2 {
			date = date[:21] + "00" + date[21:]
		}
		if len(platform.SexyFormat)-len(date) == 3 {
			date = date[:20] + "000" + date[20:]
		}
	}

	fmt.Println(string(message))
	res := platform.AECheck(ctx, date, key)
	if res.Status != "0000" {
		//验证失败
		platform.JsonResponse(ctx, "Sexy", res)
		return
	}

	action := fastjson.GetString(message, "action")
	switch action {
	case "getBalance":
		platform.JsonResponse(ctx, "Sexy", platform.AEZRBalance(date, message))
	case "bet":
		platform.JsonResponse(ctx, "Sexy", platform.AEBet(ctx, date, message))
	case "settle":
		platform.JsonResponse(ctx, "Sexy", platform.AESettle(ctx, date, message))
	case "resettle":
		platform.JsonResponse(ctx, "Sexy", platform.AEResettle(ctx, date, message))
	case "cancelBet":
		platform.JsonResponse(ctx, "Sexy", platform.AECancelBet(ctx, date, message))
	case "unsettle":
		platform.JsonResponse(ctx, "Sexy", platform.AEUnsettle(ctx, date, message))
	case "voidBet":
		platform.JsonResponse(ctx, "Sexy", platform.AEVoidBet(ctx, date, message))
	case "voidSettle":
		platform.JsonResponse(ctx, "Sexy", platform.AEVoidSettle(ctx, date, message))
	case "tip":
		platform.JsonResponse(ctx, "Sexy", platform.AETip(ctx, date, message))
	case "cancelTip":
		platform.JsonResponse(ctx, "Sexy", platform.AECancelTip(ctx, date, message))
	}
}
