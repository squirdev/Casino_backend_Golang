package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"

	"github.com/levi380/contrib/helper"

	"game/utils"
	"net/url"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fastjson"
)

var (
	jdbLanguage = map[string]string{
		"zh_CN": "cn",
		"en_US": "en",
		"vi_VN": "vn",
		"pt_BR": "pt",
		"th_TH": "th",
		"hi_IN": "en",
		"ko_KR": "kor", //韩语
		"in_ID": "id",  //印尼语
	}
	jdbLoc = time.FixedZone("GMT", -4*3600)
)

type single_jdb_t struct{}

// 试玩游戏启动
func (single_jdb_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_jdb_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_jdb_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "jdb", gameCode)
	gType, ok := gTypes[gameCode]
	if !ok {
		return "", errors.New("platform login error")
	}

	language := args["lang"]
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])
	req := map[string]interface{}{
		"action":  21,
		"ts":      time.Now().In(jdbLoc).UnixMilli(),
		"parent":  config.JDB.Agent,
		"uid":     playerID,
		"balance": 0,
		"gType":   gType,
		"mType":   gameCode,
		"lang":    jdbLanguage[language],
	}
	jsonStr, _ := helper.JsonMarshal(req)
	x, err := utils.AesZeroPaddingCBCEncrypt(jsonStr, []byte(config.JDB.Key), []byte(config.JDB.Iv))
	if err != nil {
		fmt.Println(err)
		return "", errors.New("platform login error")
	}

	requestBody := url.QueryEscape(fmt.Sprintf("dc=%s&x=%s", config.JDB.Dc, x))
	requestURI := fmt.Sprintf("%s/apiRequest.do?dc=%s&x=%s", config.JDB.API, config.JDB.Dc, x)
	headers := map[string]string{
		"Content-Type":  "application/x-www-form-urlencoded",
		"cache-control": "no-cache",
	}

	statusCode, body, err := utils.HttpPostWithPushLog([]byte(requestBody), args["username"], "JDB", requestURI, headers)
	ctx.Logger().Printf("jdbGetLaunchURLHTML.curNode=%d, requestURI=%v, requestBody=%s, statusCode=%v, res=%v, err=%v\n",
		curNode, requestURI, string(jsonStr), statusCode, string(body), err)
	if err != nil {
		return "", errors.New("platform login error")
	}

	if statusCode != fasthttp.StatusOK {
		return "", errors.New("platform login error")
	}

	rsp := spribeRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return "", err
	}

	if rsp.Status == "0000" {
		return rsp.Path, nil
	}

	return "", errors.New("platform login error")
}

func jdbUnpack(ctx *fasthttp.RequestCtx, x []byte) (*fastjson.Value, []byte, error) {

	var p fastjson.Parser
	body, err := utils.AesZeroPaddingCBCDecrypt(x, []byte(utils.SubPlatConfig.JDB.Key), []byte(utils.SubPlatConfig.JDB.Iv))
	if err != nil {
		fmt.Println("JDBUnpack.AesCBCDecrypt.SubPlat.ERR", err)
	} else {
		s := strings.Trim(string(body), "\x00")
		ctx.Logger().Printf("JDBUnpack.SubPlatRes=%s", string(body))
		v, err := p.ParseBytes([]byte(s))
		if err != nil {
			return jdbUnpackWithMainPlatform(ctx, x)
		}

		act := v.GetInt("action")
		if act == 0 {
			return jdbUnpackWithMainPlatform(ctx, x)
		}
		return v, []byte(s), nil
	}

	return jdbUnpackWithMainPlatform(ctx, x)
}

func jdbUnpackWithMainPlatform(ctx *fasthttp.RequestCtx, x []byte) (*fastjson.Value, []byte, error) {

	var p fastjson.Parser
	body, err := utils.AesZeroPaddingCBCDecrypt(x, []byte(utils.PlatConfig.JDB.Key), []byte(utils.PlatConfig.JDB.Iv))
	if err != nil {
		fmt.Println("JDBMainPlatformAesCBCDecrypt ", err)
		return nil, nil, err
	}

	s := strings.Trim(string(body), "\x00")
	ctx.Logger().Printf("jdbMainPlatformUnpack=%v", string(body))
	v, err := p.ParseBytes([]byte(s))
	if err != nil {
		fmt.Println("jdbMainPlatformUnpackParseBytes ", err)
		return nil, nil, err
	}

	return v, []byte(s), nil
}

/*
{"uid":"w88test2241","currency":"VN","ts":1658145132206,"action":6}
{"jackpotWin":0.0,"jackpotContribute":-1.5E-4,"hasFreeGame":0,"hasGamble":0,"action":8,"transferId":938034,"gameSeqNo":5250205891353,"uid":"w88test2241","gType":0,"mType":14063,"reportDate":"18-07-2022","gameDate":"18-07-2022 07:51:05","bet":-0.03,"win":0.04,"netWin":0.01,"currency":"VN","denom":0.01,"lastModifyTime":"18-07-2022 07:51:05","ipAddress":"49.157.15.129","clientType":"WEB","systemTakeWin":0,"ts":1658145065118}
*/

func Jdb(ctx *fasthttp.RequestCtx) JDBResponse {

	rsp := JDBResponse{}
	x := ctx.PostArgs().Peek("x")
	v, body, err := jdbUnpack(ctx, x)
	if err != nil {
		rsp.Status = "9006"
		rsp.ErrText = "Failed to extract the SAML parameters from the encrypted data."
		ctx.Logger().Printf("jdbUnpack.ERR %v %s", err, string(body))
		return rsp
	}

	ctx.Logger().Printf("Jdb.Req %s", string(body))
	action := v.GetInt("action")
	switch action {
	case 6: //查询余额
		return jdbGetBalance(ctx, body)
	case 4: //取消投付
		return jdbCancelBetNSettle(ctx, body)
	case 8: //投付
		gType := v.GetInt("gType")
		return jdbBetNSettle(ctx, body, gType)
	case 9: //投注
		return jdbBet(ctx, body)
	case 10: //结算
		gType := v.GetInt("gType")
		return jdbSettle(ctx, body, gType)
	case 11: //取消投注
		return jdbCancelBet(ctx, body)
	default:
	}

	rsp.Status = "9007"
	rsp.ErrText = "Unknown action."
	return rsp
}

/*
{"action":6,"ts":1447452951820,"uid":"testpl01","currency":"RB"}
*/
// jdbGetBalance 获取余额
func jdbGetBalance(ctx *fasthttp.RequestCtx, body []byte) JDBResponse {

	rsp := JDBResponse{
		Status: "0000",
	}
	req := JDBBalance{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	playerId := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(playerId)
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

/*
{"action":9,"ts":1664358643847,"transferId":251916,"uid":"testpl","currency":"RM","amount":5000,"gameRoundSeqNo":1975826710,"mType":18024}
*/
/*
{"action":9,"ts":1700152179470,"transferId":1532275,"uid":"lb810449741744","currency":"BR","amount":0.5,"gameRoundSeqNo":"203859","mType":22003}
*/
//jdbBet 投注
func jdbBet(ctx *fasthttp.RequestCtx, body []byte) JDBResponse {

	rsp := JDBResponse{
		Status: "0000",
	}
	req := JDBBet{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	playerId := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(playerId)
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

	amount := decimal.NewFromFloat(req.Amount)
	// 输赢金额加余额是否大于0
	if balance.LessThan(amount.Abs()) {
		rsp.Status = "6006"
		rsp.ErrText = "Your Cash Balance not enough."
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, fmt.Sprintf("%d", req.TransferId), "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	if err == nil {
		rsp.Balance, _ = balance.Truncate(3).Float64()
		return rsp
	}

	ts := time.UnixMilli(req.Ts)
	transferId := fmt.Sprintf("%d", req.TransferId)
	gameCode := fmt.Sprintf("%d", req.MType)
	curGame, _ := utils.CacheGameFindOne("jdb", gameCode)
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: req.GameRoundSeqNo,
		PlatformID:  modules.JDBSpribe,
		Amount:      amount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "jdb",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, transferId, req.GameRoundSeqNo, "",
	//	modules.JDBSpribe, balance, amount, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR jdb %s %v", transferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			return rsp
		}

		ctx.Logger().Printf("jdbBet.TransExec.ERR %s", transferId)
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	//mType := fmt.Sprintf("%d", req.MType)
	//
	//domain, _ := utils.GetLoginDomain(mb.Uid)
	//gm := modules.GameRecord{
	//	BillNoHash:     utils.Xxhash(transferId, 0),
	//	BillNo:         transferId,
	//	PlatformBillNo: req.GameRoundSeqNo,
	//	PlatformId:     modules.JDBSpribe,
	//	PlatformName:   "jdb",
	//	PlayerName:     req.Uid,
	//	Detail:         "[]",
	//	GameName:       JDBGmap[mType],
	//	GameCode:       mType,
	//	ParentName:     mb.ParentName,
	//	ParentUid:      mb.ParentUid,
	//	Uid:            mb.Uid,
	//	Username:       mb.Username,
	//	Phone:          mb.Phone,
	//	Prefix:         utils.Prefix,
	//	CreatedAt:      ts.UnixMilli(),
	//	UpdatedAt:      ts.UnixMilli(),
	//	GameClass:      modules.GameTypeSlot,
	//	BetAmount:      amount.String(),
	//	ValidBetAmount: "0",
	//	NetAmount:      "0",
	//	Tester:         mb.Tester,
	//	State:          0,
	//	BetTime:        ts.UnixMilli(),
	//	Domain:         domain,
	//	ShopId:         uint64(mb.Sid),
	//}
	//// 写入到数据库中
	//bytes, _ := helper.JsonMarshal(gm)
	////err = utils.RocketPublish("game_record", bytes)
	//_, err = utils.StreamXAdd("game_record", bytes)
	//if err != nil {
	//	fmt.Println("RocketPublish", err)
	//}

	// 实时返水
	//utils.RealtimeRebate(gm)

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	utils.SetBetGameCodeCache("jdb", transferId, gameCode, time.Hour)
	rsp.Balance, _ = balance.Truncate(3).Float64()
	return rsp
}

/*
{"action":10,"ts":1664521584150,"transferId":251917,"uid":"testpl","currency":"RM","amount":5285,"refTransferIds":[252925],"gameRoundSeqNo":2050123475,"gameSeqNo":5250227089174,"gType":18,"mType":18024,"reportDate":"30-09-2022","gameDate":"30-09-2022 15:06:23","lastModifyTime":"30-09-2022 15:06:23","win":300,"bet":300,"validBet":285,"netWin":285,"tax":15,"sessionNo":"6bab11891b3634afb6a2e6d8a9821f98646387a5"}
*/
//jdbSettle 结算
func jdbSettle(ctx *fasthttp.RequestCtx, body []byte, gType int) JDBResponse {

	rsp := JDBResponse{
		Status: "0000",
	}
	req := JDBSettle{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	playerId := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(playerId)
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

	if len(req.RefTransferIds) != 1 {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	transferId := fmt.Sprintf("%d", req.RefTransferIds[0])
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, transferId, req.GameRoundSeqNo, "", 3)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	if err == nil {
		rsp.Balance, _ = balance.Truncate(3).Float64()
		return rsp
	}

	amount := decimal.NewFromFloat(req.Amount)
	betAmount := decimal.NewFromFloat(req.Bet)
	winAmount := decimal.NewFromFloat(req.Win)
	netAmount := decimal.NewFromFloat(req.NetWin)
	validBetAmount := decimal.NewFromFloat(req.ValidBet)
	gameRoundSeqNo := req.GameRoundSeqNo
	mType := fmt.Sprintf("%d", req.MType)
	ts := time.UnixMilli(req.Ts)

	curGame, _ := utils.CacheGameFindOne("jdb", mType)
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: gameRoundSeqNo,
		PlatformID:  modules.JDBSpribe,
		Amount:      amount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     3,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "jdb",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, transferId, gameRoundSeqNo, "", modules.JDBSpribe,
	//	balance, amount, ts.UnixMilli(), 3)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR jdb %s %v", transferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			return rsp
		}
		ctx.Logger().Printf("jdbSettle.TransExec.ERR %s", transferId)
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		RoundId:        req.GameRoundSeqNo,
		PlatformBillNo: req.GameRoundSeqNo,
		PlatformId:     modules.JDBSpribe,
		PlatformName:   "jdb",
		PlayerName:     req.Uid,
		Detail:         "[]",
		GameName:       JDBGmap[mType],
		GameCode:       mType,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      modules.GameTypeSlot,
		BetAmount:      betAmount.String(),
		ValidBetAmount: validBetAmount.String(),
		PayoutAmount:   winAmount.String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		SettleTime:     ts.UnixMilli(),
		Node:           utils.GetOrderGameNode("jdb", mb.Uid, mType),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                  // 用户ID
	//	BillNo:         transferId,              // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),          // 投注时间
	//	PlatformId:     modules.JDBSpribe,       // 接口平台 如 AG MG
	//	Username:       mb.Username,             // 玩家账号
	//	GameClass:      modules.GameTypeSlot,    // 游戏类型
	//	GameCode:       strconv.Itoa(req.MType), // 第三方游戏名称编码
	//	ValidBetAmount: validBetAmount.String(), // 有效投注额度
	//	State:          1,                       // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),          // 结算时间
	//	Prefix:         utils.Prefix,            // 前缀
	//}
	//utils.RealtimeRebate(gr)
	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Balance, _ = balance.Truncate(3).Float64()
	return rsp
}

/*
{"action":11,"ts":1664522589182,"transferId":251919,"uid":"testpl","currency":"RM","amount":5000,"refTransferIds":[251916],"gameRoundSeqNo":1975826710}
*/
//jdbCancelBet 取消投注
func jdbCancelBet(ctx *fasthttp.RequestCtx, body []byte) JDBResponse {

	rsp := JDBResponse{
		Status: "0000",
	}
	req := JDBCancelBet{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		ctx.Logger().Printf("jdbCancelBet.Unmarshal.ERR", err)
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	playerId := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(playerId)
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

	transferId := fmt.Sprintf("%d", req.RefTransferIds[0])
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, transferId, req.GameRoundSeqNo, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	if err == nil {
		rsp.Balance, _ = balance.Truncate(3).Float64()
		return rsp
	}

	amount := decimal.NewFromFloat(req.Amount)
	gameRoundSeqNo := req.GameRoundSeqNo
	var refTransferIds []string
	for _, v := range req.RefTransferIds {
		refTransferIds = append(refTransferIds, fmt.Sprintf("%d", v))
	}

	ts := time.UnixMilli(req.Ts)
	curGame, _ := utils.CacheGameFindOne("jdb", fmt.Sprintf("%d", req.MType))
	transArg := utils.TransactionArg{
		BillNo:      gameRoundSeqNo,
		OperationNo: "",
		PlatformID:  modules.JDBSpribe,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "jdb",
		CashType:    modules.TransactionBetCancel,
	}
	//取消投注
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionsCancelExecWithMap(mb, gameRoundSeqNo, modules.JDBSpribe,
	//	refTransferIds, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR jdb %s %v", transferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			return rsp
		}

		ctx.Logger().Printf("jdbCancelBet.TransExec.ERR %s", transferId)
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	for _, v := range refTransferIds {
		record := map[string]interface{}{
			"bill_no_hash":     utils.Xxhash(v, 0),
			"bill_no":          v,
			"state":            2,
			"valid_bet_amount": "0",
			"net_amount":       "0",
			"updated_at":       ts.UnixMilli(),
			"created_at":       ts.UnixMilli(),
			"prefix":           utils.Prefix,
		}
		bytes, _ := helper.JsonMarshal(record)
		//err = utils.RocketPublish("game_record", bytes)
		_, err = utils.StreamXAdd("game_record", bytes)
		if err != nil {
			fmt.Println("RocketPublish", err)
		}

		// 实时返水
		//utils.RealtimeRebate(gm)
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Balance, _ = balance.Truncate(3).Float64()
	return rsp
}

// 投付
func jdbBetNSettle(ctx *fasthttp.RequestCtx, body []byte, gType int) JDBResponse {

	rsp := JDBResponse{
		Status: "0000",
	}
	ts := ctx.Time()
	var (
		betAmount  decimal.Decimal
		winAmount  decimal.Decimal
		netAmount  decimal.Decimal
		mType      string
		transferId string
		gameSeqNo  string
		playerId   string
		pid        string
		//platformName string
		gameType  string
		ipAddress string
	)
	switch gType {
	case 0: //slot
		req := JDBBetNSettleSlot{}
		err := helper.JsonUnmarshal(body, &req)
		if err != nil {
			rsp.Status = "9999"
			rsp.ErrText = "Failed"
			return rsp
		}

		betAmount = decimal.NewFromFloat(req.Bet)
		winAmount = decimal.NewFromFloat(req.Win)
		netAmount = decimal.NewFromFloat(req.NetWin)
		mType = fmt.Sprintf("%d", req.MType)
		transferId = fmt.Sprintf("%d", req.TransferId)
		if req.HistoryId != "" {
			gameSeqNo = req.HistoryId
		} else {
			gameSeqNo = fmt.Sprintf("%d", req.GameSeqNo)
		}

		playerId = req.Uid
		//gameDate = req.GameDate
		//lastModifyTime = req.LastModifyTime
		ipAddress = req.IpAddress
		pid = modules.JDBSlot
		//platformName = "JDBSlot"
		gameType = modules.GameTypeSlot
		ts = time.UnixMilli(req.Ts)
	case 32: //slot
		req := JDBBetNSettleSlot{}
		err := helper.JsonUnmarshal(body, &req)
		if err != nil {
			rsp.Status = "9999"
			rsp.ErrText = "Failed"
			return rsp
		}

		betAmount = decimal.NewFromFloat(req.Bet)
		winAmount = decimal.NewFromFloat(req.Win)
		netAmount = decimal.NewFromFloat(req.NetWin)
		mType = fmt.Sprintf("%d", req.MType)
		transferId = fmt.Sprintf("%d", req.TransferId)
		if req.HistoryId != "" {
			gameSeqNo = req.HistoryId
		} else {
			gameSeqNo = fmt.Sprintf("%d", req.GameSeqNo)
		}

		playerId = req.Uid
		//gameDate = req.GameDate
		//lastModifyTime = req.LastModifyTime
		ipAddress = req.IpAddress
		pid = modules.FCSlot
		//platformName = "FCSlot"
		gameType = modules.GameTypeSlot
		ts = time.UnixMilli(req.Ts)
	case 7: //fish
		req := JDBBetNSettleFish{}
		err := helper.JsonUnmarshal(body, &req)
		if err != nil {
			rsp.Status = "9999"
			rsp.ErrText = "Failed"
			return rsp
		}

		betAmount = decimal.NewFromFloat(req.Bet)
		winAmount = decimal.NewFromFloat(req.Win)
		netAmount = decimal.NewFromFloat(req.NetWin)
		mType = fmt.Sprintf("%d", req.MType)
		transferId = fmt.Sprintf("%d", req.TransferId)
		if req.HistoryId != "" {
			gameSeqNo = req.HistoryId
		} else {
			gameSeqNo = fmt.Sprintf("%d", req.GameSeqNo)
		}
		playerId = req.Uid
		//gameDate = req.GameDate
		//lastModifyTime = req.LastModifyTime
		ipAddress = req.IpAddress
		pid = modules.JDBFish
		//platformName = "JDBFish"
		gameType = modules.GameTypeFish
		ts = time.UnixMilli(req.Ts)
	case 31: //fish
		req := JDBBetNSettleFish{}
		err := helper.JsonUnmarshal(body, &req)
		if err != nil {
			rsp.Status = "9999"
			rsp.ErrText = "Failed"
			return rsp
		}

		betAmount = decimal.NewFromFloat(req.Bet)
		winAmount = decimal.NewFromFloat(req.Win)
		netAmount = decimal.NewFromFloat(req.NetWin)
		mType = fmt.Sprintf("%d", req.MType)
		transferId = fmt.Sprintf("%d", req.TransferId)
		if req.HistoryId != "" {
			gameSeqNo = req.HistoryId
		} else {
			gameSeqNo = fmt.Sprintf("%d", req.GameSeqNo)
		}
		playerId = req.Uid
		//gameDate = req.GameDate
		//lastModifyTime = req.LastModifyTime
		ipAddress = req.IpAddress
		pid = modules.FCFish
		//platformName = "FCFish"
		gameType = modules.GameTypeFish
		ts = time.UnixMilli(req.Ts)
	case 9, 30: //arcade
		req := JDBBetNSettleArcade{}
		err := helper.JsonUnmarshal(body, &req)
		if err != nil {
			rsp.Status = "9999"
			rsp.ErrText = "Failed"
			return rsp
		}

		betAmount = decimal.NewFromFloat(req.Bet)
		winAmount = decimal.NewFromFloat(req.Win)
		netAmount = decimal.NewFromFloat(req.NetWin)
		mType = fmt.Sprintf("%d", req.MType)
		transferId = fmt.Sprintf("%d", req.TransferId)
		if req.HistoryId != "" {
			gameSeqNo = req.HistoryId
		} else {
			gameSeqNo = fmt.Sprintf("%d", req.GameSeqNo)
		}
		playerId = req.Uid
		//gameDate = req.GameDate
		//lastModifyTime = req.LastModifyTime
		ipAddress = req.IpAddress
		pid = modules.JDBSlot
		//platformName = "JDBSlot"
		gameType = modules.GameTypeSlot
		ts = time.UnixMilli(req.Ts)
	//case 12: //彩票
	//	req := JDBBetNSettleLottery{}
	//	err := helper.JsonUnmarshal(body, &req)
	//	if err != nil {
	//		rsp.Status = "9999"
	//		rsp.ErrText = "Failed"
	//		return rsp
	//	}
	//
	//	betAmount = decimal.NewFromFloat(req.Bet)
	//	winAmount = decimal.NewFromFloat(req.Win)
	//	netAmount = decimal.NewFromFloat(req.NetWin)
	//	mType = fmt.Sprintf("%d", req.MType)
	//	transferId = fmt.Sprintf("%d", req.TransferId)
	//	if req.HistoryId != "" {
	//		gameSeqNo = req.HistoryId
	//	} else {
	//		gameSeqNo = fmt.Sprintf("%d", req.GameSeqNo)
	//	}
	//	playerId = req.Uid
	//	//gameDate = req.GameDate
	//	//lastModifyTime = req.LastModifyTime
	//	ipAddress = req.IpAddress
	default:
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	//rowID := "jdb" + transferId
	_ = ipAddress

	curPlayerId := utils.ParsePlayerId(playerId)
	mb, err := utils.MemberFindOne(curPlayerId)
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

	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, transferId, gameSeqNo, "", 2)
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
	curGame, _ := utils.CacheGameFindOne("jdb", mType)
	transArg := utils.TransactionBetAndPayoutArg{
		BillNo:      transferId,
		OperationNo: gameSeqNo,
		PlatformID:  pid,
		BetAmount:   betAmount.Abs(),
		PriceAmount: winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "jdb",
	}
	err = utils.TransactionBetAndPayout(mb, transArg)
	//err = utils.TransactionSlotBetNSettleExecWithMap(mb,
	//	transferId, gameSeqNo, pid, balance, betAmount.Abs(), winAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR jdb %s %v", transferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			rsp.Status = "0000"
			return rsp
		}

		ctx.Logger().Printf("jdbBetNSettle.TransExec.ERR %s", transferId)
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
		//PlatformName:   platformName,
		PlatformName:   "jdb",
		PlayerName:     playerId,
		Detail:         "[]",
		GameName:       JDBGmap[mType],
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
		Node:           utils.GetOrderGameNode("jdb", mb.Uid, mType),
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

/*
{"action":4,"ts":1447452951820,"transferId":"123456789","uid":"testpl01"}
*/
//jdbCancelBetNSettle 取消投付
func jdbCancelBetNSettle(ctx *fasthttp.RequestCtx, body []byte) JDBResponse {

	rsp := JDBResponse{
		Status: "0000",
	}
	req := JDBCancelBetNSettle{}
	err := helper.JsonUnmarshal(body, &req)
	if err != nil {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	curPlayerId := utils.ParsePlayerId(req.Uid)
	mb, err := utils.MemberFindOne(curPlayerId)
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

	cashTypes := []int{
		modules.TransactionBet,
		modules.TransactionPayout,
	}
	trans, err := utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, req.TransferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	if len(trans) == 0 {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	settleAmount := decimal.Zero
	betAmount, _ := decimal.NewFromString(trans[0].Amount)
	pid := trans[0].PlatformId
	if len(trans) == 2 {
		settleAmount, _ = decimal.NewFromString(trans[1].Amount)
	}

	winAmount := betAmount.Sub(settleAmount)
	_, err = utils.TransactionMapFindOne(modules.TransactionSettledBetCancel, mb.Uid, req.TransferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	if err == nil {
		rsp.Balance, _ = balance.Truncate(3).Float64()
		return rsp
	}

	ts := time.UnixMilli(req.Ts)
	curGame := utils.GetGameByBillNo("jdb", req.TransferId)
	transArg := utils.TransactionArg{
		BillNo:      req.TransferId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "jdb",
		CashType:    modules.TransactionSettledBetCancel,
	}
	err = utils.TransactionSettleCancel(mb, transArg)
	//err = utils.TransactionSlotBetNSettleCancelExecWithMap(mb,
	//	req.TransferId, "", pid, cashType, balance, winAmount, ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR jdb %s %v", req.TransferId, err)
			rsp.Balance, _ = balance.Truncate(3).Float64()
			rsp.Status = "0000"
			return rsp
		}

		ctx.Logger().Printf("jdbCancelBetNSettle.TransExec.ERR %s", req.TransferId)
		rsp.Status = "9999"
		rsp.ErrText = "Failed"
		return rsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(req.TransferId, 0),
		"bill_no":          req.TransferId,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
		"created_at":       ts.UnixMilli(),
		"prefix":           utils.Prefix,
	}
	bytes, _ := helper.JsonMarshal(record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 实时返水
	//utils.RealtimeRebate(gm)

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Balance, _ = balance.Truncate(3).Float64()
	rsp.Status = "0000"
	return rsp
}
