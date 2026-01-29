package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"

	"github.com/levi380/contrib/goment"
	"github.com/levi380/contrib/helper"

	"game/utils"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	jiliLoc = time.FixedZone("GMT", -4*3600)
)

func jlKeyG(config utils.PlatCfg_t) string {
	ts := time.Now().In(jiliLoc)
	keyG := fmt.Sprintf("%02d%02d%d", ts.Year()%100, int(ts.Month()), ts.Day())
	keyG += config.JILI.AgentID
	keyG += config.JILI.AgentKey
	return utils.MD5Hash(keyG)
}

type single_jili_t struct{}

// 试玩游戏启动
func (single_jili_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_jili_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_jili_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "jili", gameCode)
	l := args["lang"]
	if l == "" || l == "en_US" {
		l = "en-US"
	}

	token := utils.GenVenuePlayerId(curNode, args["phone"])
	err := jiliFreeSpin(ctx, args["uid"], token, args["game_id"], gameCode, config)
	if err != nil {
		ctx.Logger().Printf("jili_wallet_launch error: %v", err)
		return "", err
	}

	queryString := fmt.Sprintf("Token=%s&GameId=%s&Lang=%s&AgentId=%s", token, gameCode, l, config.JILI.AgentID)
	key := helper.RandomKey(6) + utils.MD5Hash(queryString+jlKeyG(config)) + helper.RandomKey(6)
	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/singleWallet/LoginWithoutRedirect?%s&Key=%s", config.JILI.API, queryString, key)
	statusCode, body, err := utils.HttpPostWithPushLog(nil, args["username"], "JILI", requestURI, headers)
	//statusCode, body, err := utils.HttpDoTimeoutWithRetry(nil, http.MethodPost, requestURI, headers, time.Second*30, utils.RetryConfig{Retries: 3, RetryDelay: time.Second * 2})
	ctx.Logger().Printf("single_jili_t.Launch.requestURI=%v,statusCode=%v, body=%v, curNode=%d err=%v\n", requestURI, statusCode, string(body), curNode, err)
	if err != nil {
		return "", err
	}

	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("statusCode=%v,body=%v", statusCode, string(body))
	}

	rsp := JILILoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return "", err
	}

	if rsp.ErrorCode != 0 || rsp.Data == "" {
		return "", fmt.Errorf("launch.body=%v", string(body))
	}
	return rsp.Data, nil
}

// Game Name   Game ID
// Fortune Gems 17453879164351
// Super Ace    17453879174946
// Super Ace Deluxe 17453878929602
// Super Ace Joker 17453879254297
// Super Ace 2 技术未接入
// Fortune Gems 2  17453878613662
// Fortune Gems 3  17453878619132
// 17453879174946
// 20250901303542
// 17453879254297
// 17453878613662
// 17453879180503
// 17453879164351
// 17453878929602
// 17453878619132
// 17453879185857
// 17453879153126
var fresSpinGameIds = map[string]int64{
	"17453879164351": 1,
	"17453879174946": 1,
	"17453878929602": 1,
	"17453879254297": 1,
	"17453878613662": 1,
	"17453878619132": 1,
	"20250901303542": 1,
	"17453879180503": 1,
	"17453879185857": 1,
	"17453879153126": 1,
	"17453878763546": 1,
	"17453879202180": 1,
	"17453878822180": 1,
	"17453879191363": 1,
	"17453879001813": 1,
}

type jiliFreeSpinResult struct {
	ErrorCode  int    `json:"ErrorCode"`
	Message    string `json:"Message"`
	CreateTime int    `json:"CreateTime"`
}

func jiliFreeSpin(ctx *fasthttp.RequestCtx, uid, userToken, gameId, gameCode string, config utils.PlatCfg_t) error {

	var err error
	defer func() {
		if utils.Prefix != "fbt" {
			utils.TgSend("jili.FreeSpin.%v,%v,%v,%v,%v", uid, userToken, gameId, gameCode, err)
		}
	}()
	_, ok := fresSpinGameIds[gameId]
	if !ok {
		fmt.Printf("jili_wallet_free_spin_game_id_%s not allowed", gameId)
		return nil
	}
	data, err := modules.GetUserRotateNum(utils.MerchantDB, utils.MerchantRedis, uid, gameId)
	ctx.Logger().Printf("%v\n", data)
	if err != nil {
		ctx.Logger().Printf("[jili.FreeSpin] Get user rotate num err: %v", err)
		if utils.Prefix != "fbt" {
			utils.TgSend("[jili.FreeSpin] Get user rotate num err: %v", err)
		}
		return err
	}
	if data.UnusedNum == 0 {
		ctx.Logger().Printf("FreeSpin.GetUserRotateNum.data=%+v\n", data)
		if utils.Prefix != "fbt" {
			utils.TgSend("GetUserRotateNum.data=%+v\n", data)
		}
		return nil
	}
	if utils.Cfg.IsDev {
		err := modules.CancelUserRotateNumCall(utils.MerchantDB, utils.MerchantRedis, uid, gameId, data.RotateId)
		ctx.Logger().Printf("FreeSpin.CancelUserRotateNumCall.uid=%v, gameId=%v, data=%+v\n", uid, gameId, data.RotateId)
		utils.TgSend("CancelUserRotateNumCall,%v,%v,%v,%v", uid, gameId, data.RotateId, err)
		if err != nil {
			ctx.Logger().Printf("FreeSpin.CancelUserRotateNumCall.err=%v\n", err)
			return err
		}
	}

	deadline := time.Now().Add(time.Hour * 24 * 31).In(jiliLoc).Format("2006-01-02T15:04:05")
	queryString := fmt.Sprintf("Account=%v&Currency=PHP&ReferenceId=%v&FreeSpinValidity=%v&NumberOfRounds=%v&GameIds=%v&AgentId=%v", userToken, data.RotateId, deadline, data.UnusedNum, gameCode, config.JILI.AgentID)
	key := helper.RandomKey(6) + utils.MD5Hash(queryString+jlKeyG(config)) + helper.RandomKey(6)
	headers := map[string]string{
		"Content-Type": "x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/CreateFreeSpin?%s&Key=%s", config.JILI.API, queryString, key)

	betAmount, err := decimal.NewFromString(data.BetAmount)
	if err == nil {
		if betAmount.IsPositive() {
			requestURI = fmt.Sprintf("%v&BetValue=%v", requestURI, betAmount.String())
		}
	}
	statusCode, body, err := utils.HttpPostWithPushLog(nil, "freeSpin", "JILI", requestURI, headers)
	ctx.Logger().Printf("jili.FreeSpin.requestURI=%v,statusCode=%v, body=%v, err=%v\n", requestURI, statusCode, string(body), err)
	if err != nil {
		return err
	}

	result := jiliFreeSpinResult{}
	err = helper.JsonUnmarshal(body, &result)
	if err != nil {
		return err
	}
	if result.ErrorCode == 4 && result.Message == "free spin quota not enough" {
		err := modules.CancelUserRotateNumCall(utils.MerchantDB, utils.MerchantRedis, uid, gameId, data.RotateId)
		ctx.Logger().Printf("FreeSpin.CancelUserRotateNumCall.uid=%v, gameId=%v, data=%+v\n", uid, gameId, data.RotateId)
		utils.TgSend("CancelUserRotateNumCall,%v,%v,%v,%v", uid, gameId, data.RotateId, err)
		if err != nil {
			ctx.Logger().Printf("FreeSpin.CancelUserRotateNumCall.err=%v\n", err)
			return err
		}
	}
	if result.ErrorCode != 0 {
		return fmt.Errorf(string(body))
	}
	ctx.Logger().Printf("jili.FreeSpin.success.%v,%v,%v,%v\n", userToken, gameId, data.RotateId, data.BetAmount)
	return nil
}

type JILIFreeSpinRecordSummaryResponse struct {
	ErrorCode int                           `json:"ErrorCode"`
	Message   string                        `json:"Message"`
	Data      JILIFreeSpinRecordSummaryData `json:"Data"`
}

type JILIFreeSpinRecordSummaryData struct {
	Result   []JILIFreeSpinRecordSummaryResult `json:"Result"`
	Overview JILIFreeSpinRecordSummaryOverview `json:"Overview"`
}

type JILIFreeSpinRecordSummaryResult struct {
	BetAmount    decimal.Decimal `json:"BetAmount"`
	PayoffAmount decimal.Decimal `json:"PayoffAmount"`
	Turnover     decimal.Decimal `json:"Turnover"`
	Preserve     decimal.Decimal `json:"Preserve"`
	WagersCount  int             `json:"WagersCount"`
	Currency     string          `json:"Currency"`
	GameId       *int            `json:"GameId,omitempty"`
}

type JILIFreeSpinRecordSummaryOverview struct {
	TotalSend   int `json:"TotalSend"`
	TotalUsed   int `json:"TotalUsed"`
	TotalUnused int `json:"TotalUnused"`
}

var cacheJiliFreeSpinUnused = 0

func GetFreeSpinRecordSummary(ctx *fasthttp.RequestCtx, config utils.PlatCfg_t) error {
	startTime := time.Now().Add(-time.Hour * 24 * 30).In(jiliLoc).Format("2006-01-02T15:04:05")
	endTime := time.Now().In(jiliLoc).Format("2006-01-02T15:04:05")
	queryString := fmt.Sprintf("StartTime=%v&EndTime=%v&AgentId=%v", startTime, endTime, config.JILI.AgentID)
	key := helper.RandomKey(6) + utils.MD5Hash(queryString+jlKeyG(config)) + helper.RandomKey(6)
	headers := map[string]string{
		"Content-Type": "x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/GetFreeSpinRecordSummary?%s&Key=%s", config.JILI.API, queryString, key)
	statusCode, body, err := utils.HttpPostWithPushLog(nil, "getFreeSpinRecordSummary", "JILI", requestURI, headers)
	ctx.Logger().Printf("jili.GetFreeSpinRecordSummary.requestURI=%v,statusCode=%v, body=%v, err=%v\n", requestURI, statusCode, string(body), err)
	if err != nil {
		return err
	}
	if statusCode != fasthttp.StatusOK {
		return fmt.Errorf("statusCode=%v,body=%v", statusCode, string(body))
	}
	var rsp JILIFreeSpinRecordSummaryResponse
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return err
	}
	if rsp.ErrorCode != 0 {
		return fmt.Errorf("ErrorCode=%v, Message=%v", rsp.ErrorCode, rsp.Message)
	}
	cacheJiliFreeSpinUnused = rsp.Data.Overview.TotalUnused
	utils.TgSend("jilifreespin.TotalUnused=%v,%v", cacheJiliFreeSpinUnused, config.JILI.AgentID)
	ctx.Logger().Printf("jili.GetFreeSpinRecordSummary.success, data=%+v\n", rsp.Data)
	return nil
}

func JILIAuth(ctx *fasthttp.RequestCtx) JILIAuthRsp {

	rsp := JILIAuthRsp{
		ErrorCode: 0,
		Message:   "Success",
	}
	req := JILIAuthReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		fmt.Println("JILIAuth", err)
		return rsp
	}
	ctx.Logger().Printf("JILIAuth.JILIAuthReq=%v", string(ctx.PostBody()))

	rspPlayer := utils.ParsePlayerId(req.Token)
	mb, err := utils.MemberFindOne(rspPlayer)
	if err != nil || mb.State != 0 {
		rsp.ErrorCode = 4
		rsp.Message = "Token expired"
		fmt.Println("JILIAuth.err != nil || mb.State != 0", err)
		return rsp
	}

	rsp.Username = req.Token
	rsp.Token = req.Token
	rsp.Currency = "PHP"
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		fmt.Println("JILIAuth", err)
		return rsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	tm := ctx.Time()
	tomBegin, _ := goment.Day(tm, tm.Location(), 1)
	expireTime := tomBegin.Add(8 * time.Hour)
	seconds := expireTime.Unix() - tm.Unix()
	key := "mg:lastvist:" + mb.Uid
	utils.MerchantRedis.Set(ctx, key, ctx.Time().UnixMilli(), time.Duration(seconds)*time.Second)

	ctx.Logger().Printf("MemberLastVisit %s %d %d", mb.Uid, expireTime.UnixMilli(), seconds)
	rsp.Balance, _ = balance.Float64()
	return rsp
}

/*
{"reqId":"3d7d827e-304f-42e4-8893-1e1ea8f55b00","token":"sgdev7027011780678635473747","currency":"BRL","game":226,"round":1338444096000100226,"wagersTime":1724647956,"betAmount":1.2,"winloseAmount":0.72}
*/
func JILIBet(ctx *fasthttp.RequestCtx) JILIBetRsp {

	start := time.Now()
	rsp := JILIBetRsp{
		ErrorCode: 0,
		Message:   "Success",
	}
	req := JILIBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		ctx.Logger().Printf("JILIBetUnmarshalERR %s %s", string(ctx.PostBody()), err.Error())
		return rsp
	}

	ctx.Logger().Printf("JILIBet.JILIBetReq=%v", string(ctx.PostBody()))
	rspPlayer := utils.ParsePlayerId(req.Token)
	mb, err := utils.MemberFindOne(rspPlayer)
	if err != nil || mb.State != 0 {
		rsp.ErrorCode = 4
		rsp.Message = "Token expired"
		fmt.Println("JILIBet.err != nil || mb.State != 0", err)
		return rsp
	}

	rsp.Username = req.Token
	rsp.Token = req.Token
	rsp.Currency = "PHP"
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		fmt.Println("JILIBet", err)
		return rsp
	}

	round := fmt.Sprintf("%d", req.Round)
	// 仅捕鱼游戏会携带
	transactionId := fmt.Sprintf("%d", req.TransactionId)
	// 投注金额
	betAmount := decimal.NewFromFloat(req.BetAmount)
	if betAmount.GreaterThan(balance) {
		rsp.ErrorCode = 2
		rsp.Message = "Not enough balance"
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, round, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		fmt.Println("JILIBet", err)
		return rsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		rsp.ErrorCode = 1
		rsp.Message = "Already accepted"
		fmt.Println("JILIBet.Already accepted", err)
		return rsp
	}

	ctx.Logger().Printf("JILIBet.timeout.TransactionMapFindOne=%v\n", time.Since(start).Seconds())
	// 派彩金额
	winLoseAmount := decimal.NewFromFloat(req.WinLoseAmount)
	gameId := fmt.Sprintf("%d", req.Game)
	g, err := utils.CacheGameFindOne("jili", gameId)
	if err != nil {
		ctx.Logger().Printf("JILIBet.CacheGameFindOne err:%v\n", err)
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		fmt.Println("JILIBet", err)
		return rsp
	}

	transExec := time.Now()
	//投注
	ts := time.Unix(req.WagersTime, 0) // 秒级时间戳
	transArg := utils.TransactionBetAndPayoutArg{
		BillNo:      round,
		OperationNo: transactionId,
		PlatformID:  g.PlatformId,
		BetAmount:   betAmount.Abs(),
		PriceAmount: winLoseAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "jili",
	}
	err = utils.TransactionBetAndPayout(mb, transArg)
	//err = utils.TransactionSlotBetNSettleExecWithMap(mb, round, transactionId, g.PlatformId, balance, betAmount.Abs(), winLoseAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR jili %s %v", round, err)
			rsp.Balance, _ = balance.Float64()
			return rsp
		}

		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		fmt.Println("JILIBet", err)
		return rsp
	}
	ctx.Logger().Printf("JILIBet.BetNSettleExecUsed %v\n", time.Since(transExec).Seconds())
	// 输赢金额
	netAmount := winLoseAmount.Sub(betAmount)
	gameType, ok := jiliGameTypes[req.Game]
	if !ok {
		gameType = modules.GameTypeSlot
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(round, 0),
		BillNo:         round,
		RoundId:        round,
		PlatformBillNo: round,
		PlatformId:     g.PlatformId,
		PlatformName:   "jili",
		PlayerName:     req.Token,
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
		GameClass:      gameType,
		BetAmount:      betAmount.Abs().String(),
		ValidBetAmount: betAmount.Abs().String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("jili", mb.Uid, gameId),
	}
	if req.FreeSpinData != nil {
		err = modules.DecUserRotateNumCall(utils.MerchantDB, utils.MerchantRedis, mb.Uid,
			fmt.Sprintf("%v", gm.BillNoHash), g.Id, netAmount.Abs().String(), req.FreeSpinData.ReferenceId, req.FreeSpinData.Remain)
		if err != nil {
			utils.TgSend("JiliDecUserRotateNumCall.ERR %s %s", ctx.String(), err.Error())
		}
	}

	// 实时返水
	gr := modules.GameRebate{
		Uid:            mb.Uid,                   // 用户ID
		BillNo:         round,                    // 平台唯一注单流水号
		BetTime:        ts.UnixMilli(),           // 投注时间
		PlatformId:     g.PlatformId,             // 接口平台 如 AG MG
		Username:       mb.Username,              // 玩家账号
		GameClass:      gameType,                 // 游戏类型
		GameCode:       gameId,                   // 第三方游戏名称编码
		ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
		State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
		SettleTime:     ts.UnixMilli(),           // 结算时间
		Prefix:         utils.Prefix,             // 前缀
	}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		ctx.Logger().Printf("JiliBetAddTaskERR %v", err)
	}

	utils.RealtimeRebate(gr)
	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance, _ = b.Float64()
		return rsp
	}

	ctx.Logger().Printf("JILIBetUsed %v\n", time.Since(transExec).Seconds())
	rsp.Balance, _ = balance.Float64()
	return rsp
}

func JILICancelBet(ctx *fasthttp.RequestCtx) JILICancelBetRsp {

	rsp := JILICancelBetRsp{
		ErrorCode: 0,
		Message:   "Success",
	}
	req := JILICancelBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("JILICancelBet.helper.JsonUnmarshal.err=%v\n", err)
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}
	ctx.Logger().Printf("JILICancelBet.JILICancelBetReq=%v", string(ctx.PostBody()))

	rspPlayer := utils.ParsePlayerId(req.Token)
	mb, err := utils.MemberFindOne(rspPlayer)
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("JILICancelBet.utils.MemberFindOne.err=%v, mb.State=%v\n", err, mb.State)
		rsp.ErrorCode = 4
		rsp.Message = "Token expired"
		return rsp
	}

	rsp.Username = req.Token
	rsp.Currency = "PHP"
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}

	round := fmt.Sprintf("%d", req.Round)
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, round, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		rsp.ErrorCode = 2
		rsp.Message = "Round not found"
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionSettledBetCancel, mb.Uid, round, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}

	if err == nil {
		rsp.ErrorCode = 1
		rsp.Message = "Already canceled"
		return rsp
	}

	// 投注金额
	betAmount := decimal.NewFromFloat(req.BetAmount)
	// 派彩金额
	winLoseAmount := decimal.NewFromFloat(req.WinLoseAmount)
	winAmount := betAmount.Sub(winLoseAmount)
	// 余额不够取消时
	if balance.Add(winAmount).IsNegative() {
		rsp.ErrorCode = 6
		rsp.Message = "Already accepted and cannot be canceled"
		return rsp
	}

	gameId := fmt.Sprintf("%d", req.Game)
	g, err := utils.CacheGameFindOne("jili", gameId)
	if err != nil {
		ctx.Logger().Printf("JILIBet.CacheGameFindOne err:%v\n", err)
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		fmt.Println("JILIBet", err)
		return rsp
	}
	//投注
	ts := ctx.Time()
	transArg := utils.TransactionArg{
		BillNo:      round,
		OperationNo: "",
		PlatformID:  g.PlatformId,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "jili",
		CashType:    modules.TransactionSettledBetCancel,
	}
	err = utils.TransactionSettleCancel(mb, transArg)
	//err = utils.TransactionSlotBetNSettleCancelExecWithMap(mb, round, "", g.PlatformId,
	//	modules.TransactionSettledBetCancel, winAmount, ts.UnixMilli(), 1, g.Compliance == 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR jili %s %v", round, err)
			rsp.Balance, _ = balance.Float64()
			return rsp
		}

		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		ctx.Logger().Printf("JILICancelBet.TransactionExec.ERR %v\n", err)
		return rsp
	}

	record := map[string]interface{}{
		"prefix":           utils.Prefix,
		"bill_no_hash":     utils.Xxhash(round, 0),
		"bill_no":          round,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
	}
	bytes, _ := helper.JsonMarshal(record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("JILICancelBetAddTask.ERR", err)
	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance, _ = b.Float64()
		return rsp
	}

	rsp.Balance, _ = balance.Float64()
	return rsp
}

func JILISessionBet(ctx *fasthttp.RequestCtx) JILISessionBetRsp {

	rsp := JILISessionBetRsp{
		ErrorCode: 0,
		Message:   "Success",
	}
	req := JILISessionBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("JILISessionBet.helper.JsonUnmarshal.err=%v\n", err)
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}

	ctx.Logger().Printf("JILISessionBet.JILISessionBetReq=%v", string(ctx.PostBody()))
	rspPlayer := utils.ParsePlayerId(req.Token)
	mb, err := utils.MemberFindOne(rspPlayer)
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("JILISessionBet.utils.MemberFindOne.err=%v,state=%v\n", err, mb.State)
		rsp.ErrorCode = 4
		rsp.Message = "Token expired"
		return rsp
	}

	rsp.Username = req.Token
	rsp.Token = req.Token
	rsp.Currency = "PHP"
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("JILISessionBet.utils.MemberBalance.err=%v\n", err)
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}

	round := fmt.Sprintf("%d", req.Round)
	sessionId := fmt.Sprintf("%d", req.SessionId)
	gameId := fmt.Sprintf("%d", req.Game)
	g, err := utils.CacheGameFindOne("jili", gameId)
	if err != nil {
		ctx.Logger().Printf("JILIBet.CacheGameFindOne err:%v\n", err)
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}
	gameType, ok := jiliGameTypes[req.Game]
	if !ok {
		gameType = modules.GameTypeSlot
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	validBetAmount := decimal.NewFromFloat(req.Turnover)
	//投注
	ts := time.Unix(req.WagersTime, 0) // 秒级时间戳
	if req.Ty == 1 {                   //下注
		_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, sessionId, round, "", 2)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger().Printf("JILISessionBet.TransactionMapFindOne.err=%v\n", err)
			rsp.ErrorCode = 5
			rsp.Message = "Other error"
			return rsp
		} else if err == nil { //此处说明已经有该注单下注帐变了
			rsp.ErrorCode = 2
			rsp.Message = "Already accepted"
			return rsp
		}

		// 下注金额
		betAmount := decimal.NewFromFloat(req.BetAmount)
		// 预扣金额
		preserve := decimal.NewFromFloat(req.Preserve)
		//真实扣款金额 = 下注金额+预扣金额
		realBetAmount := betAmount.Add(preserve)
		if realBetAmount.GreaterThan(balance) {
			rsp.ErrorCode = 2
			rsp.Message = "Not enough balance"
			return rsp
		}

		transArg := utils.TransactionArg{
			BillNo:      sessionId,
			OperationNo: round,
			PlatformID:  g.PlatformId,
			Amount:      realBetAmount.Abs(),
			CreatedAt:   ts.UnixMilli(),
			GenType:     2,
			IsCmpl:      utils.GameIsCompliance(g),
			Provider:    "jili",
			CashType:    modules.TransactionBet,
		}
		_, err = utils.TransactionSub(mb, transArg)
		//_, err = utils.TransactionJiliSessionBetExecWithMap(mb, sessionId, round, "", g.PlatformId, balance, realBetAmount.Abs(), ts.UnixMilli(), 1)
		if err != nil {
			ctx.Logger().Printf("JILISessionBet.utils.TransactionBetExec.err=%v\n", err)
			if strings.HasPrefix(err.Error(), "Error 1062") {
				ctx.Logger().Printf("1062ERR jili %s %v", sessionId, err)
				rsp.Balance, _ = balance.Float64()
				return rsp
			}

			rsp.ErrorCode = 5
			rsp.Message = "Other error"
			return rsp
		}
		gm := modules.GameRecord{
			Id:             helper.GenId(),
			BillNoHash:     utils.Xxhash(sessionId, 0),
			BillNo:         sessionId,
			RoundId:        sessionId,
			PlatformBillNo: sessionId,
			PlatformId:     g.PlatformId,
			PlatformName:   "jili",
			PlayerName:     req.Token,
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
			GameClass:      gameType,
			BetAmount:      betAmount.Abs().String(),
			ValidBetAmount: validBetAmount.Abs().String(),
			NetAmount:      "0",
			Tester:         mb.Tester,
			State:          0,
			BetTime:        ts.UnixMilli(),
			SettleTime:     0,
			Domain:         domain,
			ShopId:         uint64(mb.Sid),
			Node:           utils.GetOrderGameNode("jili", mb.Uid, gameId),
		}
		bytes, _ := helper.JsonMarshal(gm)
		_, err = utils.StreamXAdd("game_record", bytes)
		if err != nil {
			ctx.Logger().Printf("JILISessionBet.utils.StreamXAdd.err=%v\n", err)
		}

	} else { //结算
		// 没有对应投注单
		//trxs, err := utils.BetTransactions("", []string{sessionId})
		trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, sessionId, "", "", 1)
		if err != nil {
			ctx.Logger().Printf("JILISessionBet.utilsTransactionFindOneByMap=%v\n", err)
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			rsp.ErrorCode = 5
			rsp.Message = "Other error"
			return rsp
		} else if errors.Is(err, sql.ErrNoRows) { //没有对应投注账变
			rsp.ErrorCode = 5
			rsp.Message = "No bet record:" + sessionId
			return rsp
		}

		_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, sessionId, round, "", 1)
		if err != nil {
			ctx.Logger().Printf("JILISessionBet.TransactionMapFindOne.ERR %s %s %v", sessionId, round, err)
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			rsp.ErrorCode = 5
			rsp.Message = "Other error"
			return rsp
		} else if !errors.Is(err, sql.ErrNoRows) {
			rsp.ErrorCode = 1
			rsp.Message = "Already accepted"
			return rsp
		}

		// 下注金额
		betAmount := decimal.NewFromFloat(req.BetAmount)
		// 预扣金额
		preserve := decimal.NewFromFloat(req.Preserve)
		// 预扣金额
		winLoseAmount := decimal.NewFromFloat(req.WinLoseAmount)
		// 真实扣款金额 = 派彩+（预扣金额-下注金额）
		realSettleAmount := preserve.Sub(betAmount).Add(winLoseAmount)

		transArg := utils.TransactionArg{
			BillNo:      sessionId,
			OperationNo: round,
			PlatformID:  g.PlatformId,
			Amount:      realSettleAmount.Abs(),
			CreatedAt:   ts.UnixMilli(),
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(g),
			Provider:    "jili",
			CashType:    modules.TransactionPayout,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionSettleExecWithMap(mb, sessionId, round, "", g.PlatformId, balance, realSettleAmount.Abs(), ts.UnixMilli(), 1)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				ctx.Logger().Printf("1062ERR jili %s %v", sessionId, err)
				rsp.Balance, _ = balance.Float64()
				return rsp
			}

			ctx.Logger().Printf("JILISessionBet.TransactionPayout.ERR %s %v\n", sessionId, err)
			rsp.ErrorCode = 5
			rsp.Message = "Other error"
			return rsp
		}

		if betAmount.IsZero() && preserve.IsZero() {
			//for _, trx := range trxs {
			wAmount, _ := decimal.NewFromString(trans.Amount)
			betAmount = betAmount.Add(wAmount.Abs())
			//}
		}
		// 输赢金额
		netAmount := winLoseAmount.Sub(validBetAmount)
		gm := modules.GameRecord{
			Id:             helper.GenId(),
			BillNoHash:     utils.Xxhash(sessionId, 0),
			BillNo:         sessionId,
			RoundId:        sessionId,
			PlatformBillNo: sessionId,
			PlatformId:     g.PlatformId,
			PlatformName:   "jili",
			PlayerName:     req.Token,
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
			GameClass:      gameType,
			BetAmount:      betAmount.Abs().String(),
			ValidBetAmount: validBetAmount.Abs().String(),
			NetAmount:      netAmount.String(),
			Tester:         mb.Tester,
			State:          1,
			BetTime:        ts.UnixMilli(),
			SettleTime:     ts.UnixMilli(),
			Domain:         domain,
			ShopId:         uint64(mb.Sid),
			Node:           utils.GetOrderGameNode("jili", mb.Uid, gameId),
		}
		if req.FreeSpinData != nil {
			g, err := utils.GameFindOneByGameId("jili", gameId)
			if err != nil {
				ctx.Logger().Printf("JILIBet.GameFindOneByGameId.err=%v", err)
			} else {
				err := modules.DecUserRotateNumCall(utils.MerchantDB, utils.MerchantRedis, mb.Uid, fmt.Sprintf("%v", gm.BillNoHash), g.Id, netAmount.Abs().String(), req.FreeSpinData.ReferenceId, req.FreeSpinData.Remain)
				if err != nil {
					utils.TgSend("DecUserRotateNumCall,%v,%v", ctx.String(), err)
					ctx.Logger().Printf("JILISessionBet.DecUserRotateNumCall.err=%v", err)
				}
				if utils.Prefix != "fbt" {
					utils.TgSend("jili.DecUserRotateNumCall.%v,%v\n", mb.Uid, g.Id)
				}
			}
		}
		// 实时返水
		gr := modules.GameRebate{
			Uid:            mb.Uid,                   // 用户ID
			BillNo:         sessionId,                // 平台唯一注单流水号
			BetTime:        ts.UnixMilli(),           // 投注时间
			PlatformId:     g.PlatformId,             // 接口平台 如 AG MG
			Username:       mb.Username,              // 玩家账号
			GameClass:      gameType,                 // 游戏类型
			GameCode:       gameId,                   // 第三方游戏名称编码
			ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
			State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
			SettleTime:     ts.UnixMilli(),           // 结算时间
			Prefix:         utils.Prefix,             // 前缀
		}
		bytes, _ := helper.JsonMarshal(gm)
		//err = utils.RocketPublish("game_record", bytes)
		_, err = utils.StreamXAdd("game_record", bytes)
		if err != nil {
			fmt.Println("RocketPublish", err)
		}
		ctx.Logger().Printf("JILISessionBet.StreamXAdd.round=%v\n", round)

		utils.RealtimeRebate(gr)

	}

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		ctx.Logger().Printf("JILISessionBet.utils.MemberBalance.err=%v\n", err)
		rsp.Balance, _ = b.Float64()
		return rsp
	}

	rsp.Balance, _ = balance.Float64()
	return rsp
}

func JILISessionCancelBet(ctx *fasthttp.RequestCtx) JILICancelSessionBetRsp {

	rsp := JILICancelSessionBetRsp{
		ErrorCode: 0,
		Message:   "Success",
	}
	req := JILICancelSessionBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}
	ctx.Logger().Printf("JILICancelSessionBet.JILICancelSessionBetReq=%v", string(ctx.PostBody()))

	rspPlayer := utils.ParsePlayerId(req.Token)
	mb, err := utils.MemberFindOne(rspPlayer)
	if err != nil || mb.State != 0 {
		rsp.ErrorCode = 4
		rsp.Message = "Token expired"
		return rsp
	}

	rsp.Username = req.Token
	rsp.Currency = "PHP"
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}

	round := fmt.Sprintf("%d", req.Round)
	sessionId := fmt.Sprintf("%d", req.SessionId)
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, sessionId, round, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		rsp.ErrorCode = 2
		rsp.Message = "Round not found"
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, sessionId, round, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}
	if err == nil {
		rsp.ErrorCode = 1
		rsp.Message = "Already canceled"
		return rsp
	}

	// 投注金额
	betAmount := decimal.NewFromFloat(req.BetAmount)
	// 预扣金额
	preserve := decimal.NewFromFloat(req.Preserve)
	//真实扣款金额 = 下注金额+预扣金额
	realBetAmount := betAmount.Add(preserve)

	gameId := fmt.Sprintf("%d", req.Game)
	g, err := utils.CacheGameFindOne("jili", gameId)
	if err != nil {
		ctx.Logger().Printf("JILIBet.CacheGameFindOne %s err:%v\n", gameId, err)
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		fmt.Println("JILIBet", err)
		return rsp
	}

	//投注
	ts := ctx.Time()
	transArg := utils.TransactionArg{
		BillNo:      sessionId,
		OperationNo: round,
		PlatformID:  g.PlatformId,
		Amount:      realBetAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "jili",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb,
	//	sessionId, round, g.PlatformId, balance, realBetAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR jili %s %v", sessionId, err)
			rsp.Balance, _ = balance.Float64()
			return rsp
		}

		ctx.Logger().Printf("JILISessionCancelBet.TransactionAdd.ERR %s %v", sessionId, err)
		rsp.ErrorCode = 5
		rsp.Message = "Other error"
		return rsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(sessionId, 0),
		"bill_no":          sessionId,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
	}
	bytes, _ := helper.JsonMarshal(record)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	ctx.Logger().Printf("JILISessionCancelBet.Succeed %s", sessionId)
	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance, _ = b.Float64()
		return rsp
	}

	rsp.Balance, _ = balance.Float64()
	return rsp
}
