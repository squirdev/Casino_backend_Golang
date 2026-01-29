package controller

import (
	"game/platform"
	"github.com/google/uuid"
	"github.com/levi380/contrib/helper"
	"github.com/valyala/fasthttp"
)

type EVOController struct{}

func (that *EVOController) SID(ctx *fasthttp.RequestCtx) {

	body := ctx.PostBody()
	//fmt.Println("EVO Sid body = ", string(body))
	res := platform.EVOSid(ctx, body)
	if res.Status == "OK" {
		platform.JsonResponse(ctx, "evo", res)
		return
	}

	errRes := platform.EvoErrResponse{
		Status: res.Status,
		Uuid:   res.Uuid,
	}
	platform.JsonResponse(ctx, "evo", errRes)
}

func (that *EVOController) Check(ctx *fasthttp.RequestCtx) {

	body := ctx.PostBody()
	token := string(ctx.QueryArgs().Peek("authToken"))
	req := platform.EvoCheckUserReq{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		ctx.Logger().Printf("Unmarshal fail: %v", err)
		uid, _ := uuid.NewUUID()
		errRes := platform.EvoErrResponse{
			Status: "ACCOUNT_LOCKED",
			Uuid:   uid.String(),
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res := platform.EVOCheck(token)
	if res.Status != "OK" {
		ctx.Logger().Printf("EVOCheck fail: %v", res.Status)
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	platform.JsonResponse(ctx, "evo", platform.EVOCheckUser(ctx, req))
}

func (that *EVOController) Balance(ctx *fasthttp.RequestCtx) {

	body := ctx.PostBody()
	//fmt.Println("evo Balance body = ", string(body))
	token := string(ctx.QueryArgs().Peek("authToken"))
	req := platform.EvoBalanceReq{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		uid, _ := uuid.NewUUID()
		errRes := platform.EvoErrResponse{
			Status: "UNKNOWN_ERROR",
			Uuid:   uid.String(),
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res := platform.EVOCheck(token)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res = platform.EVOBalance(ctx, req)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	platform.JsonResponse(ctx, "evo", res)
}

func (that *EVOController) Debit(ctx *fasthttp.RequestCtx) {

	body := ctx.PostBody()
	ctx.Logger().Printf("EVOController.Debit=%v", string(ctx.PostBody()))
	token := string(ctx.QueryArgs().Peek("authToken"))
	req := platform.EvoDebitReq{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		uid, _ := uuid.NewUUID()
		errRes := platform.EvoErrResponse{
			Status: "UNKNOWN_ERROR",
			Uuid:   uid.String(),
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res := platform.EVOCheck(token)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res = platform.EVODebit(ctx, req)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	platform.JsonResponse(ctx, "evo", res)

}

func (that *EVOController) Credit(ctx *fasthttp.RequestCtx) {

	body := ctx.PostBody()
	ctx.Logger().Printf("EVOController.Credit=%v", string(ctx.PostBody()))
	token := string(ctx.QueryArgs().Peek("authToken"))
	req := platform.EvoCreditReq{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		uid, _ := uuid.NewUUID()
		errRes := platform.EvoErrResponse{
			Status: "UNKNOWN_ERROR",
			Uuid:   uid.String(),
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res := platform.EVOCheck(token)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res = platform.EVOCredit(ctx, req)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	platform.JsonResponse(ctx, "evo", res)
}

func (that *EVOController) Cancel(ctx *fasthttp.RequestCtx) {

	body := ctx.PostBody()
	ctx.Logger().Printf("EVOController.Cancel=%v", string(ctx.PostBody()))
	token := string(ctx.QueryArgs().Peek("authToken"))
	req := platform.EvoCancelReq{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		uid, _ := uuid.NewUUID()
		errRes := platform.EvoErrResponse{
			Status: "UNKNOWN_ERROR",
			Uuid:   uid.String(),
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res := platform.EVOCheck(token)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res = platform.EVOCancel(ctx, req)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	platform.JsonResponse(ctx, "evo", res)
}

func (that *EVOController) PromoPayout(ctx *fasthttp.RequestCtx) {

	body := ctx.PostBody()
	ctx.Logger().Printf("EVOController.PromoPayout=%v", string(ctx.PostBody()))
	token := string(ctx.QueryArgs().Peek("authToken"))
	req := platform.EvoPromoPayoutReq{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		uid, _ := uuid.NewUUID()
		errRes := platform.EvoErrResponse{
			Status: "UNKNOWN_ERROR",
			Uuid:   uid.String(),
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res := platform.EVOCheck(token)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	res = platform.EVOPromoPayout(ctx, req)
	if res.Status != "OK" {
		errRes := platform.EvoErrResponse{
			Status: res.Status,
			Uuid:   res.Uuid,
		}
		platform.JsonResponse(ctx, "evo", errRes)
		return
	}

	platform.JsonResponse(ctx, "evo", res)
}
