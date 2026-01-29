package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"net/url"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fastjson"
)

var (
	ybLanguage = map[string]string{
		"zh_CN": "zh", //简体中文
		"en_US": "en", //英语
		"vi_VN": "vi", //越南语
		"pt_BR": "pt", //葡萄牙语
		"th_TH": "th", //泰语
		"ko_KR": "ko", //韩语
		"hi_IN": "",   //印地语
		"in_ID": "",   //印尼语
	}
	ybLoc = time.FixedZone("GMT", -4*3600)
)

type single_yellowbat_t struct{}

func (single_yellowbat_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_yellowbat_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_yellowbat_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "yellowbat", gameCode)
	gType, ok := ybGameTypes[gameCode]
	if !ok {
		return "", errors.New("yb platform login error")
	}
	language := args["lang"]
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])
	req := map[string]interface{}{
		"action": 21,
		"ts":     time.Now().In(ybLoc).UnixMilli(),
		"parent": config.YELLOWBAT.Agent,
		"uid":    playerID,
		"gType":  gType,
		"mType":  gameCode,
		"lang":   ybLanguage[language],
	}
	jsonStr, _ := helper.JsonMarshal(req)
	x, err := utils.AesZeroPaddingCBCEncrypt(jsonStr, []byte(config.YELLOWBAT.Key), []byte(config.YELLOWBAT.Iv))
	if err != nil {
		fmt.Println(err)
		return "", errors.New("login error")
	}
	requestBody := url.QueryEscape(fmt.Sprintf("dc=%s&x=%s", config.YELLOWBAT.Dc, x))
	requestURI := fmt.Sprintf("%s/apiRequest.do?dc=%s&x=%s", config.YELLOWBAT.API, config.YELLOWBAT.Dc, x)
	headers := map[string]string{
		"Content-Type":  "application/x-www-form-urlencoded",
		"cache-control": "no-cache",
	}
	statusCode, body, err := utils.HttpPostWithPushLog([]byte(requestBody), args["username"], "YELLOWBET", requestURI, headers)
	ctx.Logger().Printf("yellowbat.Launch.curNode=%d, requestURI=%v, body=%v, statusCode=%v, res=%v, err=%v \n",
		curNode, requestURI, string(jsonStr), statusCode, strings.ReplaceAll(strings.ReplaceAll(string(body), "\n", " "), "\r", ";"), err)
	if err != nil {
		return "", err
	}
	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("rsp.statusCode=%v,body=%v", statusCode, strings.ReplaceAll(strings.ReplaceAll(string(body), "\n", " "), "\r", ";"))
	}
	rsp := YBLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return "", err
	}

	if rsp.Status != "0000" || rsp.Path == "" {
		return "", fmt.Errorf("rsp.body=%v", strings.ReplaceAll(strings.ReplaceAll(string(body), "\n", " "), "\r", ";"))
	}
	return rsp.Path, nil
}

func yellowUnpack(ctx *fasthttp.RequestCtx, x []byte) (*fastjson.Value, []byte, error) {

	var p fastjson.Parser
	body, err := utils.AesZeroPaddingCBCDecrypt(x, []byte(utils.SubPlatConfig.YELLOWBAT.Key), []byte(utils.SubPlatConfig.YELLOWBAT.Iv))
	if err != nil {
		fmt.Println("YellowAesCBCDecrypt.SubPlat.ERR", err)
	} else {
		s := strings.Trim(string(body), "\x00")
		v, err := p.ParseBytes([]byte(s))
		if err != nil {
			fmt.Println("yellowUnpackParseBytes.SubPlat.ERR", err)
			return yellowUnpackWithMainPlat(ctx, x)
		}
		act := v.GetInt("action")
		if act == 0 {
			fmt.Println("yellowUnpackGetSubPlatActionFailed")
			return yellowUnpackWithMainPlat(ctx, x)
		}

		return v, []byte(s), nil
	}

	return yellowUnpackWithMainPlat(ctx, x)
}

func yellowUnpackWithMainPlat(ctx *fasthttp.RequestCtx, x []byte) (*fastjson.Value, []byte, error) {

	var p fastjson.Parser
	body, err := utils.AesZeroPaddingCBCDecrypt(x, []byte(utils.PlatConfig.YELLOWBAT.Key), []byte(utils.PlatConfig.YELLOWBAT.Iv))
	if err != nil {
		fmt.Println("YellowAesCBCDecrypt.Plat.ERR ", err)
		return nil, nil, err
	}

	s := strings.Trim(string(body), "\x00")
	v, err := p.ParseBytes([]byte(s))
	if err != nil {
		fmt.Println("yellowUnpackParseBytes.Plat.ERR", err)
		return nil, nil, err
	}

	return v, []byte(s), nil
}

func Yellowbat(ctx *fasthttp.RequestCtx) YBResponse {

	rsp := YBResponse{}
	x := ctx.PostArgs().Peek("x")
	v, body, err := yellowUnpack(ctx, x)
	if err != nil {
		fmt.Println("yellow body :", string(body))
		rsp.Status = "9006"
		rsp.ErrText = "Failed to extract the SAML parameters from the encrypted data."
		return rsp
	}
	ctx.Logger().Printf("Yellowbat.body=%v\n", string(body))
	action := v.GetInt("action")
	switch action {
	case 3: //投注
		return ybBet(ctx, body)
	case 4: //取消投注
		return ybCancelBet(ctx, body)
	case 6: //查询余额
		return ybGetBalance(ctx, body)
	case 8: //结算
		return ybSettle(ctx, body)
	case 9: //投付
		return ybBetNSettle(ctx, body)
	default:
	}
	rsp.Status = "9007"
	rsp.ErrText = "Unknown action."
	return rsp
}

func ybGetBalance(ctx *fasthttp.RequestCtx, body []byte) YBResponse {
	rsp := YBResponse{
		Status: "0000",
	}
	req := YBBalance{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	venueUid := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(venueUid)
	if err != nil || mb.State != 0 {
		rsp.Status = "7603"
		rsp.ErrText = "Invalid username."
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}
	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}
	rsp.Balance, _ = balance.Truncate(3).Float64()
	rsp.Status = "0000"
	return rsp
}

func ybBet(ctx *fasthttp.RequestCtx, body []byte) YBResponse {
	rsp := YBResponse{
		Status: "0000",
	}
	req := YBBet{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	venueUid := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(venueUid)
	if err != nil || mb.State != 0 {
		rsp.Status = "7603"
		rsp.ErrText = "Invalid username."
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	amount := decimal.NewFromFloat(req.Bet)
	// 输赢金额加余额是否大于0
	if balance.LessThan(amount.Abs()) {
		rsp.Status = "6006"
		rsp.ErrText = "Your Cash Balance not enough."
		return rsp
	}

	round := fmt.Sprintf("%d", req.TransferId)
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, round, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	if err == nil {
		rsp.Balance, _ = balance.Truncate(3).Float64()
		return rsp
	}

	pid := ""
	gtype := ""
	switch req.GType {
	case 1:
		pid = modules.YellowbatSlot
		gtype = modules.GameTypeSlot
	case 2:
		pid = modules.YellowbatFish
		gtype = modules.GameTypeFish
	case 3:
		pid = modules.YellowbatBingo
		gtype = modules.GameTypeLottery
	case 4:
		pid = modules.YellowbatPoker
		gtype = modules.GameTypeTable
	}

	ts := ctx.Time()
	mType := fmt.Sprintf("%d", req.MType)
	gameSeqNo := fmt.Sprintf("%d", req.GameSeqNo)
	transferId := fmt.Sprintf("%d", req.TransferId)
	curGame, _ := utils.CacheGameFindOne("yellowbat", mType)
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: gameSeqNo,
		PlatformID:  pid,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "yellowbat",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb,
	//	transferId, gameSeqNo, "", pid, balance, amount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR yb %s %v", transferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			return rsp
		}

		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		PlatformBillNo: gameSeqNo,
		PlatformId:     pid,
		PlatformName:   "yellowbat",
		PlayerName:     req.Uid,
		Detail:         "[]",
		GameName:       ybGNames[mType],
		GameCode:       mType,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      gtype,
		BetAmount:      amount.Abs().String(),
		ValidBetAmount: "0",
		NetAmount:      "0",
		Tester:         mb.Tester,
		State:          0,
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("yellowbat", mb.Uid, mType),
	}

	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 实时返水
	//utils.RealtimeRebate(gm)
	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	rsp.Balance, _ = balance.Truncate(3).Float64()
	return rsp
}

func ybCancelBet(ctx *fasthttp.RequestCtx, body []byte) YBResponse {
	rsp := YBResponse{
		Status: "0000",
	}
	req := YBCancelBet{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	venueUid := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(venueUid)
	if err != nil || mb.State != 0 {
		rsp.Status = "7603"
		rsp.ErrText = "Invalid username."
		return rsp
	}
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}
	transferId := fmt.Sprintf("%d", req.TransferId)
	//是否已经取消
	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		fmt.Println("ybCancelBet.CancelBetTransactionFindOne", transferId, err.Error())
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}
	if err == nil {
		rsp.Balance, _ = balance.Truncate(3).Float64()
		return rsp
	}
	// 查找要取消注单的投注账变
	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		fmt.Println("ybCancelBet.BetTransactionFindOne.ERR", transferId, err.Error())
		return rsp
	}

	amount, _ := decimal.NewFromString(trans.Amount)
	gType := ybGameTypes[fmt.Sprintf("%d", req.MType)]
	pid := ""
	switch gType {
	case "1":
		pid = modules.YellowbatSlot
	case "2":
		pid = modules.YellowbatFish
	case "3":
		pid = modules.YellowbatBingo
	case "4":
		pid = modules.YellowbatPoker
	}

	//取消投注
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("yellowbat", fmt.Sprintf("%d", req.MType))
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "yellowbat",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb,
	//	transferId, "", pid, balance, amount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR yb %s %v", transferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			return rsp
		}
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(transferId, 0),
		"bill_no":          transferId,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
		"settle_time":      ts.UnixMilli(),
		"created_at":       ts.UnixMilli(),
		"prefix":           utils.Prefix,
	}
	bytes, _ := helper.JsonMarshal(record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}
	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Balance, _ = balance.Truncate(3).Float64()
	return rsp
}

func ybSettle(ctx *fasthttp.RequestCtx, body []byte) YBResponse {
	rsp := YBResponse{
		Status: "0000",
	}
	req := YBSettle{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	venueUid := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(venueUid)
	if err != nil || mb.State != 0 {
		rsp.Status = "7603"
		rsp.ErrText = "Invalid username."
		return rsp
	}
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	transferId := fmt.Sprintf("%d", req.TransferId)
	gameSeqNo := fmt.Sprintf("%d", req.GameSeqNo)
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}
	if err == nil {
		rsp.Balance, _ = balance.Truncate(3).Float64()
		return rsp
	}

	pid := ""
	//gtype := ""
	switch req.GType {
	case 1:
		pid = modules.YellowbatSlot
		//gtype = modules.GameTypeSlot
	case 2:
		pid = modules.YellowbatFish
		//gtype = modules.GameTypeFish
	case 3:
		pid = modules.YellowbatBingo
		//gtype = modules.GameTypeLottery
	case 4:
		pid = modules.YellowbatPoker
		//gtype = modules.GameTypeTable
	}

	ts := ctx.Time()
	betAmount := decimal.NewFromFloat(req.Bet)
	netAmount := decimal.NewFromFloat(req.NetWin)
	winAmount := decimal.NewFromFloat(req.Win)

	curGame, _ := utils.CacheGameFindOne("yellowbat", fmt.Sprintf("%d", req.MType))
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: gameSeqNo,
		PlatformID:  pid,
		Amount:      winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "yellowbat",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, transferId, gameSeqNo, "", pid, balance, winAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR yb %s %v", transferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			return rsp
		}
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	//for k, v := range refTransferIds {
	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(transferId, 0),
		"bill_no":          transferId,
		"state":            1,
		"bet_amount":       betAmount.Abs().String(),
		"valid_bet_amount": betAmount.Abs().String(),
		"net_amount":       netAmount.String(),
		"rebate_amount":    "0",
		"settle_time":      ts.UnixMilli(),
		"updated_at":       ts.UnixMilli(),
		"created_at":       ts.UnixMilli(),
		"prefix":           utils.Prefix,
	}
	//if k == 0 {
	//	record["valid_bet_amount"] = wValidBetAmount.String()
	//	record["net_amount"] = wNetAmount.String()
	//	record["g_valid_bet_amount"] = validBetAmount.String()
	//	record["g_net_amount"] = netAmount.String()
	//}
	bytes, _ := helper.JsonMarshal(record)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Balance, _ = balance.Truncate(3).Float64()
	return rsp
}

func ybBetNSettle(ctx *fasthttp.RequestCtx, body []byte) YBResponse {

	rsp := YBResponse{
		Status: "0000",
	}
	req := YBBetNSettle{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	betAmount := decimal.NewFromFloat(req.TotalBet)
	winAmount := decimal.NewFromFloat(req.TotalWin)
	netAmount := decimal.NewFromFloat(req.NetWin)
	mType := fmt.Sprintf("%d", req.MType)
	transferId := fmt.Sprintf("%d", req.TransferId)
	gameSeqNo := fmt.Sprintf("%d", req.GameSeqNo)
	playerId := req.Uid
	pid := ""
	gameType := ""

	switch req.GType {
	case 1:
		pid = modules.YellowbatSlot
		gameType = modules.GameTypeSlot
	case 2:
		pid = modules.YellowbatFish
		gameType = modules.GameTypeFish
	case 3:
		pid = modules.YellowbatBingo
		gameType = modules.GameTypeLottery
	case 4:
		pid = modules.YellowbatPoker
		gameType = modules.GameTypeTable
	default:
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	venueUid := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(venueUid)
	if err != nil || mb.State != 0 {
		rsp.Status = "7603"
		rsp.ErrText = "Invalid username."
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	if balance.LessThan(betAmount.Abs()) {
		rsp.Status = "6006"
		rsp.ErrText = "Your Cash Balance not enough."
		return rsp
	}
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, transferId, gameSeqNo, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	if err == nil {
		rsp.Balance, _ = balance.Truncate(3).Float64()
		rsp.Status = "0000"
		return rsp
	}

	//投注
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("yellowbat", mType)
	transArg := utils.TransactionBetAndPayoutArg{
		BillNo:      transferId,
		OperationNo: gameSeqNo,
		PlatformID:  pid,
		BetAmount:   betAmount.Abs(),
		PriceAmount: winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "yellowbat",
	}
	err = utils.TransactionBetAndPayout(mb, transArg)
	//err = utils.TransactionSlotBetNSettleExecWithMap(mb, transferId, gameSeqNo, pid, balance, betAmount.Abs(), winAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR yb %s %v", transferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			rsp.Status = "0000"
			return rsp
		}

		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		PlatformBillNo: gameSeqNo,
		PlatformId:     pid,
		PlatformName:   "yellowbat",
		PlayerName:     playerId,
		Detail:         "[]",
		GameName:       ybGNames[mType],
		GameCode:       mType,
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
		Node:           utils.GetOrderGameNode("yellowbat", mb.Uid, mType),
	}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}
	// 实时返水
	gr := modules.GameRebate{
		Uid:            gm.Uid,            // 用户ID
		BillNo:         gm.BillNo,         // 平台唯一注单流水号
		BetTime:        gm.BetTime,        // 投注时间
		PlatformId:     gm.PlatformId,     // 接口平台 如 AG MG
		Username:       gm.Username,       // 玩家账号
		GameClass:      gm.GameClass,      // 游戏类型
		GameCode:       gm.GameCode,       // 第三方游戏名称编码
		ValidBetAmount: gm.ValidBetAmount, // 有效投注额度
		State:          gm.State,          // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
		SettleTime:     gm.SettleTime,     // 结算时间
		Prefix:         gm.Prefix,         // 前缀
	}
	utils.RealtimeRebate(gr)

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Balance, _ = balance.Truncate(3).Float64()
	rsp.Status = "0000"
	return rsp
}
