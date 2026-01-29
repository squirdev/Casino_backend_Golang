package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"strconv"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var ptLoc, _ = time.LoadLocation("Asia/Shanghai")

type single_playtech_t struct{}

func (single_playtech_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_playtech_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_playtech_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	config := utils.PlatConfig

	err := playtechFreeSpin(ctx, args, config)
	if err != nil {
		ctx.Logger().Printf("playtech.Launch.FreeSpin.ERR %v\n", err)
		return "", err
	}

	gameCode := args["gamecode"]
	gameplat := "mobile"
	if args["deviceType"] == "1" {
		gameplat = "web"
	}

	config, curNode := utils.GetPlatConfig(args["uid"], "playtech", gameCode)
	player := utils.GenVenuePlayerId(curNode, args["phone"])
	playerID := config.PLAYTECH.KioskPrefix + "_" + player
	params := map[string]string{
		"requestId":      utils.UUID(),
		"serverName":     config.PLAYTECH.ServerName,
		"username":       playerID,
		"gameCodeName":   gameCode,
		"clientPlatform": gameplat,
		"externalToken":  playerID,
		"language":       "en",
		"playMode":       "1",
		"lobbyUrl":       utils.Cfg.LobbyUrl,
		"depositUrl":     utils.Cfg.LobbyUrl,
	}

	requestURI := fmt.Sprintf("%s/from-operator/getGameLaunchUrl", config.PLAYTECH.API)
	headers := map[string]string{
		"Content-Type":     "application/json",
		"x-auth-kiosk-key": config.PLAYTECH.KioskKey,
	}

	requestBody, err := helper.JsonMarshal(params)
	body, statusCode, err := helper.HttpDoTimeout(requestBody, "POST", requestURI, headers, apiTimeOut)
	ctx.Logger().Printf("playtech.Launch.curNode=%d,requestURI=%v,body=%v,statusCode=%v, body=%v, err=%v\n",
		curNode, requestURI, string(requestBody), statusCode, strings.ReplaceAll(strings.ReplaceAll(string(body), "\n", " "), "\r", ";"), err)
	if err != nil {
		fmt.Println(err)
		return "", errors.New("platform login error")
	}
	if statusCode != fasthttp.StatusOK {
		return "", errors.New("playtech platform login error")
	}
	rsp := PlaytechLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return "", errors.New("format error")
	}

	if rsp.Code == 200 {
		return rsp.Data.Url, nil
	}

	return "", errors.New("platform login error")
}

func PlaytechAuth(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	rsp := PlaytechAuthRsp{}
	req := PlaytechAuthReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		fmt.Println("PlaytechAuth.Unmarshal.Err", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaytechAuth.Req=%v\n", string(ctx.PostBody()))

	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId

	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	if err != nil {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechAuth.HitRemovePrefix.ERR %s \n", req.Username)
		return baseRsp
	}

	result, err := utils.Balance(utils.BalanceFd{
		Phone: playerID,
	})
	if err != nil {
		ctx.Logger().Printf("PlaytechAuth.Balance err %s %s %v\n", req.Username, playerID, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechAuth.Player.ERR %s \n", req.Username, playerID)
		return baseRsp
	case utils.InternalError:
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechAuth.ERR %s \n", req.Username, playerID)
		return baseRsp
	default:
	}

	rsp.Username = req.Username //req.Username
	rsp.ExternalToken = req.ExternalToken
	switch strings.ToLower(player[:3]) {
	case "dev", "fat", "pcr":
		rsp.CountryCode = "CN"
		rsp.CurrencyCode = "CNY"
	default:
		rsp.CountryCode = "PH"
		rsp.CurrencyCode = "PHP"
	}
	return rsp
}

func PlaytechBet(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	Timestamp := PlaytechFormatTimestamp(time.Now().Unix())
	rsp := PlaytechBetRsp{
		RequestId:               utils.UUID(),
		ExternalTransactionDate: Timestamp,
		Balance: PlaytechBalance{
			Timestamp: Timestamp,
		},
	}

	req := PlaytechBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		ctx.Logger().Printf("PlaytechBet.JsonUnmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaytechBet.Req=%v\n", string(ctx.PostBody()))
	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId

	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechBet.MemberFind.Err %s %s %v\n", req.GameRoundCode, req.Username, err)
		return baseRsp
	}

	rsp.ExternalTransactionCode = req.TransactionCode
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
		ctx.Logger().Printf("PlaytechBet.MemberBalance.Err %s %s %v\n", req.GameRoundCode, req.Username, err)
		return baseRsp
	}

	// 投注金额
	betAmount, _ := decimal.NewFromString(req.Amount)
	betAmount = betAmount.Abs()
	if betAmount.GreaterThan(balance) {
		baseRsp.Error.Code = PT_ERR_INSUFFICIENT_FUNDS
		return baseRsp
	}

	gameId := req.GameCodeName
	if req.LiveTableDetails != nil {
		gameId = fmt.Sprintf("%v;%v", req.GameCodeName, req.LiveTableDetails.LaunchAlias)
	}

	g, err := utils.CacheGameFindOne("playtech", gameId)
	if err != nil {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("PlaytechBet.GameFindOne.err %s %s %v\n", req.GameRoundCode, gameId, err)
		return baseRsp
	}

	pid := g.PlatformId
	operationNo := fmt.Sprintf("%s", req.TransactionCode)
	billNo := fmt.Sprintf("%s", req.GameRoundCode)
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("PlaytechBet.BetFind.err %s %v\n", req.GameRoundCode, err)
		return baseRsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		//baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("PlaytechBet.BetExist.err %s %v\n", req.GameRoundCode, err)
		//根据厂商要求调整
		rsp.Balance.Real = balance.Truncate(2).String()
		return rsp
	}

	// 解析时间
	ts := ctx.Time()
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		Remark:      gameId,
		PlatformID:  pid,
		Amount:      betAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     3,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "playtech",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, billNo, operationNo, gameId, pid, balance, betAmount, ts.UnixMilli(), 3)
	if err != nil {
		ctx.Logger().Printf("PlaytechBet.Trans.Err %s %v\n", req.GameRoundCode, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance.Real = balance.Truncate(2).String()
			return rsp
		}

		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance.Real = b.Truncate(2).String()
		return rsp
	}

	rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

// 注意：此项目有多投多奖的情况
func PlaytechBetResult(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	req := PlaytechGameroundresultReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		ctx.Logger().Printf("PlaytechBetResult.JsonUnmarshal.Err %v\n", err)
		return baseRsp
	}

	if req.Pay.Type == "WIN" {
		return playtechWin(ctx)
	} else if req.Pay.Type == "REFUND" {
		return playtechRefund(ctx)
	} else if req.Pay.Type == "" {
		return playtechNoPrize(ctx)
	}

	baseRsp.RequestId = req.RequestId
	baseRsp.Error.Code = PT_INTERNAL_ERROR
	return baseRsp
}

// 未中奖
func playtechNoPrize(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	Timestamp := PlaytechFormatTimestamp(time.Now().Unix())
	rsp := PlaytechGameroundresultRsp{
		RequestId:               utils.UUID(),
		ExternalTransactionDate: Timestamp,
		Balance: PlaytechBalance{
			Timestamp: Timestamp,
		},
	}

	req := PlaytechGameroundresultReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		ctx.Logger().Printf("playtechNoPrize.JsonUnmarshal.Err", err)
		return baseRsp
	}

	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId
	ctx.Logger().Printf("playtechNoPrize.Req=%v\n", string(ctx.PostBody()))

	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("playtechNoPrize.MemberFindOne.Err %s %s %v\n", req.GameRoundCode, req.Username, err)
		return baseRsp
	}

	//rsp.RequestId = utils.UUID()
	rsp.ExternalTransactionCode = req.Pay.TransactionCode
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
		ctx.Logger().Printf("playtechNoPrize.MemberBalance.Err %s %s %v\n", req.GameRoundCode, req.Username, err)
		return baseRsp
	}

	operationNo := fmt.Sprintf("%s", req.Pay.TransactionCode)
	billNo := fmt.Sprintf("%s", req.GameRoundCode)
	//未中奖信息不全，不在检测前置下注
	//transMap, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, round, pid, 3)
	//if err != nil {
	//	ctx.Logger().Printf("RtgSettlement.TransactionFindOneByMap.err=%v\n", err)
	//	baseRsp.Error.Code = PT_INTERNAL_ERROR
	//	return baseRsp
	//}
	gameId := req.GameCodeName
	if req.LiveTableDetails != nil {
		gameId = fmt.Sprintf("%v;%v", req.GameCodeName, req.LiveTableDetails.LaunchAlias)
	}

	g, err := utils.CacheGameFindOne("playtech", gameId)
	if err != nil {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechNoPrize.CacheGameFindOne.Err %s %s %v\n", req.GameRoundCode, gameId, err)
		return baseRsp
	}

	pid := g.PlatformId
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}
	if err == nil {
		//已重复下单
		rsp.Balance.Real = balance.Truncate(2).String()
		return rsp
	}

	//[下注]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillMap, err := utils.TransactionsFindByBillNo(modules.TransactionBet, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechNoPrize.BetFind.Err %s %v\n", req.GameRoundCode, err)
		return baseRsp
	}
	if errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechNoPrize.Bet.NotFound %s %v\n", req.GameRoundCode, err)
		return baseRsp
	}

	betRecordAmount := decimal.Zero
	betRecordAmount = betRecordAmount.Abs()
	//增加汇总相同订单金额2-2
	for _, Bill := range BillMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordAmount = betRecordAmount.Add(betAmountMap)
	}

	//[win]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillWinMap, err := utils.TransactionsFindByBillNo(modules.TransactionPayout, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechNoPrize.Payout.ERR %s %v\n", req.GameRoundCode, err)
		return baseRsp
	}
	betRecordWinAmount, _ := decimal.NewFromString(req.Pay.Amount)
	//增加汇总相同订单金额2-2
	for _, Bill := range BillWinMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordWinAmount = betRecordWinAmount.Add(betAmountMap)
	}

	//[Cancel]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillCancelMap, err := utils.TransactionsFindByBillNo(modules.TransactionBetCancel, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechNoPrize.BetCancel.ERR %s %v\n", req.GameRoundCode, err)
		return baseRsp
	}
	betRecordCancelAmount := decimal.Zero
	//增加汇总相同订单金额2-2
	for _, Bill := range BillCancelMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordCancelAmount = betRecordCancelAmount.Add(betAmountMap)
	}

	winAmount, _ := decimal.NewFromString(req.Pay.Amount)

	// 解析时间
	ts := ctx.Time()
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  pid,
		Remark:      gameId,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     3,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "playtech",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, billNo, operationNo, gameId, pid, balance, winAmount, ts.UnixMilli(), 3)
	if err != nil {
		ctx.Logger().Printf("playtechNoPrize.Trans.ERR %s %v\n", req.GameRoundCode, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance.Real = balance.Truncate(2).String()
			return rsp
		}

		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance.Real = b.Truncate(2).String()
		return rsp
	}

	rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

func playtechWin(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	Timestamp := PlaytechFormatTimestamp(time.Now().Unix())
	rsp := PlaytechGameroundresultRsp{
		RequestId:               utils.UUID(),
		ExternalTransactionDate: Timestamp,
		Balance: PlaytechBalance{
			Timestamp: Timestamp,
		},
	}

	req := PlaytechGameroundresultReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		ctx.Logger().Printf("playtechWin.JsonUnmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("playtechWin.Req=%v\n", string(ctx.PostBody()))
	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId

	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("playtechWin.MemberFindOne.Err %s %s %v\n", req.GameRoundCode, req.Username, err)
		return baseRsp
	}

	//rsp.RequestId = utils.UUID()
	rsp.ExternalTransactionCode = req.Pay.TransactionCode
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
		ctx.Logger().Printf("playtechWin.MemberBalance.Err %s %s %v\n", req.GameRoundCode, req.Username, err)
		return baseRsp
	}

	operationNo := fmt.Sprintf("%s", req.Pay.TransactionCode)
	billNo := fmt.Sprintf("%s", req.GameRoundCode)
	//中奖信息不全，不在检测前置下注
	//transMap, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, round, pid, 3)
	//if err != nil {
	//	ctx.Logger().Printf("RtgSettlement.TransactionFindOneByMap.err=%v\n", err)
	//	baseRsp.Error.Code = PT_INTERNAL_ERROR
	//	return baseRsp
	//}
	gameId := req.GameCodeName
	if req.LiveTableDetails != nil {
		gameId = fmt.Sprintf("%v;%v", req.GameCodeName, req.LiveTableDetails.LaunchAlias)
	}

	g, err := utils.CacheGameFindOne("playtech", gameId)
	if err != nil {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechWin.GameFindOne.Err %s %s %v\n", req.GameRoundCode, gameId, err)
		return baseRsp
	}

	pid := g.PlatformId
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Printf("playtechWin.PayoutFind.Err %s %v\n", req.GameRoundCode, err)
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}
	if err == nil {
		ctx.Logger().Printf("playtechWin.PayoutExist.Err %s %v\n", req.GameRoundCode, err)
		rsp.Balance.Real = balance.Truncate(2).String()
		return rsp
	}

	//[下注]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillMap, err := utils.TransactionsFindByBillNo(modules.TransactionBet, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechWin.BetFind.Err %s %v\n", req.GameRoundCode, err)
		return baseRsp
	}
	if errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechWin.Bet.NotFound.Err %s %v\n", req.GameRoundCode, err)
		return baseRsp
	}

	betRecordAmount := decimal.Zero
	betRecordAmount = betRecordAmount.Abs()
	//增加汇总相同订单金额2-2
	for _, Bill := range BillMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordAmount = betRecordAmount.Add(betAmountMap)
	}

	//[win]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillWinMap, err := utils.TransactionsFindByBillNo(modules.TransactionPayout, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechWin.PayoutFind2.Err %s %v\n", req.GameRoundCode, err)
		return baseRsp
	}

	betRecordWinAmount, _ := decimal.NewFromString(req.Pay.Amount)
	//增加汇总相同订单金额2-2
	for _, Bill := range BillWinMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordWinAmount = betRecordWinAmount.Add(betAmountMap)
	}

	//[Cancel]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillCancelMap, err := utils.TransactionsFindByBillNo(modules.TransactionBetCancel, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechWin.BetCancelFind.Err %s %v\n", req.GameRoundCode, err)
		return baseRsp
	}

	betRecordCancelAmount := decimal.Zero
	//增加汇总相同订单金额2-2
	for _, Bill := range BillCancelMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordCancelAmount = betRecordCancelAmount.Add(betAmountMap)
	}

	// 解析时间
	ts := ctx.Time()
	winAmount, _ := decimal.NewFromString(req.Pay.Amount)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  pid,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     3,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "playtech",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, billNo, operationNo, gameId, pid, balance, winAmount, ts.UnixMilli(), 3)
	if err != nil {
		ctx.Logger().Printf("playtechWin.Trans.Err %s %v\n", req.GameRoundCode, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance.Real = balance.Truncate(2).String()
			return rsp
		}

		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance.Real = b.Truncate(2).String()
		return rsp
	}

	rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

func playtechRefund(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	Timestamp := PlaytechFormatTimestamp(time.Now().Unix())
	rsp := PlaytechGameroundresultRsp{
		RequestId:               utils.UUID(),
		ExternalTransactionDate: Timestamp,
		Balance: PlaytechBalance{
			Timestamp: Timestamp,
		},
	}

	req := PlaytechGameroundresultReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		fmt.Println("playtechRefund", err)
		return baseRsp
	}
	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId
	ctx.Logger().Printf("playtechRefund.Req=%v\n", string(ctx.PostBody()))

	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("playtechRefund.MemberFindOne.Err %s %s %v\n", req.GameRoundCode, req.Username, err)
		return baseRsp
	}

	//rsp.RequestId = utils.UUID()
	rsp.ExternalTransactionCode = req.Pay.TransactionCode
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
		fmt.Println("playtechRefund", err)
		return baseRsp
	}

	gameId := req.GameCodeName
	if req.LiveTableDetails != nil {
		gameId = fmt.Sprintf("%v;%v", req.GameCodeName, req.LiveTableDetails.LaunchAlias)
	}
	g, err := utils.CacheGameFindOne("playtech", gameId)
	if err != nil {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		ctx.Logger().Printf("playtechRefund.CacheGameFindOne.err=%v\n", err)
		return baseRsp
	}

	pid := g.PlatformId
	//playerName := playerID
	operationNo := fmt.Sprintf("%s", req.Pay.RelatedTransactionCode)
	billNo := fmt.Sprintf("%s", req.GameRoundCode)
	_, err = utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		fmt.Println("playtechRefund TransactionMapFindOne", err)
		return baseRsp
	}
	if err == nil {
		rsp.Balance.Real = balance.Truncate(2).String()
		fmt.Println("playtechRefund TransactionMapFindOne", err)
		return rsp
	}

	//[下注]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillMap, err := utils.TransactionsFindByBillNo(modules.TransactionBet, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		fmt.Println("playtechRefund TransactionsFindByBillNo", err)
		return baseRsp
	}
	if errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		fmt.Println("playtechBet TransactionsFindByBillNo noRecord", err)
		return baseRsp
	}
	betRecordAmount := decimal.Zero
	betRecordAmount = betRecordAmount.Abs()
	//增加汇总相同订单金额2-2
	for _, Bill := range BillMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordAmount = betRecordAmount.Add(betAmountMap)
	}

	//[win]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillWinMap, err := utils.TransactionsFindByBillNo(modules.TransactionPayout, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		fmt.Println("playtechRefund TransactionsFindByBillNo", err)
		return baseRsp
	}
	betRecordWinAmount := decimal.Zero
	//增加汇总相同订单金额2-2
	for _, Bill := range BillWinMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordWinAmount = betRecordWinAmount.Add(betAmountMap)
	}

	//[Cancel]增加汇总相同订单金额2-1 【需要在TransactionSettleExecWithMap之前】
	BillCancelMap, err := utils.TransactionsFindByBillNo(modules.TransactionBetCancel, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		fmt.Println("playtechRefund TransactionsFindByBillNo", err)
		return baseRsp
	}
	betRecordCancelAmount, _ := decimal.NewFromString(req.Pay.Amount)
	//增加汇总相同订单金额2-2
	for _, Bill := range BillCancelMap {
		betAmountMap, _ := decimal.NewFromString(Bill.Amount)
		betRecordCancelAmount = betRecordCancelAmount.Add(betAmountMap)
	}

	// 投注金额
	//betAmount, _ := decimal.NewFromString(req.Pay.Amount)
	//// 余额不够取消时
	//if balance.Add(winAmount).IsNegative() {
	//	rsp.Code = 6
	//	rsp.Message = "Already accepted and cannot be canceled"
	//	return rsp
	//}

	CancelAmount, _ := decimal.NewFromString(req.Pay.Amount)
	//betAmount := betRecordAmount
	betValidAmount := betRecordAmount.Sub(betRecordCancelAmount)
	netAmount := betRecordWinAmount.Sub(betValidAmount)

	state := 2
	if betValidAmount.GreaterThan(decimal.Zero) {
		state = 1
	}

	//投注
	ts := ctx.Time()
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  pid,
		Amount:      CancelAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     3,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "playtech",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb, billNo, operationNo, pid, balance, CancelAmount.Abs(), ts.UnixMilli(), 3)
	if err != nil {
		ctx.Logger().Printf("playtechRefund.TransactionAdd.ERR %s %v\n", billNo, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance.Real = balance.Truncate(2).String()
			return rsp
		}
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(billNo, 0),
		"bill_no":          billNo,
		"state":            state,
		"bet_amount":       betValidAmount.String(),
		"valid_bet_amount": betValidAmount.String(),
		"net_amount":       netAmount.String(),
		"updated_at":       ts.UnixMilli(),
	}
	bytes, _ := helper.JsonMarshal(record)
	_, _ = utils.StreamXAdd("game_record", bytes)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance.Real = b.Truncate(2).String()
		return rsp
	}

	rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

func PlaytechGetBalance(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	rsp := PlaytechBalanceRsp{
		RequestId: utils.UUID(),
		Balance: PlaytechBalance{
			Timestamp: PlaytechFormatTimestamp(time.Now().Unix()),
		},
	}
	req := PlaytechBalanceReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		fmt.Println("PlaytechGetBalance", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaytechGetBalance.Req=%v\n", string(ctx.PostBody()))
	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId

	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechGetBalance.MemberFindOne.Err %s %v\n", req.Username, err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
		fmt.Println("PlaytechGetBalance", err)
		return baseRsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

// bet/settlement
func PlaytechHealthcheck(ctx *fasthttp.RequestCtx) interface{} {

	rsp := PlaytechNobodyRsp{}

	return rsp
}

func PlaytechKeepalive(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	rsp := PlaytechKeepaliveRsp{
		RequestId: utils.UUID(),
	}
	req := PlaytechKeepaliveReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		ctx.Logger().Printf("PlaytechKeepalive.JsonUnmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaytechKeepalive.Req=%v\n", string(ctx.PostBody()))
	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId

	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechKeepalive.MemberFindOne.Err %s %v\n", req.Username, err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
		fmt.Println("PlaytechKeepalive", err)
		return baseRsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	//rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

func PlaytechLogout(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	rsp := PlaytechLogoutRsp{
		RequestId: utils.UUID(),
	}
	req := PlaytechLogoutReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		fmt.Println("PlaytechLogout", err)
		return baseRsp
	}
	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId
	ctx.Logger().Printf("PlaytechLogout.Req=%v\n", string(ctx.PostBody()))

	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechLogout.MemberFindOne.Err %s %v\n", req.Username, err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
		fmt.Println("PlaytechLogout", err)
		return baseRsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	//无处理

	//rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

func PlaytechNotifyBonusEvent(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	//Timestamp := PlaytechFormatTimestamp(time.Now().Unix())
	rsp := PlaytechNotifyBonusEventRsp{
		RequestId: utils.UUID(),
	}

	req := PlaytechNotifyBonusEventReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		ctx.Logger().Printf("PlaytechNotifyBonusEvent.JsonUnmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaytechNotifyBonusEvent.Req=%v\n", string(ctx.PostBody()))
	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId
	player, _, err := ptRemoveKioskPrefix(req.Username)
	if err != nil {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechNotifyBonusEvent.MemberNotFound.Err %s %v\n", req.RequestId, req.Username)
		return baseRsp
	}

	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechNotifyBonusEvent.MemberFindOne.Err %s %v\n", req.Username, err)
		return baseRsp
	}

	//rsp.RequestId = utils.UUID()
	//balance, err := utils.MemberBalance(mb.Uid)
	//if err != nil {
	//	baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
	//	ctx.Logger().Printf("PlaytechNotifyBonusEvent.MemberBalance.Err %s %v\n", req.Username, err)
	//	return baseRsp
	//}

	//rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

func PlaytechTransferFunds(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaytechErrorRsp{
		RequestId: utils.UUID(),
		Error:     PlaytechError{},
	}

	Timestamp := PlaytechFormatTimestamp(time.Now().Unix())
	rsp := PlaytechTransferfundsRsp{
		RequestId:               utils.UUID(),
		ExternalTransactionDate: Timestamp,
		Balance: PlaytechBalance{
			Timestamp: Timestamp,
		},
	}

	req := PlaytechTransferfundsReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Error.Code = PT_INVALID_REQUEST_PAYLOAD
		ctx.Logger().Printf("PlaytechTransferFunds.JsonUnmarshal.ERR %v \n", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaytechTransferFunds.Req=%v\n", string(ctx.PostBody()))

	baseRsp.RequestId = req.RequestId
	rsp.RequestId = req.RequestId
	player, _, err := ptRemoveKioskPrefix(req.Username)
	playerID := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.Error.Code = PT_ERR_PLAYER_NOT_FOUND
		ctx.Logger().Printf("PlaytechTransferFunds.MemberFindOne.ERR %s %s %v \n", req.RequestId, req.Username, err)
		return baseRsp
	}

	//rsp.RequestId = utils.UUID()
	rsp.ExternalTransactionCode = req.TransactionCode
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Error.Code = PT_CONSTRAINT_VIOLATION
		ctx.Logger().Printf("PlaytechTransferFunds.MemberBalance.ERR %s %s %v \n", req.RequestId, req.Username, err)
		return baseRsp
	}

	// 投注金额
	winAmount, _ := decimal.NewFromString(req.Amount)
	pid := modules.PlaytechSlot
	operationNo := fmt.Sprintf("%s", req.BonusInstanceCode)
	billNo := fmt.Sprintf("%s", req.TransactionCode)
	_, err = utils.TransactionMapFindOne(modules.TransactionPromoWin, mb.Uid, billNo, operationNo, pid, 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}

	// 解析时间
	ts := ctx.Time()
	//todo 检查game 是否合规
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  pid,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     3,
		IsCmpl:      true,
		Provider:    "playtech",
		CashType:    modules.TransactionPromoWin,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionPromoWinExecWithMap(mb, billNo, operationNo, pid, balance, winAmount, ts.UnixMilli(), 3)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance.Real = balance.Truncate(2).String()
			return rsp
		}

		baseRsp.Error.Code = PT_INTERNAL_ERROR
		return baseRsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance.Real = b.Truncate(2).String()
		return rsp
	}

	rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

func ptRemoveKioskPrefix(playerId string) (string, utils.PlatCfg_t, error) {

	prefix := fmt.Sprintf("%s_", utils.PlatConfig.PLAYTECH.KioskPrefix)
	subPrefix := fmt.Sprintf("%s_", utils.SubPlatConfig.PLAYTECH.KioskPrefix)

	if strings.HasPrefix(playerId, prefix) {
		return strings.TrimPrefix(playerId, prefix), utils.PlatConfig, nil
	}

	if strings.HasPrefix(playerId, subPrefix) {
		return strings.TrimPrefix(playerId, subPrefix), utils.SubPlatConfig, nil
	}

	return "", utils.PlatCfg_t{}, errors.New("unknown player")
}

func playtechFreeSpin(ctx *fasthttp.RequestCtx, args map[string]string, config utils.PlatCfg_t) error {

	var (
		err error
		rsp PlaytechFreeSpinRsp
	)

	nums := playtechCanFreeSpin(args["uid"], "playtech")
	if nums <= 0 {
		ctx.Logger().Printf("playtechFreeSpin.Nums.TooSmall %s\n", args["uid"])
		return nil
	}

	gameId := args["game_id"]
	_, ok := utils.PlaytechFreeSpinGameIds[gameId]
	if !ok {
		ctx.Logger().Printf("playtechFreeSpin.GameId.NotFound %s\n", gameId)
		return nil
	}

	freeSpinConf := playtechGetFreeSpinConfig("playtech")
	if freeSpinConf.TplCode == "" {
		ctx.Logger().Printf("playtechFreeSpin.TplCode.Empty")
		return nil
	}

	playerID := config.PLAYTECH.KioskPrefix + "_" + utils.Prefix + "_" + args["phone"]
	//data, err := modules.GetUserRotateNum(utils.MerchantDB, utils.MerchantRedis, playerID, gameId)
	//if err != nil {
	//	return fmt.Errorf("freeSpin.GetUserRotateNum.ERR %v", err)
	//}
	//
	//if data.UnusedNum == 0 {
	//	ctx.Logger().Printf("playtechFreeSpin.GetUserRotateNum.NoUnused %s %s\n", phone, gameId)
	//	return nil
	//}
	//
	//if utils.Cfg.IsDev {
	//	err = modules.CancelUserRotateNumCall(utils.MerchantDB, utils.MerchantRedis, playerID, gameId, data.RotateId)
	//	ctx.Logger().Printf("playtechFreeSpin.CancelUserRotateNumCallRes %s %s %s %v\n", phone, gameId, data.RotateId, err)
	//}

	betAmount, _ := decimal.NewFromString("0")
	if !betAmount.IsPositive() {
		betAmount = decimal.NewFromFloat(1)
	}

	expireTime := time.Now().Add(time.Hour * 24 * 31).In(ptLoc).Format("2006-01-02 15:04:05.000")
	params := map[string]any{
		"requestId":       utils.UUID(),
		"serverName":      config.PLAYTECH.ServerName,
		"username":        playerID,
		"templateCode":    freeSpinConf.TplCode,
		"remoteBonusCode": helper.GenId(),
		"remoteBonusDate": ctx.Time().Add(time.Minute).Format("2006-01-02 15:04:05.000"),
		"gameCodeNames":   []string{args["gamecode"]},
		"expirationDate":  expireTime,
		"count":           nums,
		"playerData": map[string]string{
			"currencyCode": "PHP",
			"countryCode":  "PH",
		},
	}

	if utils.Prefix != "fbt" && utils.Prefix != "uat" {
		params["playerData"] = map[string]string{
			"currencyCode": "CNY",
			"countryCode":  "CN",
		}
	}

	requestURI := fmt.Sprintf("%s/from-operator/giveFreeSpins", config.PLAYTECH.API)
	headers := map[string]string{
		"Content-Type":     "application/json",
		"x-auth-kiosk-key": config.PLAYTECH.KioskKey,
	}

	requestBody, err := helper.JsonMarshal(params)
	body, statusCode, err := helper.HttpDoTimeout(requestBody, "POST", requestURI, headers, apiTimeOut)
	ctx.Logger().Printf("playtech.FreeSpin.requestURI=%v,body=%v,statusCode=%v, res=%v, err=%v\n",
		requestURI, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return fmt.Errorf("freeSpin.Req.ERR %v", err)
	}

	if statusCode != fasthttp.StatusOK {
		return fmt.Errorf("freeSpin.Rsp.StatusNotOk")
	}

	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return fmt.Errorf("freeSpin.Rsp.Unmarshal.ERR %v", err)
	}

	if rsp.Code != 200 {
		return fmt.Errorf("freeSpin.Rsp.Code.ERR %d", rsp.Code)
	}

	if len(rsp.Data.Error) > 0 {
		return fmt.Errorf("freeSpin.Rsp.ERR desc:%s code=%s", rsp.Data.Error["description"], rsp.Data.Error["code"])
	}

	return nil
}

func playtechCanFreeSpin(uid, venueTag string) int {

	key := fmt.Sprintf("venue:freespin:%s:%s", venueTag, uid)
	val := utils.MerchantRedis.Get(utils.Ctx, key).Val()
	num, _ := strconv.Atoi(val)

	return num
}

func playtechGetFreeSpinConfig(venueTag string) PlaytechFreeSpinConfig {

	var config PlaytechFreeSpinConfig
	key := fmt.Sprintf("freespin:config:%s", venueTag)
	bytes, _ := utils.MerchantRedis.Get(utils.Ctx, key).Bytes()

	err := helper.JsonUnmarshal(bytes, &config)
	if err != nil {
		fmt.Println("playtechGetFreeSpinConfig.JsonUnmarshal.ERR", err)
	}

	return config
}
