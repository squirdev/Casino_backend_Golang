package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	fastspinLanguage = map[string]string{
		"zh_CN": "zh_CN", //简体中文
		"en_US": "en_US", //英语
		"vi_VN": "vi_VN", //越南语
		"pt_BR": "pt_BR", //葡萄牙语
		"th_TH": "th_TH", //泰语
		"ko_KR": "ko_KR", //韩语
		"hi_IN": "",      //印地语
		"in_ID": "",      //印尼语
	}

	fastspinLoc = time.FixedZone("GMT", -4*3600)
)

type single_fastspin_t struct{}

func (single_fastspin_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_fastspin_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_fastspin_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	mb, err := utils.MemberFindOneByUID(args["uid"])
	if err != nil || mb.State != 0 {
		return "", errors.New("user error")
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		return "", errors.New("balance error")
	}

	language := args["lang"]
	token := FastspinKeyG()
	gameCode := args["gamecode"]
	gameplat := "true"
	if args["deviceType"] == "1" {
		gameplat = "false"
	}

	//playMode := "1"
	//if args["tester"] == "1" {
	//	//playMode = "0"
	//}

	config, curNode := utils.GetPlatConfig(args["uid"], "fastspin", gameCode)
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])

	//password := utils.MD5Hash(playerID)
	params := map[string]interface{}{
		"merchantCode": config.FASTSPIN.MerchantCode,
		"acctInfo": map[string]interface{}{
			"acctId":   playerID,
			"userName": args["username"],
			"currency": "PHP",
			"balance":  balance.Truncate(2),
			//"siteId":   "SITE_USD1",
		},
		"language": fastspinLanguage[language],
		"token":    token,
		"game":     gameCode,
		"acctIp":   args["ip"],
		"mobile":   gameplat,
		"serialNo": utils.UUID(),
		//"fun":    "false",
		//"menuMode":   "true",
		//"exitUrl":    utils.PlatConfig.FASTSPIN.LobbyUrl,
		//"fullScreen": "true",
	}

	requestURI := fmt.Sprintf("%s/api/getAuthorize", config.FASTSPIN.API)
	requestBody, err := helper.JsonMarshal(params)

	headers := map[string]string{
		"Content-Type": "application/json",
		"API":          "getAuthorize",
		"DataType":     "JSON",
		"Digest":       DigestWithKey(config, requestBody),
	}

	body, statusCode, err := helper.HttpDoTimeout(requestBody, "POST", requestURI, headers, apiTimeOut)
	ctx.Logger().Printf("fastspin.Launch.curNode=%d,requestURI=%v,body=%v,statusCode=%v, res=%v, err=%v\n",
		curNode, requestURI, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return "", errors.New("platform login error")
	}

	if statusCode != fasthttp.StatusOK {
		return "", errors.New("fastspin platform login error")
	}

	rsp := FastspinLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return "", fmt.Errorf("fastspin.Launch.Unmarshal.ERR %v", err)
	}

	if rsp.Code == 0 {
		return rsp.GameUrl, nil
	}

	return "", errors.New("platform login error")
}

func FastspinKeyG() string {
	ts := time.Now().In(geminiLoc)
	keyG := fmt.Sprintf("%02d%02d%d", ts.Year()%100, int(ts.Month()), ts.Day())
	keyG += utils.PlatConfig.FASTSPIN.SecurityKey
	return utils.MD5Hash(keyG)
}

// digest 计算 input 和 secretKey 拼接后的 MD5 摘要（input + secretKey）
func DigestWithKey(config utils.PlatCfg_t, input []byte) string {
	buffer := fmt.Sprintf("%s%s", string(input), config.FASTSPIN.SecurityKey)

	return utils.MD5Hash(buffer)
}

func FastspinGameAction(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := FastspinErrorRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
	}

	action := string(ctx.Request.Header.Peek("API"))
	if action == "getBalance" {
		return FastspinGetbalance(ctx)
	} else if action == "transfer" {
		return FastspinGameTransfer(ctx)
	}

	baseRsp.Code = 105
	baseRsp.Msg = "unknown api"

	return baseRsp
}

func FastspinGetbalance(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := FastspinErrorRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
	}

	rsp := FastspinBalanceRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
		Code:         0,
		Msg:          "",
		AcctInfo:     FastspinAcctInfo{},
	}

	req := FastspinBalanceReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 118
		baseRsp.Msg = "data format error"
		ctx.Logger().Printf("FastspinGetbalance.Unmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("FastspinGetbalance.Req=%v\n", string(ctx.PostBody()))
	playerID := req.AcctId
	player := utils.ParsePlayerId(playerID)
	mb, err := utils.MemberFindOne(player)
	if err != nil || mb.State != 0 {
		baseRsp.Code = 50100
		baseRsp.Msg = "invalid player"
		ctx.Logger().Printf("FastspinGetbalance.MemberFind.ERR %s %v\n", req.AcctId, err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 50100
		baseRsp.Msg = "get balance error"
		ctx.Logger().Printf("FastspinGetbalance.MemberBalance.ERR %s %v\n", req.AcctId, err)
		return baseRsp
	}

	rsp.AcctInfo.UserName = mb.Username
	rsp.AcctInfo.AcctId = playerID
	rsp.AcctInfo.Currency = "PHP"
	if balance.IsNegative() {
		balance = decimal.Zero
	}

	rsp.AcctInfo.Balance = balance.Truncate(2)
	return rsp
}

func FastspinGameTransfer(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := FastspinErrorRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
	}

	req := FastspinGameTransferReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 118
		baseRsp.Msg = "data format error"
		ctx.Logger().Printf("FastspinGameTransfer.Unmarshal.ERR %v\n", err)
		return baseRsp
	}

	if req.Type == 1 {
		return fastspinBet(ctx)
	} else if req.Type == 2 {
		return fastspinRefund(ctx)
	} else if req.Type == 4 {
		return fastspinWin(ctx)
	} else if req.Type == 7 {
		return fastspinFunds(ctx)
	}

	baseRsp.Code = 105
	baseRsp.Msg = "unknown type"
	return baseRsp
}

func fastspinBet(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := FastspinErrorRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
	}

	rsp := FastspinTransferRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
		Code:         0,
		Msg:          "",
	}

	req := FastspinTransferReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 118
		baseRsp.Msg = "data format error"
		ctx.Logger().Printf("FastspinBet.Unmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("FastspinBet.Req=%v\n", string(ctx.PostBody()))
	playerID := req.AcctId
	player := utils.ParsePlayerId(playerID)
	mb, err := utils.MemberFindOne(player)
	if err != nil || mb.State != 0 {
		baseRsp.Code = 50100
		baseRsp.Msg = "parse player error"
		ctx.Logger().Printf("FastspinBet.MemberFindOne.ERR %s %s %v\n", req.TransferId, playerID, err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 50100
		baseRsp.Msg = "get balance error"
		ctx.Logger().Printf("FastspinBet.MemberBalance.ERR %s %s %v\n", req.TransferId, playerID, err)
		return baseRsp
	}

	rsp.AcctId = playerID
	rsp.TransferId = req.TransferId
	rsp.MerchantTxId = req.TransferId

	// 投注金额
	//betAmount, _ := decimal.NewFromString(req.Amount)
	betAmount := req.Amount
	betAmount = betAmount.Abs()
	if betAmount.GreaterThan(balance) {
		baseRsp.Code = 50110
		baseRsp.Msg = "balance not enough"
		ctx.Logger().Printf("FastspinBet.Balance.NotEnough %s %s %v\n", req.TransferId, playerID, err)
		return baseRsp
	}

	billNo := fmt.Sprintf("%s", req.TransferId)
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 118
		baseRsp.Msg = "system error"
		ctx.Logger().Printf("FastspinBet.BetFind.ERR %s %v\n", billNo, err)
		return baseRsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		baseRsp.Code = 107
		baseRsp.Msg = "bet already"
		ctx.Logger().Printf("FastspinBet.BetAlready %s %v\n", billNo, err)
		return baseRsp
	}

	gameId := req.GameCode
	pid, ok := fastspinGameIds[gameId]
	if !ok {
		pid = modules.FastspinSlot
	}

	// 解析时间
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("fastspin", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      betAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "fastspin",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, billNo, round, "",
	//	pid, balance, betAmount, ts.UnixMilli(), 2)
	if err != nil {
		ctx.Logger().Printf("FastspinBet.TransExec %s %v\n", req.TransferId, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Truncate(2)
			return rsp
		}

		baseRsp.Code = 118
		baseRsp.Msg = "fund error"
		return baseRsp
	}

	// 实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                   // 用户ID
	//	BillNo:         billNo,                   // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),           // 投注时间
	//	PlatformId:     pid,                      // 接口平台 如 AG MG
	//	Username:       mb.Username,              // 玩家账号
	//	GameClass:      gameType,                 // 游戏类型
	//	GameCode:       gameId,                   // 第三方游戏名称编码
	//	ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
	//	State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),           // 结算时间
	//	Prefix:         utils.Prefix,             // 前缀
	//}
	//utils.RealtimeRebate(gr)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Truncate(2)
		return rsp
	}

	rsp.Balance = balance.Truncate(2)
	return rsp
}

func fastspinWin(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := FastspinErrorRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
	}
	rsp := FastspinTransferRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
		Code:         0,
		Msg:          "",
	}
	req := FastspinTransferReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 118
		baseRsp.Msg = "unmarshal error"
		ctx.Logger().Printf("fastspinWin.Unmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("fastspinWin.Req=%v\n", string(ctx.PostBody()))
	playerID := req.AcctId
	player := utils.ParsePlayerId(playerID)
	mb, err := utils.MemberFindOne(player)
	if err != nil || mb.State != 0 {
		baseRsp.Code = 50100
		baseRsp.Msg = "parse player error"
		ctx.Logger().Printf("fastspinWin.MemberFindOne.ERR %s %s %v\n", req.ReferenceId, playerID, err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 50100
		baseRsp.Msg = "get balance error"
		ctx.Logger().Printf("fastspinWin.MemberBalance.ERR %s %s %v\n", req.ReferenceId, playerID, err)
		return baseRsp
	}

	rsp.AcctId = playerID
	rsp.TransferId = req.TransferId
	rsp.MerchantTxId = req.TransferId

	billNo := req.ReferenceId
	_, err = utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Printf("fastspinWin.BetFind.ERR %s %s %v\n", billNo, req.TransferId, err)
		baseRsp.Code = 118
		baseRsp.Msg = "system error"
		return baseRsp
	}

	if errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Printf("fastspinWin.BetFind.NotFound %s %s %v\n", billNo, req.TransferId, err)
		baseRsp.Code = 118
		baseRsp.Msg = "bet not found"
		return baseRsp
	}

	_, err = utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 118
		baseRsp.Msg = "system error"
		ctx.Logger().Printf("fastspinWin.PayoutFind.ERR %s %v\n", billNo, err)
		return baseRsp
	}

	if err == nil {
		ctx.Logger().Printf("fastspinWin.PayoutAlready %s %v\n", billNo, err)
		rsp.Balance = balance.Truncate(2)
		return rsp
	}

	gameId := req.GameCode
	pid, ok := fastspinGameIds[gameId]
	if !ok {
		pid = modules.FastspinSlot
	}

	winAmount := req.Amount
	//validBetAmount := decimal.Zero

	// 解析时间
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("fastspin", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "fastspin",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, billNo, round, "", pid,
	//	balance, winAmount, ts.UnixMilli(), 2)
	if err != nil {
		ctx.Logger().Printf("fastspinWin.TransExec %s %v\n", billNo, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Truncate(2)
			return rsp
		}

		baseRsp.Code = 118
		baseRsp.Msg = "fund error"
		return baseRsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Truncate(2)
		return rsp
	}
	rsp.Balance = balance.Truncate(2)
	return rsp
}

func fastspinRefund(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := FastspinErrorRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
	}

	rsp := FastspinTransferRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
		Code:         0,
		Msg:          "",
	}
	req := FastspinTransferReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 118
		baseRsp.Msg = "unmarshal error"
		ctx.Logger().Printf("fastspinRefund.Unmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("fastspinRefund.Req=%v\n", string(ctx.PostBody()))
	playerID := req.AcctId
	player := utils.ParsePlayerId(playerID)
	mb, err := utils.MemberFindOne(player)
	if err != nil || mb.State != 0 {
		baseRsp.Code = 50100
		baseRsp.Msg = "parse player error"
		ctx.Logger().Printf("fastspinRefund.MemberFindOne.ERR %s %s %v\n", req.ReferenceId, playerID, err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 50100
		baseRsp.Msg = "余额失败"
		baseRsp.Msg = "get balance error"
		ctx.Logger().Printf("fastspinRefund.MemberBalance.ERR %s %s %v\n", req.ReferenceId, playerID, err)
		return baseRsp
	}

	rsp.AcctId = playerID
	rsp.TransferId = req.TransferId
	rsp.MerchantTxId = req.TransferId

	billNo := req.ReferenceId
	_, err = utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, req.ReferenceId, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 118
		baseRsp.Msg = "system error"
		ctx.Logger().Printf("fastspinRefund.BetFind.ERR %s %s %v\n", billNo, req.TransferId, err)
		return baseRsp
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		baseRsp.Code = 109
		baseRsp.Msg = "bet not found"
		ctx.Logger().Printf("fastspinRefund.BetFind.NotFound %s %s %v\n", billNo, req.TransferId, err)
		return baseRsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 118
		baseRsp.Msg = "system error"
		ctx.Logger().Printf("fastspinRefund.BetCancelFind.ERR %s %v\n", req.ReferenceId, err)
		return baseRsp
	}
	if err == nil {
		ctx.Logger().Printf("fastspinRefund.BetCancelAlready %s %v\n", req.ReferenceId, err)
		rsp.Balance = balance.Truncate(2)
		return rsp
	}

	gameId := req.GameCode
	pid, ok := fastspinGameIds[gameId]
	if !ok {
		pid = modules.FastspinSlot
	}

	// 投注金额
	//betAmount, _ := decimal.NewFromString(req.Amount)
	betAmount := req.Amount
	//// 余额不够取消时
	//if balance.Add(winAmount).IsNegative() {
	//	rsp.Code = 6
	//	rsp.Message = "Already accepted and cannot be canceled"
	//	return rsp
	//}

	//投注
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("fastspin", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      betAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "fastspin",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb,
	//	billNo, round, pid, balance, betAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		ctx.Logger().Printf("fastspinRefund.TransExec.ERR %s %v ", billNo, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Truncate(2)
			return rsp
		}

		baseRsp.Code = 118
		baseRsp.Msg = "fund error"
		return baseRsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Truncate(2)
		return rsp
	}

	rsp.Balance = balance.Truncate(2)
	return rsp
}

func fastspinFunds(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := FastspinErrorRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
	}
	rsp := FastspinTransferRsp{
		SerialNo:     utils.UUID(),
		MerchantCode: utils.PlatConfig.FASTSPIN.MerchantCode,
		Code:         0,
		Msg:          "",
	}
	req := FastspinTransferReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 118
		baseRsp.Msg = "unmarshal error"
		ctx.Logger().Printf("fastspinFunds.Unmarshal.ERR %v\n", err)
		return baseRsp
	}

	ctx.Logger().Printf("fastspinFunds.Req=%v\n", string(ctx.PostBody()))
	playerID := req.AcctId
	player := utils.ParsePlayerId(playerID)
	mb, err := utils.MemberFindOne(player)
	if err != nil || mb.State != 0 {
		baseRsp.Code = 50100
		baseRsp.Msg = "parse player error"
		ctx.Logger().Printf("fastspinFunds.MemberFindOne.ERR %s %s %v\n", req.TransferId, playerID, err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 50100
		baseRsp.Msg = "get balance error"
		ctx.Logger().Printf("fastspinFunds.MemberBalance.ERR %s %s %v\n", req.TransferId, playerID, err)
		return baseRsp
	}
	rsp.AcctId = playerID
	rsp.TransferId = req.TransferId
	rsp.MerchantTxId = req.TransferId

	winAmount := req.Amount
	billNo := req.TransferId
	_, err = utils.TransactionMapFindOne(modules.TransactionPromoWin, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 118
		baseRsp.Msg = "system error"
		ctx.Logger().Printf("fastspinFunds.PromoWinFind.ERR %s %v\n", billNo, err)
		return baseRsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		baseRsp.Code = 107
		baseRsp.Msg = "fund already"
		ctx.Logger().Printf("fastspinFunds.PromoWinAlready %s %v\n", billNo, err)
		return baseRsp
	}

	// 解析时间
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("fastspin", req.GameCode)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  curGame.PlatformId,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "fastspin",
		CashType:    modules.TransactionPromoWin,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionPromoWinExecWithMap(mb, billNo, round,
	//	pid, balance, winAmount, ts.UnixMilli(), 2)
	if err != nil {
		ctx.Logger().Printf("fastspinFunds.TransExec %s %v\n", billNo, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Truncate(2)
			return rsp
		}

		baseRsp.Code = 118
		baseRsp.Msg = "fund error"
		return baseRsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Truncate(2)
		return rsp
	}

	rsp.Balance = balance.Truncate(2)
	return rsp
}
