package platform

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"strings"
	"time"

	"github.com/forgoer/openssl"
	"github.com/levi380/contrib/helper"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	funkyLanguage = map[string]string{
		"zh_CN": "ZH", //简体中文
		"en_US": "EN", //英语
		"vi_VN": "VI", //越南语
		"pt_BR": "PT", //葡萄牙语
		"th_TH": "TH", //泰语
		"ko_KR": "KO", //韩语
		"hi_IN": "HI", //印地语
		"in_ID": "IN", //印尼语
	}
	funkyLoc = time.FixedZone("GMT", -4*3600)
)

type single_funky_t struct{}

// 试玩游戏启动
func (single_funky_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_funky_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_funky_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "funky", gameCode)

	l := args["lang"]
	phone := args["phone"]
	player := utils.GenVenuePlayerId(curNode, phone)
	dst, _ := openssl.DesECBEncrypt([]byte(phone), []byte(config.FUNKY.Agent[:8]), openssl.PKCS7_PADDING)
	session := utils.Prefix + "_" + hex.EncodeToString(dst)

	headers := map[string]string{
		"Content-Type":   "application/json",
		"User-Agent":     config.FUNKY.Agent,
		"Authentication": config.FUNKY.Authentication,
		"X-Request-ID":   utils.UUID(),
	}
	requestURI := fmt.Sprintf("%s/Funky/Game/LaunchGame", config.FUNKY.API)
	para := map[string]interface{}{
		"currency":         "PHP",
		"disablePromotion": false,
		"gameCode":         gameCode,
		"language":         funkyLanguage[l],
		"playerId":         player,
		"userName":         player,
		"playerIp":         args["ip"],
		"sessionId":        session,
		"redirectUrl":      "",
	}

	requestBody, _ := helper.JsonMarshal(para)
	statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "FUNKY", requestURI, headers)
	ctx.Logger().Printf("funky.Launch.curNode=%d,requestURI=%v,body=%s statusCode=%v, body=%v, err=%v \n",
		curNode, requestURI, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return "", errors.New("platform login error")
	}

	if statusCode != fasthttp.StatusOK {
		return "", errors.New("platform login error")
	}

	resp := FunkyLaunchResponse{}
	err = helper.JsonUnmarshal(body, &resp)
	if err != nil {
		ctx.Logger().Printf("funky.Launch.JsonUnmarshal.ERR", err)
		return "", errors.New("platform login error")
	}

	if resp.ErrorCode == 0 {
		return fmt.Sprintf("%s?token=%s", resp.Data.GameURL, resp.Data.Token), nil
	}

	return "", errors.New("platform login error")
}

func FunkyGetBalance(ctx *fasthttp.RequestCtx) FunkyResponse {

	resp := FunkyResponse{
		ErrorCode: 9999,
	}

	req := FunkyBalanceRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyGetBalance.JsonUnmarshal.ERR %v \n", err)
		return resp
	}

	ctx.Logger().Printf("FunkyGetBalance.Req %v \n", string(ctx.PostBody()))
	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyGetBalance.MemberFindOne.ERR %s %v \n", req.PlayerId, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyGetBalance.MemberBalance.ERR %s %v \n", req.PlayerId, err)
		return resp
	}

	data := FunkyBalanceData{}
	data.Balance, _ = balance.Truncate(3).Float64()
	resp.Data = data
	resp.ErrorCode = 0
	return resp
}

func FunkyCheckBet(ctx *fasthttp.RequestCtx) FunkyResponse {

	resp := FunkyResponse{
		ErrorCode: 9999,
	}

	req := FunkyCheckRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyCheckBet.Unmarshal.ERR", string(ctx.PostBody()), err)
		return resp
	}

	ctx.Logger().Printf("FunkyCheckBet.Req %s \n", string(ctx.PostBody()))
	trans, err := utils.BetNSettleTransactions(ctx, req.Id, "")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.ErrorCode = 9999
		fmt.Println("FunkyCheckBet.BetNSettleTransactions.ERR", req.Id, err)
		return resp
	}

	if errors.Is(err, sql.ErrNoRows) {
		resp.ErrorCode = 9999
		fmt.Println("FunkyCheckBet.BetNSettleTransactions.NotFound", req.Id, err)
		return resp
	}

	data := FunkyCheckData{}
	betAmount, _ := decimal.NewFromString(trans[0].Amount)
	data.Stake, _ = betAmount.Truncate(3).Float64()

	switch len(trans) {
	case 1:
		if trans[0].CashType == modules.TransactionBetCancel {
			//已经取消了
			data.Status = "C"
		} else {
			//进行中
			data.Status = "R"
		}
	case 2:
		winAmount, _ := decimal.NewFromString(trans[1].Amount)
		if winAmount.LessThan(betAmount) {
			data.Status = "L" //输
		} else if winAmount.Equal(betAmount) {
			data.Status = "D" //和
		} else {
			data.Status = "W" //赢
		}
	}

	data.StatementDate = ctx.Time().In(funkyLoc).Format(utils.FunkyFormat)
	resp.Data = data
	resp.ErrorCode = 0
	return resp
}

func FunkyPlaceBet(ctx *fasthttp.RequestCtx) FunkyResponse {

	resp := FunkyResponse{
		ErrorCode: 9999,
	}

	req := FunkyPlaceBetRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		resp.ErrorCode = 400
		ctx.Logger().Printf("FunkyPlaceBet.Unmarshal.ERR %s \n", string(ctx.PostBody()))
		return resp
	}

	ctx.Logger().Printf("FunkyPlaceBet.Req %s \n", string(ctx.PostBody()))
	playerId := utils.ParsePlayerId(req.PlayerID)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.ErrorCode = 9999
		resp.ErrorMessage = "Invalid username"
		ctx.Logger().Printf("FunkyPlaceBet.MemberFind.ERR %s %s %v\n", req.Bet.RefNo, req.PlayerID, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.ErrorCode = 9999
		resp.ErrorMessage = "Invalid username"
		ctx.Logger().Printf("FunkyPlaceBet.MemberBalance.ERR %s %s %v\n", req.Bet.RefNo, req.PlayerID, err)
		return resp
	}

	amount := decimal.NewFromFloat(req.Bet.Stake)
	if balance.LessThan(amount.Abs()) {
		resp.ErrorCode = 402
		resp.ErrorMessage = "Your Cash Balance not enough."
		ctx.Logger().Printf("FunkyPlaceBet.Balance.NotEnough %s %s \n", req.Bet.RefNo, req.Bet.Stake)
		return resp
	}

	g, err := utils.CacheGameFindOne("funky", req.Bet.GameCode)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyPlaceBet.GameFind %s %s %v\n", req.Bet.RefNo, req.Bet.GameCode, err)
		return resp
	}

	pid := g.PlatformId
	transferId := req.Bet.RefNo
	_, err = utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, transferId, "", pid, 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyPlaceBet.GameFind %s %v\n", req.Bet.RefNo, err)
		return resp
	}

	data := FunkyBalanceData{}

	ts := ctx.Time()
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      amount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "funky",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	if err != nil {
		ctx.Logger().Printf("FunkyPlaceBet.TransSub %s %v\n", req.Bet.RefNo, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			data.Balance, _ = balance.Truncate(3).Float64()
			resp.Data = data
			resp.ErrorCode = 403
			return resp
		}

		resp.ErrorCode = 9999
		return resp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		RoundId:        transferId,
		PlatformBillNo: transferId,
		PlatformId:     pid,
		PlatformName:   "funky",
		PlayerName:     req.PlayerID,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       req.Bet.GameCode,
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
		Node:           utils.GetOrderGameNode("funky", mb.Uid, req.Bet.GameCode),
	}

	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	_, _ = utils.StreamXAdd("game_record", bytes)

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyPlaceBet.MemberBalance2 %s %v\n", req.Bet.RefNo, err)
		return resp
	}

	data.Balance, _ = balance.Truncate(3).Float64()
	resp.Data = data
	resp.ErrorCode = 0
	return resp
}

func FunkySettleBet(ctx *fasthttp.RequestCtx) FunkyResponse {

	resp := FunkyResponse{
		ErrorCode: 9999,
	}

	req := FunkySettleRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkySettleBet.JsonUnmarshal.ERR %v\n", err)
		return resp
	}

	betResult := req.BetResultReq
	playerId := utils.ParsePlayerId(betResult.PlayerID)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.ErrorCode = 9999
		resp.ErrorMessage = "Invalid username"
		ctx.Logger().Printf("FunkySettleBet.MemberFindOne.ERR %s %s %v\n", req.RefNo, betResult.PlayerID, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.ErrorCode = 9999
		resp.ErrorMessage = "Invalid username"
		ctx.Logger().Printf("FunkySettleBet.MemberBalance.ERR %s %s %v\n", req.RefNo, betResult.PlayerID, err)
		return resp
	}

	transferId := req.RefNo
	//trans, err := utils.PayoutTransactionFindOne(transferId, "")
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkySettleBet.PayoutFind.ERR %s %v\n", req.RefNo, err)
		return resp
	}

	data := FunkySettleBetData{
		RefNo:    req.RefNo,
		Currency: "PHP",
		PlayerId: betResult.PlayerID,
	}

	if err == nil {
		resp.ErrorCode = 409
		data.Balance, _ = balance.Truncate(3).Float64()
		ctx.Logger().Printf("FunkySettleBet.Payout.Exist %s\n", req.RefNo)
		resp.Data = data
		return resp
	}

	betAmount := decimal.NewFromFloat(betResult.Stake)
	winAmount := decimal.NewFromFloat(betResult.WinAmount)
	validBetAmount := decimal.NewFromFloat(betResult.EffectiveStake)
	netAmount := winAmount.Sub(validBetAmount)
	ts := ctx.Time()
	g, err := utils.CacheGameFindOne("funky", req.BetResultReq.GameCode)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkySettleBet.GameFind.ERR %s %v\n", req.RefNo, err)
		return resp
	}

	pid := g.PlatformId
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "funky",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, transferId, "", "", pid, balance, winAmount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		ctx.Logger().Printf("FunkySettleBet.TransactionPayout.ERR %s %v\n", transferId, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.ErrorCode = 403
			data.Balance, _ = balance.Truncate(3).Float64()
			fmt.Println("FunkySettleBet TransactionSettleExec have value ")
			resp.Data = data
			return resp
		}

		resp.ErrorCode = 9999
		resp.Data = data
		return resp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		RoundId:        transferId,
		PlatformBillNo: transferId,
		PlatformId:     pid,
		PlatformName:   "funky",
		PlayerName:     req.BetResultReq.PlayerID,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       req.BetResultReq.GameCode,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		GameClass:      g.GameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: validBetAmount.String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		SettleTime:     ts.UnixMilli(),
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("funky", mb.Uid, req.BetResultReq.GameCode),
	}

	bytes, _ := helper.JsonMarshal(gm)
	_, _ = utils.StreamXAdd("game_record", bytes)

	balance, _ = utils.MemberBalance(mb.Uid)
	data.Balance, _ = balance.Truncate(3).Float64()
	data.StatementDate = ts.In(funkyLoc).Format(utils.FunkyFormat)
	resp.Data = data
	resp.ErrorCode = 0
	return resp
}

func FunkyCancelBet(ctx *fasthttp.RequestCtx) FunkyResponse {

	resp := FunkyResponse{
		ErrorCode: 9999,
	}

	req := FunkyCancelRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyCancelBet.JsonUnmarshal.ERR %v\n", err)
		return resp
	}

	ctx.Logger().Printf("FunkyCancelBet.Req %v\n", string(ctx.PostBody()))
	playerId := utils.ParsePlayerId(req.PlayerId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.ErrorCode = 9999
		resp.ErrorMessage = "Invalid username"
		ctx.Logger().Printf("FunkyCancelBet.MemberFindOne.ERR %s %s %v\n", req.RefNo, req.PlayerId, err)
		return resp
	}

	//balance, err := utils.MemberBalance(mb.Uid)
	//if err != nil {
	//	resp.ErrorCode = 9999
	//	resp.ErrorMessage = "Invalid balance"
	//	fmt.Println("FunkyCancelBet MemberBalance  error ", err)
	//	return resp
	//}

	transferId := req.RefNo
	data := FunkyCancelData{
		RefNo: req.RefNo,
	}
	g, err := utils.CacheGameFindOne("funky", req.GameCode)
	if err != nil {
		resp.ErrorCode = 9999
		ctx.Logger().Printf("FunkyCancelBet.GameFindOne.ERR %s %s %v\n", req.RefNo, req.GameCode, err)
		return resp
	}
	pid := g.PlatformId
	trans, err := utils.TransactionFindOneByMap(modules.TransactionBetCancel, mb.Uid, transferId, "", pid, 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.ErrorCode = 404
		resp.ErrorMessage = "Invalid balance"
		ctx.Logger().Printf("FunkyCancelBet.CancelFind.ERR %s %v\n", req.RefNo, err)
		return resp
	}

	if err == nil {
		resp.ErrorCode = 409
		resp.Data = data
		ctx.Logger().Printf("FunkyCancelBet.Cancel.Already %s\n", req.RefNo)
		return resp
	}

	ts := ctx.Time()
	amount, _ := decimal.NewFromString(trans.Amount)
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "funky",
		CashType:    modules.TransactionBetCancel,
	}
	//取消投注
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb, transferId, "", pid, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		ctx.Logger().Printf("FunkyCancelBet.TransactionBetCancel.ERR %s %v\n", transferId, err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.ErrorCode = 403
			resp.Data = data
			return resp
		}

		resp.ErrorCode = 9999
		return resp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(transferId, 0),
		"bill_no":          transferId,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
		"created_at":       ts.UnixMilli(),
		"prefix":           utils.Prefix,
	}

	bytes, _ := helper.JsonMarshal(record)
	_, _ = utils.StreamXAdd("game_record", bytes)

	resp.Data = data
	resp.ErrorCode = 0
	return resp
}
