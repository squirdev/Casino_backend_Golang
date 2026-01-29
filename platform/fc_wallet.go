package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
	"strconv"
	"strings"
	"time"
)

var (
	fcLanguage = map[string]int{
		"zh_CN": 2, //简体中文
		"en_US": 1, //英语
		"vi_VN": 3, //越南语
		"pt_BR": 9, //葡萄牙语
		"th_TH": 4, //泰语
		"ko_KR": 8, //韩语
		"hi_IN": 5, //印地语
		"in_ID": 5, //印尼语
	}
)

type single_fachai_t struct{}

// 试玩游戏启动
func (single_fachai_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_fachai_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_fachai_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameId, err := strconv.Atoi(args["gamecode"])
	if err != nil {
		return "", errors.New("game code error")
	}

	config, curNode := utils.GetPlatConfig(args["uid"], "fc", args["gamecode"])
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])
	gameType := []int{1, 2}
	login := FCLoginRequest{
		MemberAccount:    playerID,
		GameID:           gameId,
		LanguageID:       fcLanguage[args["lang"]],
		GameHallGameType: gameType,
		CloseFeatureBuy:  false,
		IsLandscapeGame:  false,
		HomeUrl:          config.FC.HomeUrl,
	}

	bytesJson, _ := helper.JsonMarshal(login)
	btyesParams, err := utils.AesECBEncrypt(bytesJson, []byte(config.FC.AgentKey))
	if err != nil {
		fmt.Println("fachai AesECBEncrypt error", err)
		return "", errors.New("platform login error")
	}

	sign := utils.MD5Hash(string(bytesJson))
	params := map[string]string{
		"AgentCode": config.FC.AgentID,
		"Currency":  "PHP",
		"Params":    btyesParams,
		"Sign":      sign,
	}
	requestBody := utils.ParamEncode(params)

	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/Login", config.FC.API)
	statusCode, body, err := utils.HttpPostWithPushLog([]byte(requestBody), args["username"], "FC", requestURI, headers)
	ctx.Logger().Printf("fachai.Launch.curNode=%d, requestURI=%s, body=%v, signStr=%v, statusCode:%d, res:%s, err=%v",
		curNode, requestURI, requestBody, string(bytesJson), statusCode, string(body), err)
	if err != nil {
		return "", err
	}

	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("statusCode=%v", statusCode)
	}

	result := FCLoginResponse{}
	err = helper.JsonUnmarshal(body, &result)
	if err != nil {
		return "", err
	}

	if result.Result != 0 {
		return "", fmt.Errorf("result=%v", string(body))
	}

	return result.Url, nil
}

// AgentCode=FLBT&Currency=PHP&Params=u2FiVPkBEJ%2F0a1nRSRnxes6ync9bhinOcIJLbgXbhc4xvraarTiGhlbTjZwbRtAEPrh8EVzmeFZF6xsRWlgaIAy0rP4MAqJor0o7HwC9uKbnE%2F%2FIgwFTIE6KdigOicrM&Sign=c2f664f30dbf0ab052db7ce0b38e71f0
func fcUnpack(ctx *fasthttp.RequestCtx) ([]byte, error) {

	ctx.Logger().Printf("fcUnpack.PostArgs=%v\n", ctx.PostArgs().String())
	agentCode := string(ctx.PostArgs().Peek("AgentCode"))
	//currency := string(ctx.PostArgs().Peek("Currency"))
	params := ctx.PostArgs().Peek("Params")
	//sign := string(ctx.PostArgs().Peek("Sign"))

	if agentCode != utils.SubPlatConfig.FC.AgentID && agentCode != utils.PlatConfig.FC.AgentID {
		ctx.Logger().Printf("fcUnpack.agentCode.err=\n")
		return nil, errors.New("fachai agent error")
	}

	payload, err := utils.AesECBDecrypt(params, []byte(utils.SubPlatConfig.FC.AgentKey))
	if err != nil {
		ctx.Logger().Printf("fcUnpack.AesECBDecrypt.err=%v\n", err)
		return nil, errors.New("fachai params error")
	}

	ctx.Logger().Printf("fcUnpack.path=%v,payload=%v\n", string(ctx.Request.URI().Path()), string(payload))
	return payload, nil
}

func fcUnpackNew[T any](ctx *fasthttp.RequestCtx, action string) (T, error) {

	var rsp T

	agentCode := string(ctx.PostArgs().Peek("AgentCode"))
	params := ctx.PostArgs().Peek("Params")

	if agentCode != utils.SubPlatConfig.FC.AgentID && agentCode != utils.PlatConfig.FC.AgentID {
		fmt.Println("fcUnpackNew.agentCode.err", action, agentCode)
		return rsp, errors.New("check error")
	}

	payload, err := utils.AesECBDecrypt(params, []byte(utils.SubPlatConfig.FC.AgentKey))
	if err != nil {
		ctx.Logger().Printf("fcUnpackNew.SubPlatConfig.AesECBDecrypt.action=%s err=%v\n", action, err)
	} else {
		err = helper.JsonUnmarshal(payload, &rsp)
		if err == nil {
			return rsp, nil
		}
		ctx.Logger().Printf("fcUnpackNew.SubPlatConfig.Unmarshal.action=%s err=%v\n", action, err)
	}

	payload, err = utils.AesECBDecrypt(params, []byte(utils.PlatConfig.FC.AgentKey))
	if err != nil {
		ctx.Logger().Printf("fcUnpackNew.PlatConfig.AesECBDecrypt.action=%s err=%v\n", action, err)
		return rsp, errors.New("check error")
	}

	err = helper.JsonUnmarshal(payload, &rsp)
	if err != nil {
		ctx.Logger().Printf("fcUnpackNew.format.action=%s err=%v\n", action, err)
		return rsp, errors.New("payload format error")
	}

	ctx.Logger().Printf("fcUnpackNew.path=%v,payload=%v\n", string(ctx.Request.URI().Path()), string(payload))
	return rsp, nil
}

// 获取余额
func FCGetBalance(ctx *fasthttp.RequestCtx) FCWalletRsp {

	rsp := FCWalletRsp{
		Result:     999,
		MainPoints: 0,
	}

	req, err := fcUnpackNew[FCBalancePayload](ctx, "GetBalance")
	if err != nil {
		rsp.Result = 500
		rsp.ErrorText = err.Error()
		return rsp
	}

	playerId := utils.ParsePlayerId(req.MemberAccount)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.ErrorText = "member state error"
		fmt.Println("fachai FachaiGetBalance MemberFindOne err:", err, " state:", mb.State)
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "member balance error"
		fmt.Println("fachai FachaiGetBalance MemberBalance err:", err)
		return rsp
	}

	rsp.Result = 0
	rsp.MainPoints, _ = balance.Truncate(3).Float64()
	return rsp
}

// 下注信息及游戏结果
func FCBetNInfo(ctx *fasthttp.RequestCtx) FCWalletRsp {

	rsp := FCWalletRsp{
		Result:     999,
		MainPoints: 0,
	}

	req, err := fcUnpackNew[FCBetNInfoPayload](ctx, "BetNInfo")
	if err != nil {
		rsp.Result = 500
		rsp.ErrorText = err.Error()
		return rsp
	}

	gameId := fmt.Sprintf("%d", req.GameID)

	g, err := utils.CacheGameFindOne("fc", gameId)
	if err != nil {
		ctx.Logger().Printf("FCBetNInfo.CacheGameFindOne.gameId=%s err=%v", gameId, err)
	} else {
		switch g.Maintained {
		case "2", "3":
			utils.TgSend(fmt.Sprintf("pp.Maintained.%v,%v,%v", g.GameId, g.EnName, req.MemberAccount))
			rsp.ErrorText = "game is under maintenance."
			return rsp
		}
	}

	playerId := utils.ParsePlayerId(req.MemberAccount)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Result = 500
		rsp.ErrorText = "Invalid username."
		fmt.Println("fachai FachaiBetNInfo MemberFindOne error :", err, " state:", mb.State)
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiBetNInfo MemberBalance 1 error :", err)
		return rsp
	}

	betAmount := decimal.NewFromFloat(req.Bet)
	if balance.LessThan(betAmount.Abs()) {
		rsp.Result = 203
		rsp.ErrorText = "Your Cash Balance not enough."
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, req.BankID, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.ErrorText = "Failed"
		fmt.Println("FachaiBetNInfo.BetTransactionFindOne.ERR", req.BankID, err)
		return rsp
	}

	if err == nil {
		rsp.Result = 0
		rsp.MainPoints, _ = balance.Truncate(3).Float64()
		return rsp
	}

	winAmount := decimal.NewFromFloat(req.Win)
	netAmount := winAmount.Sub(betAmount)
	ts := time.UnixMilli(req.Ts)
	//投注
	transArg := utils.TransactionBetAndPayoutArg{
		BillNo:      req.BankID,
		OperationNo: req.RecordID,
		PlatformID:  g.PlatformId,
		BetAmount:   betAmount.Abs(),
		PriceAmount: winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "fc",
	}
	err = utils.TransactionBetAndPayout(mb, transArg)
	//err = utils.TransactionSlotBetNSettleExecWithMap(mb, req.BankID, req.RecordID, g.PlatformId, balance, betAmount.Abs(), winAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR fc %s %v", req.BankID, err)
			rsp.Result = 0
			rsp.MainPoints, _ = balance.Truncate(3).Float64()
			return rsp
		}

		rsp.Result = 999
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiBetNInfo TransactionSlotBetNSettleExec error :", err)
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(req.BankID, 0),
		BillNo:         req.BankID,
		PlatformBillNo: req.RecordID,
		PlatformId:     g.PlatformId,
		PlatformName:   "FC",
		PlayerName:     req.MemberAccount,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      g.GameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(), //有效投注等于投注金额
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1, //投付模式，注单默认就是1
		BetTime:        ts.UnixMilli(),
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("fc", mb.Uid, gameId),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(&gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiBetNInfo MemberBalance 2 error :", err)
		return rsp
	}
	rsp.Result = 0
	rsp.MainPoints, _ = balance.Truncate(3).Float64()
	return rsp
}

// 取消下注與游戏结果
func FCCancelBetNInfo(ctx *fasthttp.RequestCtx) FCWalletRsp {

	rsp := FCWalletRsp{
		Result:     999,
		MainPoints: 0,
	}

	req, err := fcUnpackNew[FCCancelBetNInfoPayload](ctx, "CancelBetNInfo")
	if err != nil {
		rsp.Result = 500
		rsp.ErrorText = err.Error()
		return rsp
	}

	playerId := utils.ParsePlayerId(req.MemberAccount)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Result = 500
		rsp.ErrorText = "Invalid username."
		fmt.Println("fachai FachaiCancelBetNInfo MemberFindOne error :", err, " state:", mb.State)
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiCancelBetNInfo MemberBalance 1 error ", err)
		return rsp
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, req.BankID, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Result = 999
		rsp.ErrorText = "Failed"
		fmt.Println("FachaiCancelBetNInfo.BetTransactionFindOne.ER", req.BankID, err)
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionSettledBetCancel, mb.Uid, req.BankID, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Result = 999
		rsp.ErrorText = "Failed"
		fmt.Println("fcBetCancelERR", req.BankID, err)
		return rsp
	}

	if err == nil {
		rsp.Result = 0
		rsp.MainPoints, _ = balance.Truncate(3).Float64()
		return rsp
	}

	ts := time.UnixMilli(req.Ts)
	amount, _ := decimal.NewFromString(trans.Amount)
	gameId := fmt.Sprintf("%d", req.GameID)
	g, err := utils.CacheGameFindOne("fc", gameId)
	if err != nil {
		ctx.Logger().Printf("FCCancelBetNInfo.CacheGameFindOne.ERR %s %v\n", gameId, err)
		rsp.ErrorText = "Failed"
		return rsp
	}

	transArg := utils.TransactionArg{
		BillNo:      req.BankID,
		OperationNo: "",
		PlatformID:  g.PlatformId,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "fc",
		CashType:    modules.TransactionSettledBetCancel,
	}
	err = utils.TransactionSettleCancel(mb, transArg)
	//取消投注
	//err = utils.TransactionSlotBetNSettleCancelExecWithMap(mb, req.BankID, "", g.PlatformId,
	//	modules.TransactionSettledBetCancel, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Result = 0
			rsp.MainPoints, _ = balance.Truncate(3).Float64()
			ctx.Logger().Printf("1062ERR fc %s %v", req.BankID, err)
			return rsp
		}

		rsp.Result = 999
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiCancelBetNInfo TransactionSlotBetNSettleCancelExec error ", err)
		return rsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(req.BankID, 0),
		"bill_no":          req.BankID,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
	}
	bytes, _ := helper.JsonMarshal(&record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiCancelBetNInfo MemberBalance 2 error ", err)
		return rsp
	}

	rsp.Result = 0
	rsp.MainPoints, _ = balance.Truncate(3).Float64()
	return rsp
}

// 下注
func FCBet(ctx *fasthttp.RequestCtx) FCWalletRsp {

	rsp := FCWalletRsp{
		Result:     999,
		MainPoints: 0,
	}

	req, err := fcUnpackNew[FCBetPayload](ctx, "Bet")
	if err != nil {
		rsp.Result = 500
		rsp.ErrorText = err.Error()
		return rsp
	}

	gameId := fmt.Sprintf("%d", req.GameID)

	g, err := utils.CacheGameFindOne("fc", gameId)
	if err != nil {
		ctx.Logger().Printf("FCBet.CacheGameFindOne.gameId=%s err=%v", gameId, err)
	} else {
		switch g.Maintained {
		case "2", "3":
			utils.TgSend(fmt.Sprintf("pp.Maintained.%v,%v,%v", g.GameId, g.EnName, req.MemberAccount))
			rsp.ErrorText = "game is under maintenance."
			return rsp
		}
	}

	playerId := utils.ParsePlayerId(req.MemberAccount)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Result = 500
		rsp.ErrorText = "Invalid username."
		fmt.Println("fachai FachaiBet MemberFindOne error :", err, " state:", mb.State)
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiBet MemberBalance 1 error ", err)
		return rsp
	}

	amount := decimal.NewFromFloat(req.Bet)
	// 输赢金额加余额是否大于0
	if balance.LessThan(amount.Abs()) {
		rsp.Result = 203
		rsp.ErrorText = "Your Cash Balance not enough."
		fmt.Println("fachai FachaiBet Balance not enough")
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, req.BetID, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.ErrorText = "Failed"
		fmt.Println("FachaiBet.TransactionMapFindOne.ERR", req.BetID, err)
		return rsp
	}

	if err == nil {
		rsp.Result = 0
		rsp.MainPoints, _ = balance.Truncate(3).Float64()
		return rsp
	}

	ts := time.UnixMilli(req.Ts)
	transArg := utils.TransactionArg{
		BillNo:      req.BetID,
		OperationNo: "",
		PlatformID:  modules.FCSlot,
		Amount:      amount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "fc",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, req.BetID, "", "", modules.FCSlot, balance, amount, ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR fc %s %v", req.BetID, err)
			rsp.MainPoints, _ = balance.Truncate(3).Float64()
			return rsp
		}

		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiBet TransactionBetExec error ", err)
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(req.BetID, 0),
		BillNo:         req.BetID,
		PlatformBillNo: req.RecordID,
		PlatformId:     g.PlatformId,
		PlatformName:   "FC",
		PlayerName:     req.MemberAccount,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      g.GameType,
		BetAmount:      amount.String(),
		ValidBetAmount: "0",
		NetAmount:      "0",
		Tester:         mb.Tester,
		State:          0,
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("fc", mb.Uid, gameId),
	}

	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(&gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 实时返水
	//utils.RealtimeRebate(gm)

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiBet MemberBalance 2 error ", err)
		return rsp
	}

	rsp.MainPoints, _ = balance.Truncate(3).Float64()
	rsp.Result = 0
	return rsp
}

func FCCancelBet(ctx *fasthttp.RequestCtx) FCWalletRsp {

	rsp := FCWalletRsp{
		Result:     999,
		MainPoints: 0,
	}

	req := FCCancelBetPayload{}
	req, err := fcUnpackNew[FCCancelBetPayload](ctx, "CancelBet")
	if err != nil {
		rsp.Result = 500
		rsp.ErrorText = err.Error()
		return rsp
	}

	playerId := utils.ParsePlayerId(req.MemberAccount)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Result = 500
		rsp.ErrorText = "Invalid username."
		fmt.Println("fachai:FCCancelBet:MemberFindOne:", err)
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai:FCCancelBet:MemberBalance:", err)
		return rsp
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, req.BetID, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Result = 0
		rsp.ErrorText = "Failed"
		fmt.Println("FCCancelBet:BetTransactionFindOne.ERR", req.BetID, err)
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, req.BetID, req.RecordID, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Result = 0
		rsp.ErrorText = "Failed"
		fmt.Println("FCCancelBetCheckCancelExistERR", mb.Uid, req.BetID, req.RecordID, err)
		return rsp
	}

	if err == nil {
		fmt.Println("FCCancelBetCancelAlready", mb.Uid, req.BetID, req.RecordID)
		rsp.MainPoints, _ = balance.Truncate(3).Float64()
		return rsp
	}

	gameId := fmt.Sprintf("%d", req.GameID)
	g, err := utils.CacheGameFindOne("fc", gameId)
	if err != nil {
		ctx.Logger().Printf("%v\n", err)
		rsp.ErrorText = "Failed"
		return rsp
	}

	ts := time.UnixMilli(req.Ts)
	amount, _ := decimal.NewFromString(trans.Amount)
	transArg := utils.TransactionArg{
		BillNo:      req.BetID,
		OperationNo: req.RecordID,
		PlatformID:  g.PlatformId,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "fc",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb, req.BetID, req.RecordID, g.PlatformId, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR fc %s %v", req.BetID, err)
			rsp.MainPoints, _ = balance.Truncate(3).Float64()
			return rsp
		}

		rsp.ErrorText = "Failed"
		ctx.Logger().Printf("FCCancelBet.TransactionBetCancel.ERR %s %v", req.BetID, err)
		return rsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(req.BetID, 0),
		"bill_no":          req.BetID,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
	}
	bytes, _ := helper.JsonMarshal(&record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.MainPoints, _ = balance.Truncate(3).Float64()
	rsp.Result = 0
	return rsp
}

func FCSettle(ctx *fasthttp.RequestCtx) FCWalletRsp {

	rsp := FCWalletRsp{
		Result:     999,
		MainPoints: 0,
	}

	req, err := fcUnpackNew[FCSettlePayload](ctx, "Settle")
	if err != nil {
		rsp.Result = 500
		rsp.ErrorText = err.Error()
		return rsp
	}

	playerId := utils.ParsePlayerId(req.MemberAccount)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.ErrorText = "Invalid username."
		fmt.Println("fachai FachaiSettle MemberFindOne error ", err, " state:", mb.State)
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiSettle MemberBalance 1 error ", err)
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, req.BankID, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.ErrorText = "Failed"
		fmt.Println("FachaiSettle.TransactionMapFindOne.ERR", req.BankID, err)
		return rsp
	}

	if err == nil {
		rsp.MainPoints, _ = balance.Truncate(3).Float64()
		return rsp
	}

	var (
		ts         = utils.UTCUnixMilli(ctx)
		batchOrder []utils.BatchOrder
		records    []map[string]interface{}
	)

	gameId := fmt.Sprintf("%d", req.GameID)
	g, err := utils.CacheGameFindOne("fc", gameId)
	if err != nil {
		ctx.Logger().Printf("FCSettle.CacheGameFindOne.ERR %s %v\n", gameId, err)
		rsp.ErrorText = "Failed"
		return rsp
	}

	isCmpl := utils.GameIsCompliance(g)
	for _, v := range req.SettleBetIDs {
		batchOrder = append(batchOrder, utils.BatchOrder{
			BillNo:      v.BetID,
			OperationNo: req.RecordID,
			PlatformID:  g.PlatformId,
			Amount:      decimal.NewFromFloat(v.Win),
			IsCmpl:      isCmpl,
		})

		betAmount := decimal.NewFromFloat(v.Bet)
		netAmount := decimal.NewFromFloat(v.WinLose)
		validBetAmount := decimal.NewFromFloat(v.ValidBet)

		records = append(records, map[string]interface{}{
			"bill_no_hash":     utils.Xxhash(v.BetID, 0),
			"bill_no":          v.BetID,
			"state":            1,
			"bet_amount":       betAmount.String(),
			"valid_bet_amount": validBetAmount.String(),
			"net_amount":       netAmount.String(),
			"rebate_amount":    "0",
			"settle_time":      ts,
			"updated_at":       ts,
		})
	}

	transArg := utils.BatchTransArg{
		GenType:   1,
		Provider:  "fc",
		CreatedAt: ts,
		CashType:  modules.TransactionPayout,
		Bets:      batchOrder,
	}

	winAmount := decimal.NewFromFloat(req.Win)
	if isCmpl {
		transArg.CmplAmount = winAmount.Abs()
	} else {
		transArg.PriAmount = winAmount.Abs()
	}

	err = utils.TransactionBatchAdd(mb, transArg)
	//err = utils.TransactionsIndependentSettleExeWithMap(mb, g.PlatformId, batchOrder, balance, winAmount.Abs(), ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Result = 0
			rsp.MainPoints, _ = balance.Truncate(3).Float64()
			ctx.Logger().Printf("1062ERR fc %v", err)
			return rsp
		}

		rsp.ErrorText = "Failed"
		return rsp
	}

	for _, record := range records {
		bytes, _ := helper.JsonMarshal(&record)
		//err = utils.RocketPublish("game_record", bytes)
		_, err = utils.StreamXAdd("game_record", bytes)
		if err != nil {
			fmt.Println("RocketPublish", err)
		}
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		fmt.Println("fachai FachaiSettle MemberBalance 2 error ", err)
		return rsp
	}
	rsp.Result = 0
	rsp.MainPoints, _ = balance.Truncate(3).Float64()
	return rsp
}

// fcUnpack.path=/activity,payload={"List":[{"eventID":"68db5e8adb99ed2167dc84a5","memberAccount":"fat_9112233445","gameID":22043,"bankID":"68db5ea48790a6410e12614d","trsID":"68db5e9dcd4e8b6dfd5ed669","points":1.08,"createTime":"2025-09-30 00:37:56","eventType":"FREE_SPIN"}],"ts":"1759207076254","Ts":1759207076254}
func FCEventSettle(ctx *fasthttp.RequestCtx) FCWalletRsp {

	rsp := FCWalletRsp{
		Result:     999,
		MainPoints: 0,
	}

	req, err := fcUnpackNew[FCEventPayload](ctx, "EventSettle")
	if err != nil {
		rsp.Result = 500
		rsp.ErrorText = err.Error()
		return rsp
	}

	for _, v := range req.List {
		fcLoc := time.FixedZone("UTC-4", -4*60*60)
		ts, err := time.ParseInLocation(time.DateTime, v.CreateTime, fcLoc)
		if err != nil {
			ctx.Logger().Printf("FCEventSettle.time.ParseInLocation.CreateTime=%v,err=%v", v.CreateTime, err)
			return rsp
		}

		playerId := utils.ParsePlayerId(v.MemberAccount)
		mb, err := utils.MemberFindOne(playerId)
		if err != nil || mb.State != 0 {
			ctx.Logger().Printf("FCEventSettle.MemberFindOne.err=%v,mb=%+v\n", err, mb)
			continue
		}

		//balance, err := utils.MemberBalance(mb.Uid)
		//if err != nil {
		//	ctx.Logger().Printf("FCEventSettle.MemberBalance.err=%v\n", err)
		//	continue
		//}
		gameId := fmt.Sprintf("%d", v.GameID)
		g, err := utils.CacheGameFindOne("fc", gameId)
		if err != nil {
			ctx.Logger().Printf("%v\n", err)
			rsp.ErrorText = "Failed"
			return rsp
		}
		amount := decimal.NewFromFloat(v.Points)
		_, err = utils.TransactionMapFindOne(modules.TransactionPromoWin, mb.Uid, v.BankID, v.EventID, g.PlatformId, 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger().Printf("FCEventSettle.TransactionMapFindOne.err=%v\n", err)
			continue
		}

		transArg := utils.TransactionArg{
			BillNo:      v.BankID,
			OperationNo: v.EventID,
			PlatformID:  g.PlatformId,
			Amount:      amount.Abs(),
			CreatedAt:   ts.UnixMilli(),
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(g),
			Provider:    "fc",
			CashType:    modules.TransactionPayout,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionPromoWinExecWithMap(mb, v.BankID, v.EventID, g.PlatformId, balance, amount.Abs(), ts.UnixMilli(), 1, modules.TransactionPayout)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				ctx.Logger().Printf("1062ERR fc %s %v", v.BankID, err)
				continue
			}
			ctx.Logger().Printf("FCEventSettle.TransactionAdd.ERR %s %v\n", v.BankID, err)
			continue
		}

		domain, _ := utils.GetLoginDomain(mb.Uid)
		gm := modules.GameRecord{
			Id:             helper.GenId(),
			BillNoHash:     utils.Xxhash(v.BankID, 0),
			BillNo:         v.BankID,
			PlatformBillNo: v.EventID,
			PlatformId:     g.PlatformId,
			PlatformName:   "FC",
			PlayerName:     v.MemberAccount,
			Detail:         "[]",
			GameName:       g.EnName,
			GameCode:       gameId,
			ParentName:     mb.ParentName,
			ParentUid:      mb.ParentUid,
			Uid:            mb.Uid,
			Username:       mb.Username,
			Phone:          mb.Phone,
			Prefix:         utils.Prefix,
			CreatedAt:      ts.UnixMilli(),
			UpdatedAt:      ts.UnixMilli(),
			GameClass:      g.GameType,
			BetAmount:      "0",
			ValidBetAmount: "0", //有效投注等于投注金额
			NetAmount:      amount.String(),
			Tester:         mb.Tester,
			State:          1,
			BetTime:        ts.UnixMilli(),
			SettleTime:     ts.UnixMilli(),
			Domain:         domain,
			ShopId:         uint64(mb.Sid),
			Node:           utils.GetOrderGameNode("fc", mb.Uid, gameId),
		}
		// 写入到数据库中
		bytes, _ := helper.JsonMarshal(&gm)
		//err = utils.RocketPublish("game_record", bytes)
		_, err = utils.StreamXAdd("game_record", bytes)
		if err != nil {
			fmt.Println("RocketPublish", err)
		}
	}

	rsp.Result = 0
	return rsp
}

func FCFreeSpinBetNInfo(ctx *fasthttp.RequestCtx) FCWalletRsp {

	rsp := FCWalletRsp{
		Result:     999,
		MainPoints: 0,
	}

	req, err := fcUnpackNew[FCFreeSpinPayload](ctx, "FreeSpinBetNInfo")
	if err != nil {
		rsp.Result = 500
		rsp.ErrorText = err.Error()
		return rsp
	}

	playerId := utils.ParsePlayerId(req.MemberAccount)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.ErrorText = "Invalid username."
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorText = "Failed"
		return rsp
	}

	rsp.Result = 0
	rsp.MainPoints, _ = balance.Truncate(3).Float64()
	return rsp
}
