package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"

	"github.com/levi380/contrib/helper"

	"game/utils"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	cq9Language = map[string]string{
		"zh_CN": "zh-cn",
		"en_US": "en",
		"vi_VN": "vn",
		"pt_BR": "pt-br",
		"th_TH": "th",
		"hi_IN": "hi",
		"ko_KR": "ko", //韩语
		"in_ID": "id", //印尼语
	}
	cq9Loc    = time.FixedZone("GMT", -4*3600)
	cq9Format = time.RFC3339
)

type single_cq9_t struct{}

// 试玩游戏启动
func (single_cq9_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_cq9_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_cq9_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "cq9", gameCode)
	account := utils.GenVenuePlayerId(curNode, args["phone"])
	gameplat := "mobile"
	if args["deviceType"] == "1" {
		gameplat = "web"
	}
	params := map[string]string{
		"account":  account,
		"gamehall": "cq9",
		"gamecode": gameCode,
		"gameplat": gameplat,
		"lang":     cq9Language[args["lang"]],
		"session":  utils.MD5Hash(account + args["uid"]),
	}
	headers := map[string]string{
		"Content-Type":  "application/x-www-form-urlencoded",
		"Authorization": config.CQ9.APIToken,
	}
	requestBody := []byte(utils.ParamEncode(params))
	requestURI := fmt.Sprintf("%s/gameboy/player/sw/gamelink", config.CQ9.API)
	statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "cq9", requestURI, headers)
	ctx.Logger().Printf("cq9.Launch.curNode=%d, requestURI=%v,body=%v, statusCode=%v,res=%v,err=%v\n",
		curNode, requestURI, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return "", err
	}

	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("statusCode=%v", statusCode)
	}

	rsp := CQ9LoginResult{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return "", err
	}

	if rsp.Status.Code == "23" {
		return "", fmt.Errorf("body=%v", string(body))
	}

	if rsp.Status.Code == "0" || rsp.Status.Code == "6" {
		return rsp.Data.Url, nil
	}
	return "", fmt.Errorf("body=%v", string(body))
}

func CQ9Check(ctx *fasthttp.RequestCtx) CQ9Result {

	//fmt.Println(ctx.PostArgs())
	rsp := CQ9Result{
		Status: CQ9RspStatus{
			Code:     "0",
			Message:  "Success",
			Datetime: ctx.Time().In(cq9Loc).Format(cq9Format),
		},
	}
	account := ctx.UserValue("name").(string)
	//wtoken := string(ctx.Request.Header.Peek("wtoken"))
	//if wtoken != utils.MD5Hash(account+params[2]) {
	//	rsp.Data = false
	//	return rsp
	//}

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Data = false
		return rsp
	}

	rsp.Data = true
	return rsp
}

func CQ9Balance(ctx *fasthttp.RequestCtx) CQ9Result {

	//fmt.Println(ctx.PostArgs())
	rsp := CQ9Result{
		Status: CQ9RspStatus{
			Code:     "0",
			Message:  "Success",
			Datetime: ctx.Time().In(cq9Loc).Format(cq9Format),
		},
		Data: nil,
	}
	account := ctx.UserValue("name").(string)
	//wtoken := string(ctx.Request.Header.Peek("wtoken"))
	//if wtoken != utils.MD5Hash(account+params[2]) {
	//	rsp.Status.Code = "1006"
	//	return rsp
	//}

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		return rsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	bRsp := CQ9BalanceRsp{
		Currency: "PHP",
	}
	bRsp.Balance, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

func cq9Check(ctx *fasthttp.RequestCtx, params map[string]bool) CQ9Result {

	rsp := CQ9Result{
		Status: CQ9RspStatus{
			Code:     "0",
			Message:  "Success",
			Datetime: ctx.Time().In(cq9Loc).Format(cq9Format),
		},
	}
	if _, ok := params["account"]; ok {
		account := string(ctx.PostArgs().Peek("account"))
		if len(account) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "account error"
			return rsp
		}
	}

	if _, ok := params["eventTime"]; ok {
		eventTime := string(ctx.PostArgs().Peek("eventTime"))
		if len(eventTime) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "eventTime error"
			return rsp
		}
		_, err := time.Parse(cq9Format, eventTime)
		if err != nil {
			rsp.Status.Code = "1004"
			rsp.Status.Message = "eventTime format error"
			return rsp
		}
	}

	if _, ok := params["createTime"]; ok {
		createTime := string(ctx.PostArgs().Peek("createTime"))
		if len(createTime) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "eventTime error"
			return rsp
		}
		_, err := time.Parse(cq9Format, createTime)
		if err != nil {
			rsp.Status.Code = "1004"
			rsp.Status.Message = "createTime format error"
			return rsp
		}
	}

	if _, ok := params["gamehall"]; ok {
		gamehall := string(ctx.PostArgs().Peek("gamehall"))
		if len(gamehall) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "gamehall error"
			return rsp
		}
	}

	if _, ok := params["gamecode"]; ok {
		gamecode := string(ctx.PostArgs().Peek("gamecode"))
		if len(gamecode) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "gamecode error"
			return rsp
		}
	}

	if _, ok := params["roundid"]; ok {
		roundid := string(ctx.PostArgs().Peek("roundid"))
		if len(roundid) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "roundid error"
			return rsp
		}
	}

	if _, ok := params["data"]; ok {
		data := string(ctx.PostArgs().Peek("data"))
		if len(data) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "data error"
			return rsp
		}
	}

	if _, ok := params["amount"]; ok {
		sAmount := string(ctx.PostArgs().Peek("amount"))
		amount, err := decimal.NewFromString(sAmount)
		if err != nil {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "amount error"
			return rsp
		}
		if amount.IsNegative() {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "amount must be positive"
			return rsp
		}
	}

	if _, ok := params["bet"]; ok {
		sBet := string(ctx.PostArgs().Peek("bet"))
		bet, err := decimal.NewFromString(sBet)
		if err != nil {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "bet error"
			return rsp
		}
		if bet.IsNegative() {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "bet must be positive"
			return rsp
		}
	}

	if _, ok := params["win"]; ok {
		win := string(ctx.PostArgs().Peek("win"))
		_, err := decimal.NewFromString(win)
		if err != nil {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "win error"
			return rsp
		}
	}

	if _, ok := params["rake"]; ok {
		rake := string(ctx.PostArgs().Peek("rake"))
		_, err := decimal.NewFromString(rake)
		if err != nil {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "rake error"
			return rsp
		}
	}

	if _, ok := params["mtcode"]; ok {
		mtcode := string(ctx.PostArgs().Peek("mtcode"))
		if len(mtcode) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "mtcode error"
			return rsp
		}
	}

	if _, ok := params["gametype"]; ok {
		gametype := string(ctx.PostArgs().Peek("gametype"))
		if len(gametype) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "gametype error"
			return rsp
		}
	}

	return rsp
}

// CQ9Bet 老虎机投注
func CQ9Bet(ctx *fasthttp.RequestCtx) CQ9Result {

	ctx.Logger().Printf("CQ9Bet.ctx.PostArgs().String()=%v", ctx.PostArgs().String())
	rsp := cq9Check(ctx, map[string]bool{
		"account":   true,
		"eventTime": true,
		"gamehall":  true,
		"gamecode":  true,
		"roundid":   true,
		"amount":    true,
		"mtcode":    true,
	})
	if rsp.Status.Code != "0" {
		return rsp
	}

	account := string(ctx.PostArgs().Peek("account"))
	roundid := string(ctx.PostArgs().Peek("roundid"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	mtcode := string(ctx.PostArgs().Peek("mtcode"))
	gamecode := string(ctx.PostArgs().Peek("gamecode"))

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		return rsp
	}

	amount, _ := decimal.NewFromString(sAmount)
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		return rsp
	}

	if amount.GreaterThan(balance) {
		rsp.Status.Code = "1005"
		return rsp
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, mtcode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		return rsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		afterAmount, _ := decimal.NewFromString(trans.AfterAmount)
		bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("cq9", gamecode)
	transArg := utils.TransactionArg{
		BillNo:      mtcode,
		OperationNo: roundid,
		PlatformID:  modules.CQ9Slot,
		Amount:      amount,
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "cq9",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, mtcode, roundid, "", modules.CQ9Slot, balance, amount, ts, 3)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {

			bRsp := CQ9BalanceRsp{
				Currency: "PHP",
			}
			bRsp.Balance, _ = balance.Truncate(4).Float64()
			rsp.Data = bRsp
			return rsp
		}

		rsp.Status.Code = "1100"
		return rsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		bRsp.Balance, _ = b.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	//构建ca9注单 游戏信息,供取消使用
	utils.SetBetGameCodeCache("cq9", mtcode, gamecode, time.Hour)
	bRsp := CQ9BalanceRsp{
		Currency: "PHP",
	}
	bRsp.Balance, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

// 老虎机结算
func CQ9EndRound(ctx *fasthttp.RequestCtx) CQ9Result {

	ctx.Logger().Printf("CQ9EndRound.ctx.PostArgs().String()=%v", ctx.PostArgs().String())
	rsp := cq9Check(ctx, map[string]bool{
		"account":    true,
		"createTime": true,
		"gamehall":   true,
		"gamecode":   true,
		"roundid":    true,
		"data":       true,
	})
	if rsp.Status.Code != "0" {
		return rsp
	}

	bRsp := CQ9BalanceRsp{
		Currency: "PHP",
	}

	account := string(ctx.PostArgs().Peek("account"))
	roundid := string(ctx.PostArgs().Peek("roundid"))
	gamecode := string(ctx.PostArgs().Peek("gamecode"))
	bData := ctx.PostArgs().Peek("data")

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		return rsp
	}

	var data []CQ9EndRoundData
	err = helper.JsonUnmarshal(bData, &data)
	if err != nil {
		rsp.Status.Code = "1003"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		return rsp
	}

	var (
		//派彩数据
		bets []utils.BatchOrder
		//总派彩金额
		payoutAmount = decimal.Zero
		//最后一笔的mtCode
		lastMtCode string
	)

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("cq9", gamecode)
	isCmpl := utils.GameIsCompliance(curGame)
	for _, v := range data {
		amount := decimal.NewFromFloat(v.Amount)
		if amount.IsNegative() {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "amount must be positive"
			return rsp
		}

		if len(v.Eventtime) == 0 {
			rsp.Status.Code = "1003"
			rsp.Status.Message = "eventTime error"
			return rsp
		}

		_, err := time.Parse(cq9Format, v.Eventtime)
		if err != nil {
			rsp.Status.Code = "1004"
			rsp.Status.Message = "eventTime format error"
			return rsp
		}

		lastMtCode = v.Mtcode
		payoutAmount = payoutAmount.Add(amount)
		bets = append(bets, utils.BatchOrder{
			BillNo:      v.Mtcode,
			OperationNo: roundid,
			Amount:      amount,
			IsCmpl:      isCmpl,
			PlatformID:  modules.CQ9Slot,
		})
	}

	if payoutAmount.IsZero() {
		//派彩金额0 直接响应成功
		bRsp.Balance, _ = balance.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, lastMtCode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		return rsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		afterAmount, _ := decimal.NewFromString(trans.AfterAmount)
		bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	transArg := utils.BatchTransArg{
		GenType:   2,
		Provider:  "cq9",
		CreatedAt: ts,
		CashType:  modules.TransactionPayout,
		Bets:      bets,
	}

	if isCmpl {
		transArg.CmplAmount = payoutAmount.Abs()
	} else {
		transArg.PriAmount = payoutAmount.Abs()
	}

	err = utils.TransactionBatchAdd(mb, transArg)
	//多笔注单分开结算
	//err = utils.TransactionsIndependentSettleExecWithMap(mb, modules.CQ9Slot, bets, balance, payoutAmount.Abs(), ts, 3)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			bRsp.Balance, _ = balance.Truncate(4).Float64()
			rsp.Data = bRsp
			return rsp
		}

		rsp.Status.Code = "1100"
		return rsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		bRsp.Balance, _ = b.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	bRsp.Balance, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

// 捕鱼 轉出玩家『部分』額度至遊戲
func CQ9RollOut(ctx *fasthttp.RequestCtx) CQ9Result {

	ctx.Logger().Printf("CQ9RollOut.ctx.PostArgs().String()=%v", ctx.PostArgs().String())
	rsp := cq9Check(ctx, map[string]bool{
		"account":   true,
		"eventTime": true,
		"gamehall":  true,
		"gamecode":  true,
		"roundid":   true,
		"amount":    true,
		"mtcode":    true,
	})
	if rsp.Status.Code != "0" {
		return rsp
	}

	account := string(ctx.PostArgs().Peek("account"))
	roundid := string(ctx.PostArgs().Peek("roundid"))
	mtcode := string(ctx.PostArgs().Peek("mtcode"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	gameCode := string(ctx.PostArgs().Peek("gamecode"))

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		ctx.Logger().Printf("CQ9RollOut.MemberFind.ERR %s %v", account, err)
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		ctx.Logger().Printf("CQ9RollOut.Balance.ERR %s %v", account, err)
		return rsp
	}

	amount, _ := decimal.NewFromString(sAmount)
	if amount.GreaterThan(balance) {
		rsp.Status.Code = "1005"
		ctx.Logger().Printf("CQ9RollOut.BalanceNotEnough %s %v", account, sAmount)
		return rsp
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionVenueTransferIn, mb.Uid, mtcode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		return rsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		afterAmount, _ := decimal.NewFromString(trans.AfterAmount)
		bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("cq9", gameCode)
	transArg := utils.TransactionArg{
		BillNo:      mtcode,
		OperationNo: roundid,
		PlatformID:  modules.CQ9Fish,
		Remark:      fmt.Sprintf("transferIn:%s:%s", mtcode, roundid),
		Amount:      amount,
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "cq9",
		CashType:    modules.TransactionVenueTransferIn,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionVenueTransferInExecWithMap(mb, mtcode, roundid, "", modules.CQ9Fish, balance, amount, ts, 1)
	if err != nil {
		ctx.Logger().Printf("CQ9RollOut.TransactionSub.ERR %s %v", account, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			bRsp := CQ9BalanceRsp{
				Currency: "PHP",
			}
			bRsp.Balance, _ = balance.Truncate(4).Float64()
			rsp.Data = bRsp
			return rsp
		}

		rsp.Status.Code = "1100"
		return rsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		bRsp.Balance, _ = b.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	bRsp := CQ9BalanceRsp{
		Currency: "PHP",
	}
	bRsp.Balance, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

func CQ9TakeAll(ctx *fasthttp.RequestCtx) CQ9Result {

	ctx.Logger().Printf("CQ9TakeAll.ctx.PostArgs().String()=%v", ctx.PostArgs().String())
	rsp := cq9Check(ctx, map[string]bool{
		"account":   true,
		"eventTime": true,
		"gamehall":  true,
		"gamecode":  true,
		"roundid":   true,
		"mtcode":    true,
	})
	if rsp.Status.Code != "0" {
		return rsp
	}

	account := string(ctx.PostArgs().Peek("account"))
	roundid := string(ctx.PostArgs().Peek("roundid"))
	mtcode := string(ctx.PostArgs().Peek("mtcode"))
	gameCode := string(ctx.PostArgs().Peek("gamecode"))

	//wtoken := string(ctx.Request.Header.Peek("wtoken"))
	//if wtoken != utils.MD5Hash(account+params[2]) {
	//	rsp.Status.Code = "1003"
	//	return rsp
	//}

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		return rsp
	}

	if balance.IsZero() {
		bRsp := CQ9TakeAllRsp{
			Balance:  0,
			Currency: "PHP",
		}
		bRsp.Amount, _ = balance.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionVenueTransferIn, mb.Uid, mtcode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		return rsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		bRsp := CQ9TakeAllRsp{
			Currency: "PHP",
		}
		amount, _ := decimal.NewFromString(trans.Amount)
		bRsp.Amount, _ = amount.Truncate(4).Float64()
		afterAmount, _ := decimal.NewFromString(trans.AfterAmount)
		bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("cq9", gameCode)
	transArg := utils.TransactionArg{
		BillNo:      mtcode,
		OperationNo: roundid,
		PlatformID:  modules.CQ9Fish,
		Remark:      fmt.Sprintf("transferIn:%s:%s", mtcode, roundid),
		Amount:      balance,
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "cq9",
		CashType:    modules.TransactionVenueTransferIn,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionVenueTransferInExecWithMap(mb, mtcode, roundid, "", modules.CQ9Fish, balance, balance, ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			bRsp := CQ9TakeAllRsp{
				Amount:   0,
				Balance:  0,
				Currency: "PHP",
			}
			rsp.Data = bRsp
			return rsp
		}

		rsp.Status.Code = "1100"
		return rsp
	}

	bRsp := CQ9TakeAllRsp{
		Balance:  0,
		Currency: "PHP",
	}
	bRsp.Amount, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

func Rollin(ctx *fasthttp.RequestCtx) CQ9Result {

	ctx.Logger().Printf("CQ9Rollin.ctx.PostArgs().String()=%v", ctx.PostArgs().String())
	rsp := cq9Check(ctx, map[string]bool{
		"account":    true,
		"eventTime":  true,
		"gamehall":   true,
		"gamecode":   true,
		"roundid":    true,
		"bet":        true,
		"win":        true,
		"amount":     true,
		"mtcode":     true,
		"createTime": true,
		"rake":       true,
		"gametype":   true,
	})
	if rsp.Status.Code != "0" {
		ctx.Logger().Printf("CQ9Rollin.Check.Failed")
		return rsp
	}

	account := string(ctx.PostArgs().Peek("account"))
	roundid := string(ctx.PostArgs().Peek("roundid"))
	mtcode := string(ctx.PostArgs().Peek("mtcode"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	gameCode := string(ctx.PostArgs().Peek("gamecode"))

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		ctx.Logger().Printf("CQ9Rollin.MemberFind.ERR %s %s %v", mtcode, account, err)
		return rsp
	}

	amount, _ := decimal.NewFromString(sAmount)
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		ctx.Logger().Printf("CQ9Rollin.Balance.ERR %s %s %v", mtcode, account, err)
		return rsp
	}

	if amount.IsZero() {
		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		bRsp.Balance, _ = balance.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	transInBillNo := strings.ReplaceAll(mtcode, "rollin", "rollout")
	_, err = utils.TransactionMapFindOne(modules.TransactionVenueTransferIn, mb.Uid, transInBillNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		ctx.Logger().Printf("CQ9Rollin.FindTransIn.ERR %s %s %v", mtcode, transInBillNo, err)
		return rsp
	} else if errors.Is(err, sql.ErrNoRows) { //没有转入订单
		rsp.Status.Code = "1014"
		ctx.Logger().Printf("CQ9Rollin.TransIn.NotFound %s  %s", mtcode, transInBillNo)
		return rsp
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionVenueTransferOut, mb.Uid, mtcode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		ctx.Logger().Printf("CQ9Rollin.FindTransOut.ERR %s %v", mtcode, err)
		return rsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		ctx.Logger().Printf("CQ9Rollin.TransOut.Already %s", mtcode)
		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		afterAmount, _ := decimal.NewFromString(trans.AfterAmount)
		bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("cq9", gameCode)
	transArg := utils.TransactionArg{
		BillNo:      mtcode,
		OperationNo: roundid,
		PlatformID:  modules.CQ9Fish,
		Remark:      fmt.Sprintf("transferOut:%s:%s"+mtcode, roundid),
		Amount:      amount,
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "cq9",
		CashType:    modules.TransactionVenueTransferOut,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionVenueTransferOutExecWithMap(mb, mtcode, roundid, "", modules.CQ9Fish, balance, amount, ts, 1)
	if err != nil {
		ctx.Logger().Printf("CQ9Rollin.TransactionAdd.ERR %s %v", mtcode, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			bRsp := CQ9BalanceRsp{
				Currency: "PHP",
			}
			bRsp.Balance, _ = balance.Truncate(4).Float64()
			rsp.Data = bRsp
			return rsp
		}

		rsp.Status.Code = "1100"
		return rsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {

		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		bRsp.Balance, _ = b.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	bRsp := CQ9BalanceRsp{
		Currency: "PHP",
	}
	bRsp.Balance, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

// 退款下注行為(bet/rollout/takeall) 的金額
func CQ9Refund(ctx *fasthttp.RequestCtx) CQ9Result {

	ctx.Logger().Printf("CQ9Refund.ctx.PostArgs().String()=%v", ctx.PostArgs().String())
	rsp := cq9Check(ctx, map[string]bool{
		"mtcode": true,
	})
	if rsp.Status.Code != "0" {
		return rsp
	}

	account := string(ctx.PostArgs().Peek("account"))
	mtcode := string(ctx.PostArgs().Peek("mtcode"))

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		ctx.Logger().Printf("CQ9Refund.MemberFind.ERR %s %s %v", mtcode, account, err)
		return rsp
	}

	ctrans, ty, canceled, rsp := cq9CheckRefund(ctx, mb, mtcode)
	if rsp.Status.Code != "0" {
		ctx.Logger().Printf("CQ9Refund.cq9CheckRefund.Failed %s %d %v %+v", mtcode, ty, canceled, rsp)
		return rsp
	}

	if canceled {
		ctx.Logger().Printf("CQ9Refund.cq9CheckRefund.HitCanceled %s", mtcode)
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		ctx.Logger().Printf("CQ9Refund.Balance.ERR %s %s %v", mtcode, account, err)
		return rsp
	}

	trans := ctrans[0]
	ts := utils.UTCUnixMilli(ctx)
	amount, _ := decimal.NewFromString(trans.Amount)
	curGame := utils.GetGameByBillNo("cq9", mtcode)
	if ty == 2 {
		transArg := utils.TransactionArg{
			BillNo:      mtcode,
			OperationNo: trans.OperationNo,
			PlatformID:  modules.CQ9Fish,
			Remark:      fmt.Sprintf("transferOut:%s:%s"+mtcode, trans.OperationNo),
			Amount:      amount,
			CreatedAt:   ts,
			GenType:     2,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "cq9",
			CashType:    modules.TransactionVenueTransferOut,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionVenueTransferOutExecWithMap(mb, mtcode, trans.OperationNo, "", modules.CQ9Fish, balance, amount, ts, 1)
	} else {
		transArg := utils.TransactionArg{
			BillNo:      mtcode,
			OperationNo: trans.OperationNo,
			PlatformID:  trans.PlatformId,
			Amount:      amount,
			CreatedAt:   ts,
			GenType:     2,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "cq9",
			CashType:    modules.TransactionBetCancel,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionCancelExecWithMap(mb, mtcode, trans.OperationNo, trans.PlatformId, balance, amount, ts, 1)
	}
	if err != nil {
		ctx.Logger().Printf("CQ9Refund.Trans.ERR %s %v", mtcode, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			bRsp := CQ9TakeAllRsp{
				Currency: "PHP",
			}
			bRsp.Amount, _ = amount.Truncate(4).Float64()
			bRsp.Balance, _ = balance.Truncate(4).Float64()
			rsp.Data = bRsp
			return rsp
		}

		rsp.Status.Code = "1100"
		return rsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		bRsp := CQ9TakeAllRsp{
			Currency: "PHP",
		}
		bRsp.Amount, _ = amount.Truncate(4).Float64()
		bRsp.Balance, _ = b.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	bRsp := CQ9TakeAllRsp{
		Currency: "PHP",
	}
	bRsp.Amount, _ = amount.Truncate(4).Float64()
	bRsp.Balance, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

// 針對『已完成』的訂單做扣款
func CQ9Resettle(ctx *fasthttp.RequestCtx, flag string) CQ9Result {

	ctx.Logger().Printf("CQ9Resettle.ctx.PostArgs().String()=%v", ctx.PostArgs().String())
	rsp := cq9Check(ctx, map[string]bool{
		"account":   true,
		"eventTime": true,
		"gamehall":  true,
		"gamecode":  true,
		"roundid":   true,
		"amount":    true,
		"mtcode":    true,
	})
	if rsp.Status.Code != "0" {
		return rsp
	}

	account := string(ctx.PostArgs().Peek("account"))
	roundid := string(ctx.PostArgs().Peek("roundid"))
	mtcode := string(ctx.PostArgs().Peek("mtcode"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	gamecode := string(ctx.PostArgs().Peek("gamecode"))

	//wtoken := string(ctx.Request.Header.Peek("wtoken"))
	//if wtoken != utils.MD5Hash(account+params[2]) {
	//	rsp.Status.Code = "1003"
	//	return rsp
	//}
	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		return rsp
	}

	amount, _ := decimal.NewFromString(sAmount)
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		return rsp
	}

	_, err = utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, mtcode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		return rsp
	} else if errors.Is(err, sql.ErrNoRows) { //下注注单不存在
		rsp.Status.Code = "1014"
		return rsp
	}

	//重新结算的账变已存在
	cashTypes := []int{
		modules.TransactionResettleDeduction,
		modules.TransactionResettlePlus,
	}
	rTrans, err := utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, mtcode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		return rsp
	} else if err == nil { //重新结算注单已存在
		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		afterAmount, _ := decimal.NewFromString(rTrans[0].AfterAmount)
		bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("cq9", gamecode)
	transArg := utils.TransactionArg{
		BillNo:      mtcode,
		OperationNo: roundid,
		PlatformID:  curGame.PlatformId,
		Amount:      amount.Abs(),
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "cq9",
		CashType:    modules.TransactionResettleDeduction,
	}

	if flag == "debit" {
		if amount.GreaterThan(balance) {
			rsp.Status.Code = "1005"
			return rsp
		}
		_, err = utils.TransactionSub(mb, transArg)
	} else {
		transArg.CashType = modules.TransactionResettlePlus
		_, err = utils.TransactionAdd(mb, transArg)
	}
	//_, err = utils.TransactionResettleExecWithMap(mb, mtcode, roundid, trans.PlatformId, balance, amount, cashType, ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			bRsp := CQ9BalanceRsp{
				Currency: "PHP",
			}
			bRsp.Balance, _ = balance.Truncate(4).Float64()
			rsp.Data = bRsp
			return rsp
		}

		rsp.Status.Code = "1100"
		return rsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {

		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		bRsp.Balance, _ = b.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	bRsp := CQ9BalanceRsp{
		Currency: "PHP",
	}
	bRsp.Balance, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

func CQ9Payoff(ctx *fasthttp.RequestCtx) CQ9Result {

	ctx.Logger().Printf("CQ9Payoff.ctx.PostArgs().String()=%v", ctx.PostArgs().String())
	rsp := cq9Check(ctx, map[string]bool{
		"account":   true,
		"eventTime": true,
		"amount":    true,
		"mtcode":    true,
	})

	if rsp.Status.Code != "0" {
		return rsp
	}

	account := string(ctx.PostArgs().Peek("account"))
	promoid := string(ctx.PostArgs().Peek("promoid"))
	mtcode := string(ctx.PostArgs().Peek("mtcode"))
	sAmount := string(ctx.PostArgs().Peek("amount"))

	playerName := utils.ParsePlayerId(account)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		rsp.Status.Code = "1006"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status.Code = "1100"
		return rsp
	}

	amount, _ := decimal.NewFromString(sAmount)
	//CQ9活动的账变已存在
	//trans, err := utils.TransactionCQ9PayoffFindOne(mtcode, promoid)
	trans, err := utils.TransactionFindOneByMap(modules.TransactionCQ9Payoff, mb.Uid, mtcode, promoid, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		return rsp
	} else if err == nil { //重新结算注单已存在
		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		afterAmount, _ := decimal.NewFromString(trans.AfterAmount)
		bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	ts := utils.UTCUnixMilli(ctx)
	//todo 活动奖励跟游戏无关，暂时全部计入合规钱包
	transArg := utils.TransactionArg{
		BillNo:      mtcode,
		OperationNo: promoid,
		PlatformID:  modules.CQ9Slot,
		Amount:      amount.Abs(),
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      true,
		Provider:    "cq9",
		CashType:    modules.TransactionCQ9Payoff,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//err = utils.TransactionCQ9PayoffExecWithMap(mb, mtcode, promoid, modules.CQ9Slot, balance, amount.Abs(), ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			bRsp := CQ9BalanceRsp{
				Currency: "PHP",
			}
			bRsp.Balance, _ = balance.Truncate(4).Float64()
			rsp.Data = bRsp
			return rsp
		}

		rsp.Status.Code = "1100"
		return rsp
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {

		bRsp := CQ9BalanceRsp{
			Currency: "PHP",
		}
		bRsp.Balance, _ = b.Truncate(4).Float64()
		rsp.Data = bRsp
		return rsp
	}

	bRsp := CQ9BalanceRsp{
		Currency: "PHP",
	}
	bRsp.Balance, _ = balance.Truncate(4).Float64()
	rsp.Data = bRsp
	return rsp
}

func cq9CheckRefund(ctx *fasthttp.RequestCtx, mb modules.Member,
	mtcode string) ([]modules.MemberTransaction, int, bool, CQ9Result) {

	var (
		canceled bool
		trans    []modules.MemberTransaction
	)

	ty := 1 // 1投注 2转账类型
	rsp := CQ9Result{
		Status: CQ9RspStatus{
			Code:     "0",
			Message:  "Success",
			Datetime: ctx.Time().In(cq9Loc).Format(cq9Format),
		},
	}

	//先判断是否有投注行为
	cashTypes := []int{
		modules.TransactionBet,
		modules.TransactionBetCancel,
	}

	trans, err := utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, mtcode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		ctx.Logger().Printf("cq9CheckRefund.HitCkBet.ERR %s %v", mtcode, err)
		return trans, ty, canceled, rsp
	}

	if err == nil {
		ctx.Logger().Printf("cq9CheckRefund.HitBet %s", mtcode)
		if len(trans) == 2 {
			bRsp := CQ9TakeAllRsp{
				Currency: "PHP",
			}
			ctx.Logger().Printf("cq9CheckRefund.HitBetCancel.Already %s", mtcode)
			amount, _ := decimal.NewFromString(trans[1].Amount)
			bRsp.Amount, _ = amount.Truncate(4).Float64()
			afterAmount, _ := decimal.NewFromString(trans[1].AfterAmount)
			bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
			rsp.Data = bRsp
			canceled = true
		}
		return trans, ty, canceled, rsp
	}

	ty = 2
	//检查捕鱼转入
	cashTypes = []int{
		modules.TransactionVenueTransferIn,
		modules.TransactionVenueTransferOut,
	}
	trans, err = utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, mtcode, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status.Code = "1100"
		ctx.Logger().Printf("cq9CheckRefund.HitCkVenueTrans.ERR %s %v", mtcode, err)
		return trans, ty, canceled, rsp
	}

	if err == nil {
		ctx.Logger().Printf("cq9CheckRefund.HitVenueTrans %s", mtcode)
		if len(trans) == 2 {
			bRsp := CQ9TakeAllRsp{
				Currency: "PHP",
			}
			ctx.Logger().Printf("cq9CheckRefund.HitVenueTransOut.Already %s", mtcode)
			amount, _ := decimal.NewFromString(trans[1].Amount)
			bRsp.Amount, _ = amount.Truncate(4).Float64()
			afterAmount, _ := decimal.NewFromString(trans[1].AfterAmount)
			bRsp.Balance, _ = afterAmount.Truncate(4).Float64()
			rsp.Data = bRsp
			canceled = true
		}
		return trans, ty, canceled, rsp
	}

	rsp.Status.Code = "1100"
	ctx.Logger().Printf("cq9CheckRefund.RecordNotFound %s", mtcode)
	return trans, ty, canceled, rsp
}
