package platform

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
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

type single_uu_t struct{}

// 试玩游戏启动
func (that single_uu_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

// 场馆注册
func (that single_uu_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

// 游戏启动
func (that single_uu_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "uu", gameCode)
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])

	agentId := config.UU.AgentID
	agentKey := config.UU.AgentKey
	function := "GameLogin"
	dateTime := time.Now().UTC().Format("2006-01-02 15:04:05")
	// 签名
	sign := function + dateTime + agentId + agentKey + playerID
	signature := md5Encrypt(sign)

	params := map[string]string{
		"OperatorId":      agentId,
		"RequestDateTime": dateTime,
		"Signature":       signature,
		"PlayerId":        playerID,
		"Ip":              args["ip"],
		"GameCode":        gameCode,
		"Currency":        "PHP",
		"AuthToken":       playerID,
	}

	requestBody, err := helper.JsonMarshal(params)
	if err != nil {
		return "", errors.New("UU:Launch:helper.JsonMarshal error")
	}

	headers := map[string]string{
		"Content-Type": "application/json",
	}
	requestURI := fmt.Sprintf("%s/GameLogin", config.UU.API)
	statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "UU", requestURI, headers)
	ctx.Logger().Printf("UULaunch curNode=%d, requestURI=%v,body=%v,statusCode=%v,res=%v,err=%v\n",
		curNode, requestURI, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return "", err
	}

	if statusCode != fasthttp.StatusOK {
		return "", errors.New("UULaunch.ResHttpCodeNotOk")
	}

	resp := UULaunchResp{}
	err = helper.JsonUnmarshal(body, &resp)
	if err != nil {
		return "", err
	}

	if resp.Url == "" {
		return "", errors.New("UULaunch.ResURL.Empty")
	}

	return resp.Url, nil
}

// 获取余额
func UUBalance(ctx *fasthttp.RequestCtx) UUBalanceResp {

	reqArgs := ctx.PostArgs().String()
	// 返回结构
	resp := UUBalanceResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UUBalanceReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UUBalance.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	if req.OperatorId != utils.PlatConfig.UU.AgentID &&
		req.OperatorId != utils.SubPlatConfig.UU.AgentID {
		resp.Status = 400
		resp.Description = "Check AgentID error"
		ctx.Logger().Printf("UUBalance.Agent.ERR %s", reqArgs)
		return resp
	}

	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UUBalance.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUBalance.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	uuBalance, _ := balance.Truncate(4).Float64()
	resp.Balance = uuBalance
	return resp
}

// 下注
func UUBet(ctx *fasthttp.RequestCtx) UUCommonResp {

	reqArgs := ctx.PostArgs().String()
	// 返回结构
	resp := UUCommonResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UUBetReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UUBet.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UUBet.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUBet.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}

	resp.OldBalance, _ = balance.Truncate(4).Float64()
	betAmount := decimal.NewFromFloat(req.BetAmount)
	if balance.LessThan(betAmount.Abs()) {
		resp.Status = 400
		resp.Description = "balance not enough"
		ctx.Logger().Printf("UUBet.BalanceNotEnough %s %v", reqArgs, err)
		return resp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	layout := "2006-01-02 15:04:05"
	ts, err := time.ParseInLocation(layout, req.RequestDateTime, time.UTC)
	if err != nil {
		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UUBet.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	billNo := fmt.Sprintf("%d", req.BetId)
	curGame, _ := utils.CacheGameFindOne("uu", req.GameCode)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  modules.UUSlot,
		Amount:      betAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "uu",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, strconv.Itoa(req.BetId), "", "", pid, balance, betAmount, ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.OldBalance, _ = balance.Truncate(4).Float64()
			return resp
		}

		resp.Status = 400
		ctx.Logger().Printf("UUBet.CheckTransaction.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error2"
		ctx.Logger().Printf("UUBet.MemberBalance.ERR2 %s %v", reqArgs, err)
		return resp
	}

	resp.NewBalance, _ = balance.Truncate(4).Float64()

	//utils.SetBetGameCodeCache("uu", billNo, req.GameCode, time.Hour)
	return resp
}

// 游戏结算
func UUGameResult(ctx *fasthttp.RequestCtx) UUCommonResp {

	reqArgs := ctx.PostArgs().String()
	// 返回结构
	resp := UUCommonResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UUGameResultReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UUGameResult.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UUGameResult.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUGameResult.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}
	resp.OldBalance, _ = balance.Truncate(4).Float64()

	var (
		pid          = utils.UUSlot
		gameType     = modules.GameTypeSlot
		platformName = "uu"
		transferId   = strconv.FormatInt(req.ResultId, 10)
	)

	//err = utils.PayoutTransactionExists(transferId, "")
	_, err = utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = 400
		resp.Description = "check payout trans error"
		ctx.Logger().Printf("UUGameResult.CheckPayoutTransaction.ERR %s %v", reqArgs, err)
		return resp
	}
	if err == nil { // 已存在派彩
		return resp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	betAmount := decimal.NewFromFloat(req.BetAmount)

	var (
		layout         = "2006-01-02 15:04:05"
		winLose        = decimal.NewFromFloat(req.WinLose)
		validBetAmount = decimal.NewFromFloat(req.ValidBetAmount)
		payout         = decimal.NewFromFloat(req.Payout)
		roundId        = strconv.Itoa(req.RoundId)
	)

	ts, err := time.ParseInLocation(layout, req.RequestDateTime, time.UTC)
	if err != nil {
		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UUGameResult.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	if payout.GreaterThan(decimal.Zero) {
		curGame, _ := utils.CacheGameFindOne("uu", req.GameCode)
		transArg := utils.TransactionArg{
			BillNo:      transferId,
			OperationNo: "",
			PlatformID:  pid,
			Amount:      payout.Abs(),
			CreatedAt:   ts.UnixMilli(),
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "uu",
			CashType:    modules.TransactionPayout,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionSettleExecWithMap(mb, transferId, "", "", pid, balance, payout.Abs(), ts.UnixMilli(), 1)
		if err != nil {
			resp.Status = 400
			resp.Description = "trans error"
			ctx.Logger().Printf("UUGameResult.Trans.ERR %s %v", reqArgs, err)
			return resp
		}
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		PlatformBillNo: transferId,
		PlatformId:     pid,
		PlatformName:   platformName,
		PlayerName:     req.PlayerId,
		Detail:         "[]",
		GameName:       req.GameName,
		GameCode:       req.GameCode,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      gameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: validBetAmount.String(),
		NetAmount:      winLose.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		RoundId:        roundId,
		Node:           utils.GetOrderGameNode(platformName, mb.Uid, req.GameCode),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		ctx.Logger().Printf("UUGameResult.StreamXAdd.ERR %s %v", reqArgs, err)
	}

	// 实时返水
	gr := modules.GameRebate{
		Uid:            mb.Uid,             // 用户ID
		BillNo:         transferId,         // 平台唯一注单流水号
		BetTime:        ts.UnixMilli(),     // 投注时间
		PlatformId:     pid,                // 接口平台 如 AG MG
		Username:       mb.Username,        // 玩家账号
		GameClass:      gameType,           // 游戏类型
		GameCode:       req.GameCode,       // 第三方游戏名称编码
		ValidBetAmount: betAmount.String(), // 有效投注额度
		State:          1,                  // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
		SettleTime:     ts.UnixMilli(),     // 结算时间
		Prefix:         utils.Prefix,       // 前缀
	}
	utils.RealtimeRebate(gr)

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUGameResult.MemberBalance.ERR2 %s %v", reqArgs, err)
		return resp
	}

	resp.NewBalance, _ = balance.Truncate(4).Float64()
	return resp
}

// 取消下注
func UURollback(ctx *fasthttp.RequestCtx) UUCommonResp {

	reqArgs := ctx.PostArgs().String()
	// 返回结构
	resp := UUCommonResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UURollbackReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UURollback.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UURollback.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UURollback.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}

	resp.OldBalance, _ = balance.Truncate(4).Float64()
	//_, err = utils.BetTransactionFindOne(strconv.Itoa(req.BetId), "")
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, strconv.Itoa(req.BetId), "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = 400
		resp.Description = "check payout trans error"
		ctx.Logger().Printf("UURollback.CheckPayoutTransaction.ERR %s %v", reqArgs, err)
		return resp
	}

	layout := "2006-01-02 15:04:05"
	ts, err := time.ParseInLocation(layout, req.RequestDateTime, time.UTC)
	if err != nil {
		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UURollback.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	pid := utils.UUSlot
	amount := decimal.NewFromFloat(req.BetAmount)
	curGame, _ := utils.CacheGameFindOne("uu", req.GameCode)
	transArg := utils.TransactionArg{
		BillNo:      strconv.Itoa(req.BetId),
		OperationNo: "",
		PlatformID:  pid,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "uu",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb, strconv.Itoa(req.BetId), "", pid, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.OldBalance, _ = balance.Truncate(4).Float64()
			return resp
		}

		resp.Status = 400
		resp.Description = "trans error"
		ctx.Logger().Printf("UURollback.Trans.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UURollback.MemberBalance.ERR2 %s %v", reqArgs, err)
		return resp
	}

	resp.NewBalance, _ = balance.Truncate(4).Float64()
	return resp
}

// 现金奖励
func UUCashBonus(ctx *fasthttp.RequestCtx) UUCommonResp {

	reqArgs := ctx.PostArgs().String()
	// 返回结构
	resp := UUCommonResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UUCashBonusReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UUCashBonus.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UUCashBonus.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUCashBonus.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}
	resp.OldBalance, _ = balance.Truncate(4).Float64()

	trx, err := utils.TransactionFindOneByMap(modules.TransactionPromoPayout, mb.Uid, req.TranId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = 400
		resp.Description = "ck trans error"
		ctx.Logger().Printf("UUCashBonus.CheckTransaction.ERR %s %v", reqArgs, err)
		return resp
	}
	if err == nil {
		beforeAmount, _ := decimal.NewFromString(trx.BeforeAmount)
		resp.OldBalance, _ = beforeAmount.Truncate(4).Float64()
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		resp.NewBalance, _ = afterAmount.Truncate(4).Float64()
		return resp
	}

	layout := "2006-01-02 15:04:05"
	ts, err := time.ParseInLocation(layout, req.RequestDateTime, time.UTC)
	if err != nil {
		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UUCashBonus.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	pid := utils.UUSlot
	payout := decimal.NewFromFloat(req.Payout)
	//curGame, _ := utils.GetGameByBillNo()
	//todo  获取游戏合规状态
	transArg := utils.TransactionArg{
		BillNo:      req.TranId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      payout.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      true,
		Provider:    "uu",
		CashType:    modules.TransactionPromoPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.UUTransactionBonusWinExec(mb, req.TranId, "", pid, balance, payout.Abs(), ts.UnixMilli())
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			beforeAmount, _ := decimal.NewFromString(trx.BeforeAmount)
			resp.OldBalance, _ = beforeAmount.Truncate(4).Float64()
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			resp.NewBalance, _ = afterAmount.Truncate(4).Float64()
			return resp
		}

		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UUCashBonus.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUCashBonus.MemberBalance.ERR2 %s %v", reqArgs, err)
		return resp
	}

	resp.NewBalance, _ = balance.Truncate(4).Float64()
	return resp
}

func UUJackpot(ctx *fasthttp.RequestCtx) UUCommonResp {

	reqArgs := ctx.PostArgs().String()
	// 返回结构
	resp := UUCommonResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UUJackpotReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UUJackpot.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UUJackpot.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUJackpot.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}
	resp.OldBalance, _ = balance.Truncate(4).Float64()

	trx, err := utils.TransactionFindOneByMap(modules.TransactionJackPotWin, mb.Uid, req.TranId, "", "", 1)
	//trx, err := utils.UUJackPotWinTransactionFindOne(req.TranId, "")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUJackpot.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}
	if err == nil {
		beforeAmount, _ := decimal.NewFromString(trx.BeforeAmount)
		resp.OldBalance, _ = beforeAmount.Truncate(4).Float64()
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		resp.NewBalance, _ = afterAmount.Truncate(4).Float64()
		return resp
	}

	layout := "2006-01-02 15:04:05"
	ts, err := time.ParseInLocation(layout, req.RequestDateTime, time.UTC)
	if err != nil {
		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UUJackpot.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	payout := decimal.NewFromFloat(req.Payout)
	//todo  获取游戏合规状态
	transArg := utils.TransactionArg{
		BillNo:      req.TranId,
		OperationNo: "",
		PlatformID:  utils.UUSlot,
		Amount:      payout.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      true,
		Provider:    "uu",
		CashType:    modules.TransactionJackPotWin,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.UUTransactionJackPotWinExec(mb, req.TranId, "", pid, balance, payout.Abs(), ts.UnixMilli())
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			beforeAmount, _ := decimal.NewFromString(trx.BeforeAmount)
			resp.OldBalance, _ = beforeAmount.Truncate(4).Float64()
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			resp.NewBalance, _ = afterAmount.Truncate(4).Float64()
			return resp
		}

		resp.Status = 400
		resp.Description = "trans error"
		ctx.Logger().Printf("UUJackpot.Transaction.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUJackpot.MemberBalance.ERR2 %s %v", reqArgs, err)
		return resp
	}

	resp.NewBalance, _ = balance.Truncate(4).Float64()

	fmt.Println("UUJackpot SUCCESS ", resp)
	return resp
}

func UUBuyIn(ctx *fasthttp.RequestCtx) UUCommonResp {

	reqArgs := ctx.PostArgs().String()
	// 返回结构
	resp := UUCommonResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UUBuyInReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UUBuyIn.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UUBuyIn.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUBuyIn.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}
	resp.OldBalance, _ = balance.Truncate(4).Float64()

	layout := "2006-01-02 15:04:05"
	ts, err := time.ParseInLocation(layout, req.RequestDateTime, time.UTC)
	if err != nil {
		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UUBuyIn.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	amount := decimal.NewFromFloat(req.Amount)
	sessionId := strconv.FormatInt(req.SessionId, 10)
	curGame, _ := utils.CacheGameFindOne("uu", req.GameCode)
	transArg := utils.TransactionArg{
		BillNo:      sessionId,
		OperationNo: "",
		PlatformID:  modules.UUSlot,
		Remark:      sessionId,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "uu",
		CashType:    modules.TransactionAdjustPlus,
	}

	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionAdjustExecWithMap(mb, sessionId, "", platformID, sessionId, balance, amount.Abs(), cashType, ts.UnixMilli(), 1)
	if err != nil {
		resp.Status = 400
		resp.Description = "trans error"
		ctx.Logger().Printf("UUBuyIn.Transaction.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUBuyIn.MemberBalance.ERR2 %s %v", reqArgs, err)
		return resp
	}

	resp.NewBalance, _ = balance.Truncate(4).Float64()
	return resp
}

func UUBuyOut(ctx *fasthttp.RequestCtx) UUCommonResp {

	reqArgs := ctx.PostArgs().String()
	// 返回结构
	resp := UUCommonResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UUBuyOutReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UUBuyOut.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UUBuyOut.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUBuyOut.MemberBalance.ERR %s %v", reqArgs, err)
		return resp
	}
	resp.OldBalance, _ = balance.Truncate(4).Float64()

	layout := "2006-01-02 15:04:05"
	ts, err := time.ParseInLocation(layout, req.RequestDateTime, time.UTC)
	if err != nil {
		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UUBuyOut.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	payout := decimal.NewFromFloat(req.Payout)
	sessionId := strconv.FormatInt(req.SessionId, 10)
	curGame, _ := utils.CacheGameFindOne("uu", req.GameCode)
	transArg := utils.TransactionArg{
		BillNo:      sessionId,
		OperationNo: "",
		PlatformID:  modules.UUSlot,
		Remark:      sessionId,
		Amount:      payout.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "uu",
		CashType:    modules.TransactionAdjustDiv,
	}

	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionAdjustExecWithMap(mb, sessionId, "", platformID, sessionId, balance, payout.Abs(), cashType, ts.UnixMilli(), 1)
	if err != nil {
		resp.Status = 400
		resp.Description = "trans error"
		ctx.Logger().Printf("UUBuyOut.Transaction.ERR %s %v", reqArgs, err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 400
		resp.Description = "get balance error"
		ctx.Logger().Printf("UUBuyOut.MemberBalance.ERR2 %s %v", reqArgs, err)
		return resp
	}

	resp.NewBalance, _ = balance.Truncate(4).Float64()
	return resp
}

func UUUpdateGameResult(ctx *fasthttp.RequestCtx) UUUpdateGameResultResp {

	reqArgs := ctx.PostArgs().String()
	resp := UUUpdateGameResultResp{
		Status:           200,
		Description:      "Success",
		ResponseDateTime: time.Now().UTC().Format("2006-01-02 15:04:05"),
	}

	var req UUUpdateGameResultReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &req); err != nil {
		resp.Status = 400
		resp.Description = "Invalid request format"
		ctx.Logger().Printf("UUUpdateGameResult.Unmarshal.ERR %s %v", reqArgs, err)
		return resp
	}

	// 玩家校验
	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = 400
		resp.Description = "parse player error"
		ctx.Logger().Printf("UUUpdateGameResult.MemberFindOne.ERR %s %v", reqArgs, err)
		return resp
	}

	layout := "2006-01-02 15:04:05"
	ts, err := time.ParseInLocation(layout, req.TranDateTime, time.UTC)
	if err != nil {
		resp.Status = 400
		resp.Description = "parse time error"
		ctx.Logger().Printf("UUUpdateGameResult.ParseTime.ERR %s %v", reqArgs, err)
		return resp
	}

	transferId := strconv.FormatInt(req.ResultId, 10)
	totalAmount := decimal.NewFromFloat(req.TotalAmount)
	totalPayout := decimal.NewFromFloat(req.TotalPayout)

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(transferId, 0),
		"bill_no":          transferId,
		"state":            1,
		"bet_amount":       totalAmount.String(),
		"valid_bet_amount": totalAmount.String(),
		"net_amount":       totalPayout.String(),
		"rebate_amount":    "0",
		"settle_time":      ts.UnixMilli(),
		"updated_at":       ts.UnixMilli(),
	}

	bytes, _ := helper.JsonMarshal(record)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		ctx.Logger().Printf("UUUpdateGameResult.StreamXAdd.ERR %s %v", reqArgs, err)
	}

	return resp
}

func md5Encrypt(text string) string {
	hash := md5.Sum([]byte(text))
	hashStr := hex.EncodeToString(hash[:])
	return hashStr
}
