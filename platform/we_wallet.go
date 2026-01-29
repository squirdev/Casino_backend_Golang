package platform

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"strings"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	weLanguage = map[string]string{
		"zh_CN": "zh", //简体中文
		"en_US": "en", //英语
		"vi_VN": "vi", //越南语
		"pt_BR": "pt", //葡萄牙语
		"th_TH": "th", //泰语
		"ko_KR": "ko", //韩语
		"hi_IN": "",   //印地语
		"in_ID": "",   //印尼语
	}
)

type single_we_t struct{}

func (single_we_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_we_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_we_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	config := utils.PlatConfig
	ts := ctx.Time().Unix()

	phone := args["phone"]
	playerID := utils.Prefix + "_" + phone
	lang := weLanguage[args["lang"]]
	token := utils.Prefix + "_" + base64.StdEncoding.EncodeToString([]byte(phone))

	params := map[string]string{
		"operatorID":  config.WE.OperatorID,
		"requestTime": fmt.Sprintf("%d", ts), //秒
		"playerID":    playerID,
		"clientIP":    args["ip"],
		"tableID":     args["gamecode"],
		"token":       token,
		"platform":    "Mobile",
		"lang":        lang,
	}

	sha256param := fmt.Sprintf("%s%d", config.WE.AppSecret, ts)
	signature := utils.Sha256sum([]byte(sha256param))
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
		"signature":    signature,
	}

	requestURI := fmt.Sprintf("%s/player/launch", config.WE.API)
	requestBody := []byte(utils.ParamEncode(params))
	statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "WE", requestURI, headers)
	ctx.Logger().Printf("single_we_t.Launch.requestURI=%v, statusCode=%v, string(body)=%v, err=%v\n", requestURI, statusCode, string(body), err)
	if err != nil {
		return "", errors.New("platform login error")
	}
	if statusCode != fasthttp.StatusOK {
		return "", errors.New("platform login error")
	}

	resp := WELaunchResp{}
	err = helper.JsonUnmarshal(body, &resp)
	if err != nil {
		fmt.Println("WE:Launch:format error", err)
		return "", errors.New("platform login error")
	}

	return resp.Url, nil
}

// 验证
func WEValidate(ctx *fasthttp.RequestCtx) interface{} {

	token := string(ctx.PostArgs().Peek("token"))
	if !weCheckSecret(ctx) {
		weErr := WEError{
			Error: "Incorrect appSecret",
		}
		ctx.Response.SetStatusCode(401)
		fmt.Println("WE validate appSecret error")
		return weErr
	}

	bytes, err := base64.StdEncoding.DecodeString(token[4:])
	if err != nil {
		ctx.Logger().Printf("WEValidate.StdEncoding.DecodeString.err=%v\n", err)
		weErr := WEError{
			Error: "Bad Request",
		}
		ctx.Response.SetStatusCode(400)
		return weErr
	}

	phone := string(bytes)
	mb, err := utils.MemberFindOne(phone)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE validate MemberFindOne error", err)
		return weErr
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE validate MemberBalance error", err)
		return weErr
	}

	resp := WEValidateResp{}
	resp.Currency = "PHP"
	resp.Time = utils.UTCUnix(ctx)
	resp.PlayerID = utils.Prefix + "_" + phone
	resp.Nickname = utils.Prefix + "_" + phone
	resp.Balance = balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
	return resp
}

// 获取余额
func WEBalance(ctx *fasthttp.RequestCtx) interface{} {

	token := string(ctx.PostArgs().Peek("token"))

	if !weCheckSecret(ctx) {
		weErr := WEError{
			Error: "Incorrect appSecret",
		}
		ctx.Response.SetStatusCode(401)
		fmt.Println("WE balance appSecret error")
		return weErr
	}

	bytes, err := base64.StdEncoding.DecodeString(token[4:])
	if err != nil {
		ctx.Logger().Printf("WEValidate.StdEncoding.DecodeString.err=%v\n", err)
		weErr := WEError{
			Error: "Bad Request",
		}
		ctx.Response.SetStatusCode(400)
		return weErr
	}
	phone := string(bytes)
	mb, err := utils.MemberFindOne(phone)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE balance MemberFindOne error", err)
		return weErr
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE balance MemberBalance error", err)
		return weErr
	}

	resp := WEBalanceResp{}
	resp.Currency = "PHP"
	resp.Time = utils.UTCUnix(ctx)
	resp.Balance = balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
	return resp
}

// 扣款
func WEDebit(ctx *fasthttp.RequestCtx) interface{} {

	token := string(ctx.PostArgs().Peek("token"))
	gameID := string(ctx.PostArgs().Peek("gameID"))
	betID := string(ctx.PostArgs().Peek("betID"))
	gameRoundID := string(ctx.PostArgs().Peek("gameRoundID"))
	playerID := string(ctx.PostArgs().Peek("playerID"))
	amount := ctx.PostArgs().GetUintOrZero("amount")

	if !weCheckSecret(ctx) {
		weErr := WEError{
			Error: "Incorrect appSecret",
		}
		ctx.Response.SetStatusCode(401)
		fmt.Println("WE debit appSecret error")
		return weErr
	}

	bytes, err := base64.StdEncoding.DecodeString(token[4:])
	if err != nil {
		ctx.Logger().Printf("WEValidate.StdEncoding.DecodeString.err=%v\n", err)
		weErr := WEError{
			Error: "Bad Request",
		}
		ctx.Response.SetStatusCode(400)
		return weErr
	}
	phone := string(bytes)
	mb, err := utils.MemberFindOne(phone)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE debit MemberFindOne error", err)
		return weErr
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE debit MemberBalance 1 error", err)
		return weErr
	}

	betAmount := decimal.NewFromFloat(float64(amount) / 100.0)
	if betAmount.GreaterThan(balance) {
		ctx.Logger().Printf("WEDebit.betAmount is greater than balance. betAmount=%v,balance=%v\n", betAmount.String(), balance.String())
		weErr := WEError{
			Error: "Insufficient balance",
		}
		ctx.Response.SetStatusCode(402)
		return weErr
	}

	trx, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, betID, gameRoundID, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Printf("WEDebit.TransactionFindOneByMap.err=%v\n", err)
		weErr := WEError{
			Error: "internal server error",
		}
		ctx.Response.SetStatusCode(402)
		return weErr
	}

	if err == nil {
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		resp := WEDebitResp{}
		resp.Currency = "PHP"
		resp.RefID = utils.UUID()
		resp.Time = utils.UTCUnix(ctx)
		resp.Balance = afterAmount.Mul(utils.Hundred).IntPart() //金額(单位:分)
		return resp
	}

	pid := wePidsMap[gameID]
	gameClass := ""
	switch pid {
	case modules.WE:
		gameClass = modules.GameTypeCasino
	case modules.WEFish:
		gameClass = modules.GameTypeFish
	case modules.WESlot:
		gameClass = modules.GameTypeSlot
	case modules.WEMini:
		gameClass = modules.GameTypeMini
	case modules.WESport:
		gameClass = modules.GameTypeSport
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("we", gameID)
	transArg := utils.TransactionArg{
		BillNo:      betID,
		OperationNo: gameRoundID,
		PlatformID:  pid,
		Amount:      betAmount.Abs(),
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "we",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, betID, gameRoundID, "", pid, balance, betAmount.Abs(), ts, 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			weErr := WEError{
				Error: "Duplicate transaction",
			}
			ctx.Response.SetStatusCode(409)
			fmt.Println("WE debit BDuplicate transaction")
			return weErr
		}
		//自定义错误
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE debit TransactionBetExec error", err)
		return weErr
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(betID, 0),
		BillNo:         betID,
		PlatformBillNo: gameRoundID,
		PlatformId:     pid,
		PlatformName:   "we",
		PlayerName:     playerID,
		Detail:         "[]",
		GameName:       weGameNameMap[gameID],
		GameCode:       gameID,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts,
		UpdatedAt:      ts,
		GameClass:      gameClass,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		NetAmount:      "0",
		Tester:         mb.Tester,
		State:          0,
		BetTime:        ts,
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("we", mb.Uid, gameID),
	}

	// 写入到数据库中
	bytes, _ = helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		ctx.Logger().Printf("WEDebit.StreamXAdd.err=%v\n", err)
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("WEDebit.memberBalance.err=%v\n", err)
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		return weErr
	}

	resp := WEDebitResp{}
	resp.Currency = "PHP"
	resp.RefID = utils.UUID()
	resp.Time = utils.UTCUnix(ctx)
	resp.Balance = balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
	return resp
}

// 增加
func WECredit(ctx *fasthttp.RequestCtx) interface{} {
	data := string(ctx.PostArgs().Peek("data"))

	datas := []WECreditData{}
	err := helper.JsonUnmarshal([]byte(data), &datas)
	if err != nil {
		ctx.Logger().Printf("WECredit.JsonUnmarshal.err=%v\n", err)
		weErr := WEError{
			Error: "Bad Request",
		}
		ctx.Response.SetStatusCode(400)
		return weErr
	}

	if len(datas) <= 0 {
		ctx.Logger().Printf("WECredit.len(datas) <= 0.err=%v\n", err)
		weErr := WEError{
			Error: "Bad Request",
		}
		ctx.Response.SetStatusCode(400)
		return weErr
	}

	mb, err := utils.MemberFindOne(datas[0].PlayerID[4:])
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("WECredit.memberFindOne.err != nil || mb.State != 0.err=%v\n", err)
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		return weErr
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("WECredit.memberBalance[2].err=%v\n", err)
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		return weErr
	}

	var (
		ts              = utils.UTCUnixMilli(ctx)
		batchOrder      []utils.BatchOrder
		records         []map[string]interface{}
		winAmount       = decimal.Zero
		totalCmplAmount = decimal.Zero
		totalPriAmount  = decimal.Zero
	)
	for _, v := range datas {

		_, err := utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, v.BetID, "", "", 2)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger().Printf("WECredit.TransactionFindOneByMap.TransactionPayout.err=%v\n", err)
			weErr := WEError{
				Error: "internal server error[1]",
			}
			ctx.Response.SetStatusCode(410)
			return weErr
		}

		if err == nil {
			ctx.Logger().Printf("WECredit.TransactionFindOneByMap.TransactionPayout.err,already credit")
			weErr := WEError{
				Error: "already credit",
			}
			ctx.Response.SetStatusCode(410)
			return weErr
		}

		trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, v.BetID, "", "", 2)
		if err != nil {
			ctx.Logger().Printf("WECredit.TransactionFindOneByMap.err=%v\n", err)
			weErr := WEError{
				Error: "internal server error[2]",
			}
			ctx.Response.SetStatusCode(410)
			return weErr
		}

		curGame, _ := utils.CacheGameFindOne("we", v.GameID)
		isCmpl := utils.GameIsCompliance(curGame)
		amount, _ := decimal.NewFromString(v.Amount)
		amount = amount.Div(utils.Hundred)

		batchOrder = append(batchOrder, utils.BatchOrder{
			BillNo:     v.BetID,
			Amount:     amount,
			PlatformID: wePidsMap[v.GameID],
			IsCmpl:     isCmpl,
		})

		if isCmpl {
			totalCmplAmount = totalCmplAmount.Add(amount)
		} else {
			totalPriAmount = totalPriAmount.Add(amount)
		}

		winAmount = winAmount.Add(amount)
		validBetAmount, _ := decimal.NewFromString(v.ValidBetAmount)
		validBetAmount = validBetAmount.Div(utils.Hundred)
		betAmount, _ := decimal.NewFromString(trans.Amount)
		netAmount := amount.Sub(betAmount)

		records = append(records, map[string]interface{}{
			"bill_no_hash":     utils.Xxhash(v.BetID, 0),
			"prefix":           utils.Prefix,
			"bill_no":          v.BetID,
			"state":            1,
			"bet_amount":       trans.Amount,
			"valid_bet_amount": validBetAmount.String(),
			"net_amount":       netAmount.String(),
			"rebate_amount":    "0",
			"settle_time":      ts,
			"updated_at":       ts,
		})
	}

	transArg := utils.BatchTransArg{
		GenType:    2,
		Provider:   "we",
		CreatedAt:  ts,
		CashType:   modules.TransactionPayout,
		Bets:       batchOrder,
		CmplAmount: totalCmplAmount,
		PriAmount:  totalPriAmount,
	}
	err = utils.TransactionBatchAdd(mb, transArg)
	//err = utils.TransactionsIndependentSettleExecWithMap(mb, pid, batchOrder, balance, winAmount, ts, 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			weErr := WEError{
				Error: "Duplicate transaction",
			}
			ctx.Response.SetStatusCode(409)
			ctx.Logger().Printf("WECredit Duplicate transaction")
			return weErr
		}
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		ctx.Logger().Printf("WECredit TransactionsIndependentSettleExec.err=%v\n", err)
		return weErr
	}

	for _, record := range records {
		bytes, _ := helper.JsonMarshal(record)
		//err = utils.RocketPublish("game_record", bytes)
		_, err = utils.StreamXAdd("game_record", bytes)
		if err != nil {
			ctx.Logger().Printf("WECredit.StreamXAdd.err=%v\n", err)
		}
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		ctx.Logger().Printf("WECredit.memberBalance2.err=%v\n", err)
		return weErr
	}

	resp := WECreditResp{}
	resp.Currency = "PHP"
	resp.RefID = utils.UUID()
	resp.Time = utils.UTCUnix(ctx)
	resp.Balance = balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
	return resp
}

// 回滚
func WERollback(ctx *fasthttp.RequestCtx) interface{} {

	gameID := string(ctx.PostArgs().Peek("gameID"))
	betID := string(ctx.PostArgs().Peek("betID"))
	playerID := string(ctx.PostArgs().Peek("playerID"))
	amount := ctx.PostArgs().GetUintOrZero("amount")

	mb, err := utils.MemberFindOne(playerID[4:])
	if err != nil || mb.State != 0 {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		ctx.Logger().Printf("WERollback.MemberFindOne.err=%v\n", weErr)
		return weErr
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		ctx.Logger().Printf("WERollback.MemberBalance1.err=%v\n", weErr)
		return weErr
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, betID, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		ctx.Logger().Printf("WERollback.TransactionFindOneByMap.err=%v\n", err)
		return weErr
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		weErr := WEError{
			Error: "internal server error[3]",
		}
		ctx.Response.SetStatusCode(410)
		ctx.Logger().Printf("WERollback.BetTransactionFindOne %s %v", betID, err)
		return weErr
	}

	pid := wePidsMap[gameID]
	winAmount := decimal.NewFromFloat(float64(amount) / 100.0)
	betAmount, err := decimal.NewFromString(trans.Amount)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE rollback decimal bet error", err)
		ctx.Logger().Printf("WERollback.ParseAmount.ERR %s %s %s %v\n", betID, trans.Id, trans.Amount, err)
		return weErr
	}

	cancelAmount := betAmount.Sub(winAmount)
	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("we", gameID)
	transArg := utils.TransactionArg{
		BillNo:      betID,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      cancelAmount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "we",
		CashType:    modules.TransactionSettledBetCancel,
	}
	err = utils.TransactionSettleCancel(mb, transArg)
	//err = utils.TransactionSlotBetNSettleCancelExecWithMap(mb,
	//	betID, "", pid, modules.TransactionSettledBetCancel, balance, cancelAmount, ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			weErr := WEError{
				Error: "Duplicate transaction",
			}
			ctx.Response.SetStatusCode(409)
			ctx.Logger().Printf("WERollback.Duplicate transaction.err=%v\n", err)
			return weErr
		}

		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		ctx.Logger().Printf("WERollback.TransactionSlotBetNSettleCancelExec.err=%v\n", err)
		return weErr
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(betID, 0),
		"bill_no":          betID,
		"state":            2,
		"bet_amount":       betAmount.String(),
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"rebate_amount":    "0",
		"updated_at":       ts,
	}

	bytes, _ := helper.JsonMarshal(record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		ctx.Logger().Printf("WERollback.RocketPublish.err=%v\n", err)
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		ctx.Logger().Printf("WERollback.MemberBalance 2 error=%v \n", err)
		return weErr
	}

	resp := WERollbackResp{}
	resp.Currency = "PHP"
	resp.RefID = utils.UUID()
	resp.Time = utils.UTCUnix(ctx)
	resp.Balance = balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
	return resp
}

// 重新結算
func WEResettlement(ctx *fasthttp.RequestCtx) interface{} {
	data := string(ctx.PostArgs().Peek("data"))

	datas := []WEResettlementData{}
	err := helper.JsonUnmarshal([]byte(data), &datas)
	if err != nil {
		weErr := WEError{
			Error: "Bad Request",
		}
		ctx.Response.SetStatusCode(400)
		fmt.Println("WE resettlement format error")
		return weErr
	}

	if len(datas) <= 0 {
		weErr := WEError{
			Error: "Bad Request",
		}
		ctx.Response.SetStatusCode(400)
		fmt.Println("WE resettlement data len error")
		return weErr
	}

	uid := ""
	for _, v := range datas {

		mb, err := utils.MemberFindOne(v.PlayerID[4:])
		if err != nil || mb.State != 0 {
			weErr := WEInnerError{
				Code:  21100,
				Error: err.Error(),
			}
			ctx.Response.SetStatusCode(500)
			fmt.Println("WE resettlement data error ", err, " state:", mb.State)
			return weErr
		}

		uid = mb.Uid
		//balance, err := utils.MemberBalance(mb.Uid)
		//if err != nil {
		//	weErr := WEInnerError{
		//		Code:  21100,
		//		Error: err.Error(),
		//	}
		//	ctx.Response.SetStatusCode(500)
		//	fmt.Println("WE resettlement MemberBalance 1 error", err)
		//	return weErr
		//}

		bTrx, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, v.BetID, "", "", 2)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger().Printf("WEResettlement.TransactionFindOneByMap[1].err=%v\n", err)
			weErr := WEError{
				Error: "internal server error",
			}
			ctx.Response.SetStatusCode(402)
			return weErr
		}
		if errors.Is(err, sql.ErrNoRows) {
			weErr := WEError{
				Error: "internal server error[4]",
			}
			ctx.Response.SetStatusCode(410)
			ctx.Logger().Printf("WEResettlement.TransactionFindOneByMap[2].err=%v\n", weErr)
			return weErr
		}

		pid := wePidsMap[v.GameID]
		gameClass := ""
		switch pid {
		case modules.WE:
			gameClass = modules.GameTypeCasino
		case modules.WEFish:
			gameClass = modules.GameTypeFish
		case modules.WESlot:
			gameClass = modules.GameTypeSlot
		case modules.WEMini:
			gameClass = modules.GameTypeMini
		case modules.WESport:
			gameClass = modules.GameTypeSport
		}

		betAmount, _ := decimal.NewFromString(bTrx.Amount)
		winAmount, _ := decimal.NewFromString(v.Amount)
		winAmount = winAmount.Div(utils.Hundred)

		netAmount := winAmount.Sub(betAmount)
		//ResettleAmount (新的派彩金额 - 旧的派彩金额)
		resettleAmount, _ := decimal.NewFromString(v.ResettleAmount)
		resettleAmount = resettleAmount.Div(utils.Hundred)
		ts := utils.UTCUnixMilli(ctx)

		curGame, _ := utils.CacheGameFindOne("we", v.GameID)
		transArg := utils.TransactionArg{
			BillNo:      v.BetID,
			OperationNo: "",
			PlatformID:  pid,
			Amount:      resettleAmount.Abs(),
			CreatedAt:   ts,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "we",
			CashType:    modules.TransactionResettleDeduction,
		}

		if resettleAmount.IsNegative() {
			_, err = utils.TransactionSub(mb, transArg)
		} else {
			transArg.CashType = modules.TransactionResettlePlus
			_, err = utils.TransactionAdd(mb, transArg)
		}
		//_, err = utils.TransactionResettleExecWithMap(mb, v.BetID, "", pid, balance, resettleAmount, cashType, ts, 1)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				continue
			}
			weErr := WEError{
				Error: "internal server error[5]",
			}
			ctx.Response.SetStatusCode(410)
			fmt.Println("WEResettlement.Exec.ERR", v.BetID, err)
			return weErr
		}

		domain, _ := utils.GetLoginDomain(mb.Uid)
		//写入注单
		gm := modules.GameRecord{
			Id:             helper.GenId(),
			BillNoHash:     utils.Xxhash(v.BetID, 0),
			BillNo:         v.BetID,
			PlatformBillNo: v.BetID,
			PlatformId:     pid,
			PlatformName:   "we",
			PlayerName:     v.PlayerID,
			Detail:         "[]",
			GameName:       weGameNameMap[v.GameID],
			GameCode:       v.GameID,
			ParentName:     mb.ParentName,
			ParentUid:      mb.ParentUid,
			Uid:            mb.Uid,
			Username:       mb.Username,
			Phone:          mb.Phone,
			Prefix:         utils.Prefix,
			CreatedAt:      ts,
			UpdatedAt:      ts,
			GameClass:      gameClass,
			BetAmount:      bTrx.Amount,
			ValidBetAmount: bTrx.Amount,
			NetAmount:      netAmount.String(),
			Tester:         mb.Tester,
			State:          1,
			BetTime:        ts,
			SettleTime:     ts,
			Domain:         domain,
			ShopId:         uint64(mb.Sid),
			Node:           utils.GetOrderGameNode("we", mb.Uid, v.GameID),
		}

		bytes, _ := helper.JsonMarshal(gm)
		_, err = utils.StreamXAdd("game_record", bytes)
		if err != nil {
			fmt.Println("RocketPublish", err)
		}
	}

	if uid == "" {
		weErr := WEError{
			Error: "Bad Request",
		}
		ctx.Response.SetStatusCode(400)
		fmt.Println("WE resettlement uid error")
		return weErr
	}

	balance, err := utils.MemberBalance(uid)
	if err != nil {
		weErr := WEInnerError{
			Code:  21100,
			Error: err.Error(),
		}
		ctx.Response.SetStatusCode(500)
		fmt.Println("WE resettlement MemberBalance 2 error", err)
		return weErr
	}

	resp := WEResettlementResp{}
	resp.Currency = "PHP"
	resp.RefID = utils.UUID()
	resp.Time = utils.UTCUnix(ctx)
	resp.Balance = balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
	return resp
}

// 侦测链路
func WENetcheck(ctx *fasthttp.RequestCtx) WENetcheckResp {

	//todo 自动切换
	resp := WENetcheckResp{
		OperatorID: utils.PlatConfig.WE.OperatorID,
	}
	return resp
}

func weCheckSecret(ctx *fasthttp.RequestCtx) bool {

	appSecret := string(ctx.PostArgs().Peek("appSecret"))

	if appSecret == utils.SubPlatConfig.WE.AppSecret {
		return true
	}

	if appSecret == utils.PlatConfig.WE.AppSecret {
		return true
	}

	return false
}
