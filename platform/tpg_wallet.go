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
	tpgbatLanguage = map[string]string{
		"zh_CN": "zh-cn", //简体中文
		"en_US": "en",    //英语
		"vi_VN": "vi",    //越南语
		"pt_BR": "pt",    //葡萄牙语
		"th_TH": "th",    //泰语
		"ko_KR": "ko",    //韩语
		"hi_IN": "",      //印地语
		"in_ID": "id",    //印尼语
	}
	tpgLoc, _ = time.LoadLocation("Asia/Shanghai")
)

type single_tgp_t struct{}

func (single_tgp_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_tgp_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (that single_tgp_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	config, curNode := utils.GetPlatConfig(args["uid"], "tpg", args["gamecode"])
	token, err := that.GetTpgToken(ctx, config, args, curNode)
	if err != nil {
		ctx.Logger().Printf("tpg.GetTpgTokenERR.curNode=%d, err=%s\n", curNode, err.Error())
		return "", errors.New("platform login error")
	}

	//有些列表id有重复
	strs := strings.Split(args["gamecode"], "_")
	if len(strs) != 2 {
		return "", errors.New("platform login error")
	}

	gametype := strs[0]
	gameid := strs[1]
	requestURI := fmt.Sprintf("%s/game/direct2Game/%s/%s/%s/4/%s?lang=%s&backUrl=%s",
		config.TPG.GameAPI, config.TPG.OperatorId,
		gametype, gameid, token, tpgbatLanguage[args["lang"]], config.TPG.BackUrl)

	//statusCode, body, err := utils.HttpGetWithPushLog(args["username"], "TPG", requestURI)
	ctx.Logger().Printf("tpg.Launch.curNode=%d, requestURI=%s\n", curNode, requestURI)
	// if err != nil {
	// 	fmt.Println("tpg url launch  error ", err)
	// 	return "", errors.New("platform login error")
	// }

	// if statusCode != fasthttp.StatusFound {
	// 	fmt.Println("tpg http get status code ", statusCode)
	// 	return "", errors.New("platform login error")
	// }
	return requestURI, nil
}

func (that single_tgp_t) GetTpgToken(ctx *fasthttp.RequestCtx, config utils.PlatCfg_t,
	args map[string]string, curNode int) (string, error) {

	ip := args["ip"]
	player := utils.GenVenuePlayerId(curNode, args["phone"])
	requestURI := fmt.Sprintf("%s/game/GetGameToken?operatorId=%s&playerName=%s&displayName=%s&currency=PHP&loginIp=%s",
		config.TPG.API,
		config.TPG.OperatorId,
		player, player,
		ip)

	statusCode, body, err := utils.HttpGetWithPushLog(args["username"], "tpg", requestURI)
	ctx.Logger().Printf("tpg.GetTpgToken.curNode=%d, requestURI=%s, statusCode=%s, res=%s, err=%v\n",
		curNode, requestURI, statusCode, string(body), err)
	if err != nil {
		return "", err
	}

	if statusCode != fasthttp.StatusOK {
		return "", errors.New("tpg http get token status error")
	}

	resp := TpgResponse{}
	err = helper.JsonUnmarshal(body, &resp)
	if err != nil {
		return "", errors.New("tpg get token format error")
	}

	if resp.Status != 1 {
		return "", errors.New("tpg gettoken status error")
	}

	return resp.Message, nil
}

func Tpg(ctx *fasthttp.RequestCtx) TpgResponse {

	ctx.Logger().Printf("Tpg.ctx.PostArgs().String()=%v", ctx.PostArgs().String())

	resp := TpgResponse{
		Status: 999,
	}
	action := string(ctx.PostArgs().Peek("actionType"))

	switch action {
	case "GET_BALANCE": //获取余额
		resp = TpgGetBalance(ctx)
	case "DEDUCTION": //扣款
		//=username=dev_9662633965&transactionId=202507071739403018-8693893&actionType=DEDUCTION&gameType=1&gameTheme=75&requestId=5207988&amount=10.000&reason=BET_AMOUNT&jackpotContribution=0.1&isFreeSpinCampaign=0&freeSpinLastSpin=0&freespinEndRound=0&transDate=2025-07-07+17%3A39%3A40&game_client_platform=0&ValidBetAmount=10.000
		resp = TpgDeduction(ctx)
	case "PAYOUT": //支付
		//=username=dev_9662633965&transactionId=202507071739403018-8693893&actionType=PAYOUT&gameType=1&gameTheme=75&requestId=5207989&amount=0&reason=PAYOUT&isFreeSpinCampaign=0&freeSpinLastSpin=0&freespinEndRound=0&jackpotPayout=0&transDate=2025-07-07+17%3A39%3A40&game_client_platform=0
		resp = TpgPayout(ctx)
	case "ROLLBACK": //回滚
		resp = TpgRollback(ctx)
	case "DEDUCT_AND_PAYOUT": //捕鱼用
		//=username=dev_9662633965&transactionId=F-320250707174705851141524&deductAmount=8.000000&deductReason=BET_AMOUNT&payoutAmount=4.000000&payoutReason=PAYOUT&actionType=DEDUCT_AND_PAYOUT&gameType=10&gameTheme=4&isFreeSpinCampaign=0&DeductDate=2025-07-07+17%3A47%3A05&PayoutDate=2025-07-07+17%3A47%3A05&ValidBetAmount=8.000000&jackpotContribution=0.240000&requestId=5207998
		resp = TpgDeductAndPayout(ctx)
	}
	return resp
}

func TpgGetBalance(ctx *fasthttp.RequestCtx) TpgResponse {

	resp := TpgResponse{
		Status: 999,
	}

	userName := string(ctx.PostArgs().Peek("username"))
	playerName := utils.ParsePlayerId(userName)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil {
		resp.Message = "invalid user"
		fmt.Println("tpg req balance member find error ", err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Message = "find balance err"
		fmt.Println("tpg req balance balance find error ", err)
		return resp
	}

	resp.Status = 0
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

func TpgDeduction(ctx *fasthttp.RequestCtx) TpgResponse {

	resp := TpgResponse{
		Status: 999,
	}

	userName := string(ctx.PostArgs().Peek("username"))
	transferId := string(ctx.PostArgs().Peek("transactionId"))
	gameType := ctx.PostArgs().GetUintOrZero("gameType")
	gameTheme := ctx.PostArgs().GetUintOrZero("gameTheme")
	//operationNo := string(ctx.PostArgs().Peek("requestId"))
	fAmount := ctx.PostArgs().GetUfloatOrZero("amount")
	//fValidBetAmount := ctx.PostArgs().GetUfloatOrZero("ValidBetAmount")
	transDate := string(ctx.PostArgs().Peek("transDate"))

	billNo := transferId
	operationNo := fmt.Sprintf("%v-%v", billNo, modules.TransactionBet)

	playerName := utils.ParsePlayerId(userName)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		resp.Status = 1
		resp.Message = "Invalid username"
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 1
		resp.Message = "find balance err"
		fmt.Println("tpg req deduction balance find error ", err)
		return resp
	}

	amount := decimal.NewFromFloat(fAmount)
	//validBetAmount := decimal.NewFromFloat(fValidBetAmount)

	// 输赢金额加余额是否大于0
	if balance.LessThan(amount.Abs()) {
		resp.Status = 3
		resp.Message = "Insufficient funds"
		return resp
	}

	gameid := fmt.Sprintf("%d_%d", gameType, gameTheme)
	//gamename := tpgGameNameMap[gameid]
	pid := tpgGamePIds[gameid]
	//gtype := ""
	//switch gameType {
	//case 1, 6:
	//	gtype = modules.GameTypeSlot
	//case 3:
	//	gtype = modules.GameTypeTable
	//case 10:
	//	gtype = modules.GameTypeFish
	//}

	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, billNo, operationNo, pid, 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		fmt.Println("tpg req deduction bet transcation find one error ", err)
		return resp
	}

	if err == nil {
		resp.Status = 0
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}

	ts, err := time.ParseInLocation(time.DateTime, transDate, tpgLoc)
	if err != nil {
		ctx.Logger().Printf("TpgDeduction.time.ParseInLocation=%v", err)
		return resp
	}
	{
		BillNoHash := utils.Xxhash(transferId, 0)
		err = utils.SetOrderTime(BillNoHash, ts.UnixMilli(), time.Minute*5)
		if err != nil {
			ctx.Logger().Printf("TpgDeduction.utils.SetOrderTime.err=%v", err)
			return resp
		}
	}

	curGame, _ := utils.CacheGameFindOne("tpg", gameid)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  pid,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "tpg",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, billNo, operationNo, "", pid, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Status = 0
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		resp.Status = 2
		fmt.Println("tpg req deduction bet transactionBetExec error ", err)
		return resp
	}

	//domain, _ := utils.GetLoginDomain(mb.Uid)
	//gm := modules.GameRecord{
	//	BillNoHash:     utils.Xxhash(billNo, 0),
	//	BillNo:         billNo,
	//	PlatformBillNo: billNo,
	//	PlatformId:     pid,
	//	PlatformName:   "tpg",
	//	PlayerName:     userName,
	//	Detail:         "[]",
	//	GameName:       gamename,
	//	GameCode:       gameid,
	//	ParentName:     mb.ParentName,
	//	ParentUid:      mb.ParentUid,
	//	Uid:            mb.Uid,
	//	Username:       mb.Username,
	//	Phone:          mb.Phone,
	//	Prefix:         utils.Prefix,
	//	CreatedAt:      ts.UnixMilli(),
	//	UpdatedAt:      ts.UnixMilli(),
	//	GameClass:      gtype,
	//	BetAmount:      amount.String(),
	//	ValidBetAmount: validBetAmount.String(),
	//	NetAmount:      "0",
	//	Tester:         mb.Tester,
	//	State:          0,
	//	BetTime:        ts.UnixMilli(),
	//	Domain:         domain,
	//	ShopId:         uint64(mb.Sid),
	//	Node:           utils.GetOrderGameNode("tpg", mb.Uid),
	//}

	// 写入到数据库中
	//bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	//_, err = utils.StreamXAdd("game_record", bytes)
	//if err != nil {
	//	fmt.Println("RocketPublish", err)
	//}
	resp.Status = 0
	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

func TpgPayout(ctx *fasthttp.RequestCtx) TpgResponse {
	resp := TpgResponse{
		Status: 999,
	}

	userName := string(ctx.PostArgs().Peek("username"))
	transferId := string(ctx.PostArgs().Peek("transactionId"))
	gameType := ctx.PostArgs().GetUintOrZero("gameType")
	gameTheme := ctx.PostArgs().GetUintOrZero("gameTheme")
	//operationNo := string(ctx.PostArgs().Peek("requestId"))
	fAmount := ctx.PostArgs().GetUfloatOrZero("amount")
	transDate := string(ctx.PostArgs().Peek("transDate"))

	billNo := transferId
	betOperationNo := fmt.Sprintf("%v-%v", billNo, modules.TransactionBet)
	operationNo := fmt.Sprintf("%v-%v", billNo, modules.TransactionPayout)
	playerName := utils.ParsePlayerId(userName)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		resp.Status = 1
		resp.Message = "Invalid username."
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	gameid := fmt.Sprintf("%d_%d", gameType, gameTheme)
	pid := tpgGamePIds[gameid]
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, billNo, operationNo, pid, 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Printf("TpgPayout.TransactionMapFindOne.err!=nil,%v,%v,%v\n", billNo, operationNo, err)
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	if err == nil {
		ctx.Logger().Printf("TpgPayout.TransactionMapFindOne.err==nil,%v,%v\n", billNo, operationNo)
		resp.Status = 0
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}

	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, betOperationNo, pid, 1)
	if err != nil {
		ctx.Logger().Printf("TpgPayout.TransactionFindOneByMap.err=%v,%v,%v\n", err, billNo, betOperationNo)
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	winAmount := decimal.NewFromFloat(fAmount)
	betAmount, err := decimal.NewFromString(trans.Amount)
	if err != nil {
		ctx.Logger().Printf("TpgPayout.tpg req TpgPayout NewFromString trans.Amount error.err=%v,%v,%v\n", err, billNo, betOperationNo)
		return resp
	}

	ts, err := time.ParseInLocation(time.DateTime, transDate, tpgLoc)
	if err != nil {
		ctx.Logger().Printf("TpgPayout.time.ParseInLocation=%v", err)
		return resp
	}

	BillNoHash := utils.Xxhash(transferId, 0)
	betTime, err := utils.GetOrderTime(BillNoHash)
	if err != nil && betTime != -1 {
		betTime = ts.UnixMilli()
	}

	curGame, _ := utils.CacheGameFindOne("tpg", gameid)
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: operationNo,
		PlatformID:  pid,
		Amount:      winAmount.Abs(),
		CreatedAt:   ctx.Time().UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "tpg",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb,
	//	transferId, operationNo, "", pid, balance, winAmount.Abs(), ctx.Time().UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Status = 0
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		resp.Status = 2
		resp.Message = "Failed"
		fmt.Println("tpg req TpgPayout TransactionSettleExec error ", err)
		return resp
	}

	netAmount := winAmount.Sub(betAmount)
	gamename := tpgGameNameMap[gameid]
	gtype := ""
	switch gameType {
	case 1, 6:
		gtype = modules.GameTypeSlot
	case 3:
		gtype = modules.GameTypeTable
	case 10:
		gtype = modules.GameTypeFish
	}
	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		PlatformBillNo: transferId,
		PlatformId:     pid,
		PlatformName:   "tpg",
		PlayerName:     userName,
		Uid:            mb.Uid,
		Prefix:         utils.Prefix,
		Username:       mb.Username,
		Phone:          mb.Phone,
		ParentUid:      mb.ParentUid,
		ParentName:     mb.ParentName,
		GameClass:      gtype,
		GameName:       gamename,
		GameCode:       gameid,
		RoundId:        transferId,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		NetAmount:      netAmount.String(),
		BetTime:        ts.UnixMilli(),
		State:          1,
		Tester:         mb.Tester,
		SettleTime:     ts.UnixMilli(),
		Detail:         "[]",
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		ShopId:         uint64(mb.Sid),
		Domain:         domain,
		Node:           utils.GetOrderGameNode("tpg", mb.Uid, gameid),
	}

	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	resp.Status = 0
	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

func TpgRollback(ctx *fasthttp.RequestCtx) TpgResponse {
	resp := TpgResponse{
		Status: 999,
	}

	userName := string(ctx.PostArgs().Peek("username"))
	transferId := string(ctx.PostArgs().Peek("transactionId"))
	gameType := ctx.PostArgs().GetUintOrZero("gameType")
	gameTheme := ctx.PostArgs().GetUintOrZero("gameTheme")
	gameid := fmt.Sprintf("%d_%d", gameType, gameTheme)
	//operationNo := string(ctx.PostArgs().Peek("requestId"))

	playerName := utils.ParsePlayerId(userName)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		resp.Status = 1
		resp.Message = "Invalid username."
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}
	cashTypes := []int{
		modules.TransactionBet,
		modules.TransactionPayout,
	}
	trans, err := utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	if errors.Is(err, sql.ErrNoRows) {
		resp.Status = 0
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}

	if len(trans) == 0 {
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	settleAmount := decimal.Zero
	betAmount, _ := decimal.NewFromString(trans[0].Amount)
	pid := trans[0].PlatformId
	if len(trans) == 2 {
		settleAmount, _ = decimal.NewFromString(trans[1].Amount)
	}

	winAmount := betAmount.Sub(settleAmount)
	_, err = utils.TransactionMapFindOne(modules.TransactionSettledBetCancel, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	if err == nil {
		resp.Status = 0
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}

	ts := utils.UTCUnixMilli(ctx)
	curGame, _ := utils.CacheGameFindOne("tpg", gameid)
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      winAmount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "tpg",
		CashType:    modules.TransactionSettledBetCancel,
	}
	err = utils.TransactionSettleCancel(mb, transArg)
	//err = utils.TransactionSlotBetNSettleCancelExecWithMap(mb, transferId, "", pid, cashType, balance, winAmount, ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Status = 0
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(transferId, 0),
		"bill_no":          transferId,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts,
	}

	bytes, _ := helper.JsonMarshal(record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	resp.Status = 0
	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

func TpgDeductAndPayout(ctx *fasthttp.RequestCtx) TpgResponse {
	resp := TpgResponse{
		Status: 999,
	}

	userName := string(ctx.PostArgs().Peek("username"))
	transferId := string(ctx.PostArgs().Peek("transactionId"))
	gameType := ctx.PostArgs().GetUintOrZero("gameType")
	gameTheme := ctx.PostArgs().GetUintOrZero("gameTheme")
	//operationNo := string(ctx.PostArgs().Peek("requestId"))
	fdeductAmount := ctx.PostArgs().GetUfloatOrZero("deductAmount")
	fpayoutAmount := ctx.PostArgs().GetUfloatOrZero("payoutAmount")
	fValidBetAmount := ctx.PostArgs().GetUfloatOrZero("ValidBetAmount")
	DeductDate := string(ctx.PostArgs().Peek("DeductDate"))
	PayoutDate := string(ctx.PostArgs().Peek("PayoutDate"))

	playerName := utils.ParsePlayerId(userName)
	mb, err := utils.MemberFindOne(playerName)
	if err != nil || mb.State != 0 {
		resp.Status = 1
		resp.Message = "Invalid username."
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	betAmount := decimal.NewFromFloat(fdeductAmount)
	if balance.LessThan(betAmount.Abs()) {
		resp.Status = 3
		resp.Message = "Insufficient funds"
		return resp
	}

	gameid := fmt.Sprintf("%d_%d", gameType, gameTheme)
	gamename := tpgGameNameMap[gameid]
	pid := tpgGamePIds[gameid]
	gtype := ""
	switch gameType {
	case 1, 6:
		gtype = modules.GameTypeSlot
	case 3:
		gtype = modules.GameTypeTable
	case 10:
		gtype = modules.GameTypeFish
	}

	cashTypes := []int{
		modules.TransactionBet,
		modules.TransactionPayout,
	}
	trans, err := utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	if len(trans) > 0 {
		resp.Status = 0
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}

	validBetAmount := decimal.NewFromFloat(fValidBetAmount)
	winAmount := decimal.NewFromFloat(fpayoutAmount)
	netAmount := winAmount.Sub(betAmount)
	ts, err := time.ParseInLocation(time.DateTime, DeductDate, tpgLoc)
	if err != nil {
		ctx.Logger().Printf("TpgDeductAndPayout.DeductDate.time.ParseInLocation=%v", err)
		return resp
	}
	PayoutDateTs, err := time.ParseInLocation(time.DateTime, PayoutDate, tpgLoc)
	if err != nil {
		ctx.Logger().Printf("TpgDeductAndPayout.PayoutDateTs.time.ParseInLocation=%v", err)
		return resp
	}

	curGame, _ := utils.CacheGameFindOne("tpg", gameid)
	transArg := utils.TransactionBetAndPayoutArg{
		BillNo:      transferId,
		OperationNo: "",
		PlatformID:  pid,
		BetAmount:   betAmount.Abs(),
		PriceAmount: winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "tpg",
	}
	err = utils.TransactionBetAndPayout(mb, transArg)
	//err = utils.TransactionSlotBetNSettleExecWithMap(mb,
	//transferId, "", pid, balance, betAmount.Abs(), winAmount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Status = 0
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}

		resp.Status = 2
		resp.Message = "Failed"
		fmt.Println("tpg req deductAndpayout TransactionSlotBetNSettleExec error ", err)
		return resp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		PlatformBillNo: transferId,
		PlatformId:     pid,
		PlatformName:   "tpg",
		PlayerName:     userName,
		Detail:         "[]",
		GameName:       gamename,
		GameCode:       gameid,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      gtype,
		BetAmount:      betAmount.String(),
		ValidBetAmount: validBetAmount.String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		SettleTime:     PayoutDateTs.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("tpg", mb.Uid, gameid),
	}

	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = 2
		resp.Message = "Failed"
		return resp
	}

	resp.Status = 0
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}
