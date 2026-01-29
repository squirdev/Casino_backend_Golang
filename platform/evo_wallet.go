package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/levi380/contrib/helper"

	"game/modules"
	"game/utils"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	evoLanguage = map[string]string{
		"zh_CN": "zh",
		"en_US": "en",
		"vi_VN": "vi",
		"pt_BR": "pt-BR",
		"th_TH": "th",
		"hi_IN": "hi",
		"ko_KR": "ko", //韩语
		"in_ID": "id", //印尼语
	}
)

type single_evo_t struct{}

// 试玩游戏启动
func (single_evo_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_evo_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_evo_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	var (
		isMobile bool
		isApp    bool
	)
	d, ok := args["deviceType"]
	if ok && d == "2" {
		isMobile = true
	}
	if ok && (d == "3" || d == "4") {
		isApp = true
	}
	language := args["lang"]
	phone := args["phone"]
	playerID := utils.Prefix + "_" + phone

	uUid, _ := uuid.NewUUID()
	request := &evoLoginRequest{
		Uuid: uUid.String(),
		Player: evoPlayer{
			Id:       playerID,
			Update:   false,
			Country:  "ph",
			Language: evoLanguage[language],
			Currency: "PHP",
			Session: evoSession{
				Id: args["uid"],
				Ip: args["ip"],
			},
			FirstName: utils.Prefix,
			LastName:  args["username"],
			Nickname:  args["username"],
		},
		Config: evoLoginConfig{
			Channel: evoChannel{
				Mobile:  isMobile,
				Wrapped: isApp,
			},
		},
	}

	// 进入指定的桌子
	gameCode, ok := args["gamecode"]
	if ok && gameCode != "" && gameCode != "0" {
		request.Config.Game = evoGame{
			Table: evoGameTable{
				ID: gameCode,
			},
		}
	}

	headers := map[string]string{
		"Content-Type": "application/json",
	}

	config, _ := utils.GetPlatConfig(args["uid"], "evo", gameCode)

	var (
		api       = config.EVO.API
		casinoKey = config.EVO.CasinoKey
		u2aToken  = config.EVO.U2AToken
		launchUrl = config.EVO.LaunchUrl
	)
	requestBody, _ := helper.JsonMarshal(request)
	requestURI := fmt.Sprintf("%s/ua/v1/%s/%s", api, casinoKey, u2aToken)
	statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "EVO", requestURI, headers)
	ctx.Logger().Printf("single_evo_t.Launch.HttpPostWithPushLog.requestURI=%v, string(requestBody)=%v,statusCode=%v, body=%v, err=%v\n", requestURI, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return "", err
	}

	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("launch.statusCode=%v,%v", statusCode, string(body))
	}

	rsp := evoLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return "", fmt.Errorf("launch.err=%v", err)
	}
	if rsp.Entry == "" {
		return "", fmt.Errorf("launch.rsp.EntryEmpty=%v", string(body))
	}
	return launchUrl + rsp.Entry, nil
}

func EVOCheck(token string) EvoResponse {

	uUid, _ := uuid.NewUUID()
	res := EvoResponse{
		Status:  "OK",
		Balance: 0,
		Uuid:    uUid.String(),
	}

	subToken := utils.SubPlatConfig.EVO.AuthToken
	mainToken := utils.PlatConfig.EVO.AuthToken
	if token != subToken && token != mainToken {
		res.Status = "INVALID_TOKEN_ID"
	}

	return res
}

// EVOSid 描述：用于 REST API 测试自动化的 sid 生成（不依赖于测试 UI 可用性）。返回的“sid”将用于“check”中的身份验证。
func EVOSid(ctx *fasthttp.RequestCtx, body []byte) EVOSidResponse {

	uUid, _ := uuid.NewUUID()
	res := EVOSidResponse{
		Status: "OK",
		Sid:    "",
		Uuid:   uUid.String(),
	}

	req := EvoCheckUserReq{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		return res
	}

	mb, err := utils.MemberFindOne(req.UserId[4:])
	if err != nil || mb.State != 0 {
		res.Status = "INVALID_PARAMETER"
		return res
	}

	res.Status = "OK"
	res.Sid = mb.Uid
	return res
}

// EVOCheckUser 检查玩家
func EVOCheckUser(ctx *fasthttp.RequestCtx, req EvoCheckUserReq) EvoCheckResponse {

	uUid, _ := uuid.NewUUID()
	res := EvoCheckResponse{
		Status:  "OK",
		Balance: 0,
		Uuid:    uUid.String(),
		Sid:     req.Sid,
	}

	mb, err := utils.MemberFindOne(req.UserId[4:])
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("EVOCheckUser.err=%v", err)
		res.Status = "INVALID_PARAMETER"
		return res
	}

	if mb.Uid != req.Sid {
		ctx.Logger().Printf("EVOCheckUser. mb.Uid=%v != req.Sid=%v", mb.Uid, req.Sid)
		res.Status = "INVALID_SID"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	res.Status = "OK"
	res.Balance, _ = balance.Float64()
	res.Bonus = 0
	return res
}

// EVOBalance 余额
func EVOBalance(ctx *fasthttp.RequestCtx, req EvoBalanceReq) EvoResponse {

	uUid, _ := uuid.NewUUID()
	res := EvoResponse{
		Status:  "OK",
		Balance: 0,
		Uuid:    uUid.String(),
	}

	mb, err := utils.MemberFindOne(req.UserId[4:])
	if err != nil || mb.State != 0 {
		res.Status = "INVALID_PARAMETER"
		return res
	}

	if mb.Uid != req.Sid {
		res.Status = "INVALID_SID"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	res.Status = "OK"
	res.Balance, _ = balance.Float64()
	res.Bonus = 0
	return res
}

// EVODebit 扣除投注金额
func EVODebit(ctx *fasthttp.RequestCtx, req EvoDebitReq) EvoResponse {

	tableId := req.Game.Details.Table.Id
	pid, ok := evoTableIds[tableId]
	if !ok {
		pid = modules.EVO
	}
	uUid, _ := uuid.NewUUID()
	res := EvoResponse{
		Status:  "OK",
		Balance: 0,
		Uuid:    uUid.String(),
	}

	mb, err := utils.MemberFindOne(req.UserId[4:])
	if err != nil || mb.State != 0 {
		res.Status = "INVALID_PARAMETER"
		return res
	}

	if mb.Uid != req.Sid {
		res.Status = "INVALID_SID"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	amount := decimal.NewFromFloat(req.Transaction.Amount)
	if amount.GreaterThan(balance) {
		res.Balance, _ = balance.Float64()
		res.Status = "INSUFFICIENT_FUNDS"
		return res
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, req.Transaction.RefId, req.Transaction.Id, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {

		res.Balance, _ = balance.Float64()
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	} else if err == nil { //此处说明已经有该注单下注帐变了

		res.Balance, _ = balance.Float64()
		res.Status = "BET_ALREADY_SETTLED"

		return res
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("evo", req.Game.Id)
	transArg := utils.TransactionArg{
		BillNo:      req.Transaction.RefId,
		OperationNo: req.Transaction.Id,
		PlatformID:  pid,
		Amount:      amount,
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "evo",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, req.Transaction.RefId, req.Transaction.Id, "", pid, balance, amount, ts, 2)
	if err != nil {
		res.Balance, _ = balance.Float64()
		if strings.HasPrefix(err.Error(), "Error 1062") {
			res.Status = "BET_ALREADY_SETTLED"
			return res
		}

		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	res.Status = "OK"

	res.Balance, _ = balance.Float64()
	res.Bonus = 0
	return res
}

/*
{
    "transaction":{
        "id":"C699441465685590159",
        "refId":"699441465685590159",
        "amount":0
    },
    "sid":"12602722606221473",
    "userId":"dev70212602722606221473",
    "uuid":"4b261c48-5de6-4a5d-bc1a-44f3c4de9ca6",
    "currency":"BRL",
    "game":{
        "id":"179949105c628a2e2d1bda25-rpvwuikjjzsaasxr",
        "type":"baccarat",
        "details":{
            "table":{
                "id":"NoCommBac0000001",
                "vid":null
            }
        }
    }
}
*/

// EVOCredit 增加
func EVOCredit(ctx *fasthttp.RequestCtx, req EvoCreditReq) EvoResponse {

	tableId := req.Game.Details.Table.Id
	pid, ok := evoTableIds[tableId]
	if !ok {
		pid = modules.EVO
	}
	uUid, _ := uuid.NewUUID()
	res := EvoResponse{
		Status:  "OK",
		Balance: 0,
		Uuid:    uUid.String(),
	}

	mb, err := utils.MemberFindOne(req.UserId[4:])
	if err != nil || mb.State != 0 {
		res.Status = "INVALID_PARAMETER"
		return res
	}

	if mb.Uid != req.Sid {
		res.Status = "INVALID_SID"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	winLoss := decimal.NewFromFloat(req.Transaction.Amount)
	//_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, req.Transaction.RefId, "", "")
	//if err != nil && !errors.Is(err, sql.ErrNoRows) {
	//	res.Balance, _ = balance.Float64()
	//	res.Status = "FINAL_ERROR_ACTION_FAILED"
	//	return res
	//}
	//
	//if errors.Is(err, sql.ErrNoRows) {
	//
	//	res.Balance, _ = balance.Float64()
	//	res.Status = "BET_DOES_NOT_EXIST"
	//	return res
	//}

	//_, err = utils.PayoutTransactionFindOne(req.Transaction.RefId, req.Transaction.Id)
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, req.Transaction.RefId, req.Transaction.Id, "", 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		res.Balance, _ = balance.Float64()
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	if err == nil {
		res.Balance, _ = balance.Float64()
		res.Status = "BET_ALREADY_SETTLED"
		return res
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("evo", req.Game.Id)
	transArg := utils.TransactionArg{
		BillNo:      req.Transaction.RefId,
		OperationNo: req.Transaction.Id,
		PlatformID:  pid,
		Amount:      winLoss,
		CreatedAt:   ts,
		GenType:     3,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "evo",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, req.Transaction.RefId, req.Transaction.Id, "", pid, balance, winLoss, ts, 3)
	if err != nil {
		res.Balance, _ = balance.Float64()
		if strings.HasPrefix(err.Error(), "Error 1062") {
			res.Status = "BET_ALREADY_SETTLED"
			return res
		}

		h := string(ctx.Request.Header.Peek("domain"))
		evoAbSettleRetry(h, string(ctx.PostBody()))

		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	// 参加了活动
	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	res.Status = "OK"

	res.Balance, _ = balance.Float64()
	res.Bonus = 0

	return res
}

type evoAbSettleRetryData struct {
	Host string `json:"host"`
	Body string `json:"body"`
}

func evoAbSettleRetry(host, body string) {

	data := evoAbSettleRetryData{
		Host: host,
		Body: body,
	}
	payload, _ := helper.JsonMarshal(data)
	_, err := utils.StreamXAdd("evo_ab_settle", payload)
	if err != nil {
		fmt.Println("evoAbSettleRetry", err)
	}
}

// EVOPromoPayout 红利
func EVOPromoPayout(ctx *fasthttp.RequestCtx, req EvoPromoPayoutReq) EvoResponse {

	tableId := req.Game.Details.Table.Id
	pid, ok := evoTableIds[tableId]
	if !ok {
		pid = modules.EVO
	}
	uUid, _ := uuid.NewUUID()
	res := EvoResponse{
		Status:  "OK",
		Balance: 0,
		Uuid:    uUid.String(),
	}

	username := req.UserId
	if username == "" {
		res.Status = "INVALID_PARAMETER"
		return res
	}

	mb, err := utils.MemberFindOne(req.UserId[4:])
	if err != nil || mb.State != 0 {
		res.Status = "INVALID_PARAMETER"
		return res
	}

	if mb.Uid != req.Sid {
		res.Status = "INVALID_SID"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	amount := decimal.NewFromFloat(req.PromoTransaction.Amount)
	if decimal.Zero.GreaterThanOrEqual(amount) {
		res.Status = "OK"
		res.Balance, _ = balance.Truncate(8).Float64()
		return res
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionEVOPrize, mb.Uid, req.PromoTransaction.Id, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		res.Balance, _ = balance.Float64()
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	if err == nil {
		res.Balance, _ = balance.Float64()
		res.Status = "BET_ALREADY_SETTLED"
		return res
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("evo", req.Game.Id)
	transArg := utils.TransactionArg{
		BillNo:      req.PromoTransaction.Id,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      amount.Abs(),
		CreatedAt:   ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "evo",
		CashType:    modules.TransactionEVOPrize,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//err = utils.TransactionEVOPrizeExecWithMap(mb, req.PromoTransaction.Id, "", pid, balance, amount.Abs(), ts, 2)
	if err != nil {
		res.Balance, _ = balance.Float64()
		if strings.HasPrefix(err.Error(), "Error 1062") {
			res.Status = "BET_ALREADY_SETTLED"
			return res
		}

		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	res.Status = "OK"

	res.Balance, _ = balance.Float64()

	return res
}

func EVOCancel(ctx *fasthttp.RequestCtx, req EvoCancelReq) EvoResponse {

	tableId := req.Game.Details.Table.Id
	pid, ok := evoTableIds[tableId]
	if !ok {
		pid = modules.EVO
	}
	uUid, _ := uuid.NewUUID()
	res := EvoResponse{
		Status:  "OK",
		Balance: 0,
		Uuid:    uUid.String(),
	}

	mb, err := utils.MemberFindOne(req.UserId[4:])
	if err != nil || mb.State != 0 {
		res.Status = "INVALID_PARAMETER"
		return res
	}

	if mb.Uid != req.Sid {
		res.Status = "INVALID_SID"
		return res
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		fmt.Println("evo EVOCancel utils.MemberBalance", err.Error())
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	// 查看取消注单的账变
	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, req.Transaction.RefId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		fmt.Println("EVOCancel.CancelBetTransactionFindOne", req.Transaction.RefId, err.Error())

		res.Balance, _ = balance.Float64()
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	// 取消注单账变存在，直接返回
	if err == nil {
		res.Balance, _ = balance.Float64()
		res.Status = "BET_ALREADY_SETTLED"
		return res
	}

	// 查找要取消注单的投注账变
	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, req.Transaction.RefId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		fmt.Println("EVOCancel.TransactionFindOneByMap", req.Transaction.RefId, err.Error())

		res.Balance, _ = balance.Float64()
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	amount, _ := decimal.NewFromString(trans.Amount)
	ts := utils.UTCUnixMilli(ctx)
	// 投注账变不存在，直接返回
	if errors.Is(err, sql.ErrNoRows) {
		// 提前收到取消投注请求
		curGame, _ := utils.CacheGameFindOne("evo", req.Game.Id)
		transArg := utils.TransactionArg{
			BillNo:      req.Transaction.RefId,
			OperationNo: "",
			PlatformID:  pid,
			Remark:      "advance_cancel:" + req.Transaction.RefId,
			Amount:      amount.Abs(),
			CreatedAt:   ts,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "evo",
		}

		if err = utils.TransactionAdvanceCancel(mb, transArg); err != nil {
			ctx.Logger().Printf("EVOCancel.TransactionAdvanceCancel.ERR %s %s", req.Transaction.RefId, err.Error())
		}
		//_ = utils.TransactionAdvanceCancelExecWithMap(mb, req.Transaction.RefId, "", pid, balance, amount.Abs(), ts, 1)

		res.Balance, _ = balance.Float64()
		res.Status = "BET_DOES_NOT_EXIST"
		return res
	}

	// 投注账变是已结算状态/已取消状态，直接返回
	//if trans.State == utils.OrderStateSettled || trans.State == utils.OrderStateCancelled {
	//
	//	res.Balance, _ = balance.Float64()
	//	res.Status = "BET_ALREADY_SETTLED"
	//	return res
	//}

	curGame, _ := utils.CacheGameFindOne("evo", req.Game.Id)
	transArg := utils.TransactionArg{
		BillNo:      req.Transaction.RefId,
		OperationNo: "",
		PlatformID:  modules.EVO,
		Amount:      amount.Abs(),
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "evo",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb, req.Transaction.RefId, "", modules.EVO, balance, amount.Abs(), ts, 1)
	if err != nil {
		res.Balance, _ = balance.Float64()
		if strings.HasPrefix(err.Error(), "Error 1062") {
			res.Status = "BET_ALREADY_SETTLED"
			return res
		}

		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(req.Transaction.RefId, 0),
		"bill_no":          req.Transaction.RefId,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"created_at":       ts,
		"updated_at":       ts,
		"prefix":           utils.Prefix,
	}
	bytes, _ := helper.JsonMarshal(record)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		res.Status = "FINAL_ERROR_ACTION_FAILED"
		return res
	}

	res.Status = "OK"
	res.Balance, _ = balance.Float64()
	return res
}

func EVOMemberUidGet(uid string) string {
	if len(uid) <= 5 {
		return ""
	}
	return uid[4:]
}
