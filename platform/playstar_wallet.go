package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/valyala/fasthttp/fasthttpproxy"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	playstarLanguage = map[string]string{
		"zh_CN": "zh_CN", //简体中文
		"en_US": "en_US", //英语
		"vi_VN": "vi_VN", //越南语
		"pt_BR": "pt_BR", //葡萄牙语
		"th_TH": "th_TH", //泰语
		"ko_KR": "ko_KR", //韩语
		"hi_IN": "hi_IN", //印地语
		"in_ID": "in_ID", //印尼语
	}

	playstarLoc = time.FixedZone("GMT", -4*3600)
)

type single_playstar_t struct{}

func (single_playstar_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_playstar_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_playstar_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	language := args["lang"]
	gameCode := args["gamecode"]

	config, curNode := utils.GetPlatConfig(args["uid"], "playstar", gameCode)
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])

	queryString := fmt.Sprintf("host_id=%s&game_id=%s&lang=%s&access_token=%s&return_url=%s",
		config.PLAYSTAR.HostId, gameCode, playstarLanguage[language], playerID, utils.Cfg.LobbyUrl)
	requestURI := fmt.Sprintf("%s/host/GetLaunchURL/?%s", config.PLAYSTAR.API, queryString)

	headers := map[string]string{
		"Content-Type": "application/json",
	}

	fc.Dial = fasthttpproxy.FasthttpHTTPDialer(utils.Socket5)
	//body, statusCode, err := helper.HttpProxyTimeout(fc, requestBody, "POST", requestURI, headers, apiTimeOut)
	body, statusCode, err := helper.HttpDoTimeout(nil, "GET", requestURI, headers, apiTimeOut)
	ctx.Logger().Printf("playstar.Launch.curNode=%d, requestURI=%v, statusCode=%v, res=%v, err=%v\n",
		curNode, requestURI, statusCode, strings.ReplaceAll(strings.ReplaceAll(string(body), "\n", " "), "\r", ";"), err)
	if err != nil {
		return "", errors.New("platform login error")
	}

	if statusCode != fasthttp.StatusOK {
		return "", errors.New("playstar platform login error")
	}

	rsp := PlaystarLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		ctx.Logger().Printf("playstar.LaunchRes.Unmarshal.ERR %s", err.Error())
		return "", errors.New("format error")
	}

	if rsp.StatusCode == 0 {
		return rsp.Url, nil
	}

	return "", errors.New("platform login error")
}

// BindQueryParams 将查询参数绑定到结构体
func PlaystarBindQueryParams(ctx *fasthttp.RequestCtx, out interface{}) error {
	// 获取结构体的反射值
	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("out must be a non-nil pointer to struct")
	}

	// 获取指针指向的元素
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("out must be a pointer to struct")
	}

	// 获取结构体类型
	t := v.Type()

	// 获取查询参数
	queryArgs := ctx.QueryArgs()

	// 遍历结构体的所有字段
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue // 如果没有标签或标签为"-"，则跳过
		}

		// 从查询参数中获取值
		paramValue := string(queryArgs.Peek(tag))
		if paramValue == "" {
			continue // 参数不存在，跳过
		}

		fieldValue := v.Field(i)
		if !fieldValue.CanSet() {
			continue // 字段不可设置，跳过
		}

		// 处理指针类型
		if fieldValue.Kind() == reflect.Ptr {
			if fieldValue.IsNil() {
				// 创建新实例
				fieldValue.Set(reflect.New(fieldValue.Type().Elem()))
			}
			// 获取指针指向的值
			fieldValue = fieldValue.Elem()
		}

		// 根据字段类型设置值
		switch fieldValue.Kind() {
		case reflect.String:
			fieldValue.SetString(paramValue)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			intVal, err := strconv.ParseInt(paramValue, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid integer value for field %s: %s", field.Name, paramValue)
			}
			fieldValue.SetInt(intVal)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			uintVal, err := strconv.ParseUint(paramValue, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid unsigned integer value for field %s: %s", field.Name, paramValue)
			}
			fieldValue.SetUint(uintVal)
		case reflect.Float32, reflect.Float64:
			floatVal, err := strconv.ParseFloat(paramValue, 64)
			if err != nil {
				return fmt.Errorf("invalid float value for field %s: %s", field.Name, paramValue)
			}
			fieldValue.SetFloat(floatVal)
		case reflect.Bool:
			// 支持多种布尔值表示
			paramValueLower := strings.ToLower(paramValue)
			boolVal := paramValueLower == "true" || paramValueLower == "1" ||
				paramValueLower == "on" || paramValueLower == "yes" || paramValueLower == "t"
			fieldValue.SetBool(boolVal)
		default:
			return fmt.Errorf("unsupported field type: %s for field %s", fieldValue.Kind(), field.Name)
		}
	}
	return nil
}

// ping
func PlaystarAuthenticate(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := PlaystarErrorRsp{
		StatusCode: 0,
	}

	rsp := PlaystarAuthRsp{
		StatusCode: 0,
	}
	req := PlaystarAuthReq{}
	err := PlaystarBindQueryParams(ctx, &req)
	if err != nil {
		baseRsp.StatusCode = 5
		fmt.Println("PlaystarAuth", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaystarAuth.Req=%v,%+v", string(ctx.PostBody()), req)
	playerID := utils.ParsePlayerId(req.AccessToken)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth.err != nil || mb.State != 0", err)
		return baseRsp
	}

	rsp.MemberId = req.AccessToken
	rsp.Type = 0

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth", err)
		return baseRsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

// bet/make
func PlaystarBet(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := PlaystarErrorRsp{
		StatusCode: 0,
	}

	rsp := PlaystarBetRsp{
		StatusCode: 0,
	}

	req := PlaystarBetReq{}
	err := PlaystarBindQueryParams(ctx, &req)
	if err != nil {
		baseRsp.StatusCode = 5
		fmt.Println("PlaystarBet", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaystarAuth.Req=%v", string(ctx.PostBody()))
	playerID := utils.ParsePlayerId(req.AccessToken)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth.err != nil || mb.State != 0", err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth", err)
		return baseRsp
	}

	// 投注金额
	betAmount := decimal.NewFromInt(req.TotalBet)
	betAmount = betAmount.Abs().Div(utils.Hundred)
	if betAmount.GreaterThan(balance) {
		baseRsp.StatusCode = 3
		return baseRsp
	}

	round := fmt.Sprintf("%d", req.SubgameId)
	billNo := fmt.Sprintf("%d", req.TxnId)
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, billNo, round, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.StatusCode = 2
		fmt.Println("PlaystarBet", err)
		return baseRsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		baseRsp.StatusCode = 2
		fmt.Println("PlaystarBet.Already accepted", err)
		return baseRsp
	}

	gameId := req.GameId
	// 解析时间
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("playstar", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: round,
		PlatformID:  curGame.PlatformId,
		Amount:      betAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "playstar",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, billNo, round, "",
	//	pid, balance, betAmount, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Mul(utils.Hundred).IntPart()
			return rsp
		}

		baseRsp.StatusCode = 2
		fmt.Println("PlaystarBet", err)
		return baseRsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        round,
		PlatformBillNo: billNo,
		PlatformId:     curGame.PlatformId,
		PlatformName:   "playstar",
		PlayerName:     req.AccessToken,
		Detail:         "[]",
		GameName:       curGame.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      curGame.GameType,
		BetAmount:      betAmount.Abs().String(),
		ValidBetAmount: betAmount.Abs().String(),
		NetAmount:      "0",
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("playstar", mb.Uid, gameId),
	}
	bytes, _ := helper.JsonMarshal(gm)
	_, _ = utils.StreamXAdd("game_record", bytes)
	// 实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                   // 用户ID
	//	BillNo:         billNo,                   // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),           // 投注时间
	//	PlatformId:     pid,                      // 接口平台 如 AG MG
	//	Username:       mb.Username,              // 玩家账号
	//	GameClass:      gameType,                 // 游戏类型
	//	GameCode:       gameId,                   // 第三方游戏名称编码
	//	ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
	//	State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),           // 结算时间
	//	Prefix:         utils.Prefix,             // 前缀
	//}
	//utils.RealtimeRebate(gr)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart()
		return rsp
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

func PlaystarResult(ctx *fasthttp.RequestCtx) interface{} {
	fmt.Println("PlaystarGameroundresultWIN")
	baseRsp := PlaystarErrorRsp{
		StatusCode: 0,
	}

	rsp := PlaystarResultRsp{
		StatusCode: 0,
	}

	req := PlaystarResultReq{}
	err := PlaystarBindQueryParams(ctx, &req)
	if err != nil {
		baseRsp.StatusCode = 5
		fmt.Println("PlaystarBet", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaystarAuth.Req=%v", string(ctx.PostBody()))
	playerID := utils.ParsePlayerId(req.AccessToken)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth.err != nil || mb.State != 0", err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth", err)
		return baseRsp
	}

	round := fmt.Sprintf("%d", req.SubgameId)
	billNo := fmt.Sprintf("%d", req.TxnId)
	transMap, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, round, "", 2)
	if err != nil {
		ctx.Logger().Printf("RtgSettlement.TransactionFindOneByMap.err=%v\n", err)
		baseRsp.StatusCode = 2
		return baseRsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, billNo, round, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.StatusCode = 2
		return baseRsp
	}
	if err == nil {
		rsp.Balance = balance.Mul(utils.Hundred).IntPart()
		return rsp
	}

	gameId := req.GameId
	betAmount, _ := decimal.NewFromString(transMap.Amount)
	winAmount := decimal.NewFromInt(req.TotalWin)
	winAmount = winAmount.Div(utils.Hundred)
	netAmount := winAmount.Sub(betAmount)
	//validBetAmount := decimal.Zero

	// 解析时间
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("playstar", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: round,
		PlatformID:  curGame.PlatformId,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "playstar",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, billNo, round, "", pid,
	//	balance, winAmount, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Mul(utils.Hundred).IntPart()
			return rsp
		}

		baseRsp.StatusCode = 2
		return baseRsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        round,
		PlatformBillNo: billNo,
		PlatformId:     curGame.PlatformId,
		PlatformName:   "playstar",
		PlayerName:     req.AccessToken,
		Detail:         "[]",
		GameName:       curGame.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      curGame.GameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		PayoutAmount:   winAmount.String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		SettleTime:     ts.UnixMilli(),
		Node:           utils.GetOrderGameNode("playstar", mb.Uid, gameId),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                   // 用户ID
	//	BillNo:         round,                    // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),           // 投注时间
	//	PlatformId:     pid,                      // 接口平台 如 AG MG
	//	Username:       mb.Username,              // 玩家账号
	//	GameClass:      gameType,                 // 游戏类型
	//	GameCode:       gameId,                   // 第三方游戏名称编码
	//	ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
	//	State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),           // 结算时间
	//	Prefix:         utils.Prefix,             // 前缀
	//}
	//utils.RealtimeRebate(gr)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart()
		return rsp
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

func PlaystarRefund(ctx *fasthttp.RequestCtx) interface{} {
	fmt.Println("PlaystarGameroundresultREFUND")
	baseRsp := PlaystarErrorRsp{
		StatusCode: 0,
	}

	rsp := PlaystarRefundRsp{
		StatusCode: 0,
	}

	req := PlaystarRefundReq{}
	err := PlaystarBindQueryParams(ctx, &req)
	if err != nil {
		baseRsp.StatusCode = 5
		fmt.Println("PlaystarBet", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaystarAuth.Req=%v", string(ctx.PostBody()))
	playerID := utils.ParsePlayerId(req.AccessToken)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth.err != nil || mb.State != 0", err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth", err)
		return baseRsp
	}

	//playerName := playerID
	round := fmt.Sprintf("%d", 0)
	billNo := fmt.Sprintf("%d", req.TxnId)
	transMap, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, round, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.StatusCode = 2
		return baseRsp
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		baseRsp.StatusCode = 2
		return baseRsp
	}
	ctx.Logger().Printf("transMap.Amount=%v\n", transMap.Amount)

	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, billNo, round, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.StatusCode = 2
		return baseRsp
	}
	if err == nil {
		rsp.Balance = balance.Mul(utils.Hundred).IntPart()
		return rsp
	}
	ctx.Logger().Printf("BetCancel.Amount=%v\n", transMap.Amount)

	gameId := req.GameId
	pid, ok := playstarGameIds[gameId]
	if !ok {
		pid = PlaystarSlot
	}
	gameType, ok := playstarGameTypes[gameId]
	if !ok {
		gameType = PlaystarType
	}
	gameName, ok := playstarGameNames[gameId]
	if !ok {
		gameName = PlaystarGameName
	}
	ctx.Logger().Printf("Playstar.round=%v,%v,%v\n", pid, gameType, gameName)

	// 投注金额
	round = fmt.Sprintf("%s", transMap.OperationNo)
	betAmount, _ := decimal.NewFromString(transMap.Amount)
	//// 余额不够取消时
	//if balance.Add(winAmount).IsNegative() {
	//	rsp.Code = 6
	//	rsp.Message = "Already accepted and cannot be canceled"
	//	return rsp
	//}

	//投注
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("playstar", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: round,
		PlatformID:  pid,
		Amount:      betAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "playstar",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb,
	//	billNo, round, pid, balance, betAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Mul(utils.Hundred).IntPart()
			return rsp
		}

		ctx.Logger().Printf("PlaystarCancelBet.TransactionBetCancel.ERR %s %v", billNo, err)
		baseRsp.StatusCode = 2
		return baseRsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(billNo, 0),
		"bill_no":          billNo,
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

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart()
		return rsp
	}

	ctx.Logger().Printf("PlaystarCancelBet.Succeed %s", billNo)
	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

// bet/commit
func PlaystarGetbalance(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := PlaystarErrorRsp{
		StatusCode: 0,
	}

	rsp := PlaystarBalanceRsp{
		StatusCode: 0,
	}
	req := PlaystarBalanceReq{}
	err := PlaystarBindQueryParams(ctx, &req)
	if err != nil {
		baseRsp.StatusCode = 5
		fmt.Println("PlaystarBet", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaystarAuth.Req=%v", string(ctx.PostBody()))
	playerID := utils.ParsePlayerId(req.AccessToken)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth.err != nil || mb.State != 0", err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth", err)
		return baseRsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

func PlaystarLogout(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := PlaystarErrorRsp{
		StatusCode: 0,
	}

	rsp := PlaystarLogoutRsp{
		StatusCode: 0,
	}
	req := PlaystarLogoutReq{}
	err := PlaystarBindQueryParams(ctx, &req)
	if err != nil {
		baseRsp.StatusCode = 5
		fmt.Println("PlaystarBet", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaystarAuth.Req=%v", string(ctx.PostBody()))
	playerID := utils.ParsePlayerId(req.AccessToken)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth.err != nil || mb.State != 0", err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth", err)
		return baseRsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	//无处理

	//rsp.Balance.Real = balance.Truncate(2).String()
	return rsp
}

func PlaystarBonus(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := PlaystarErrorRsp{
		StatusCode: 0,
	}

	rsp := PlaystarBonusRsp{
		StatusCode: 0,
	}

	req := PlaystarBonusReq{}
	err := PlaystarBindQueryParams(ctx, &req)
	if err != nil {
		baseRsp.StatusCode = 5
		fmt.Println("PlaystarBet", err)
		return baseRsp
	}

	ctx.Logger().Printf("PlaystarAuth.Req=%v", string(ctx.PostBody()))
	playerID := utils.ParsePlayerId(req.AccessToken)
	mb, err := utils.MemberFindOne(playerID)
	if err != nil || mb.State != 0 {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth.err != nil || mb.State != 0", err)
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.StatusCode = 1
		fmt.Println("PlaystarAuth", err)
		return baseRsp
	}

	// 投注金额
	betAmount := decimal.Zero
	winAmount := decimal.NewFromInt(req.BonusReward)
	winAmount = winAmount.Div(utils.Hundred)
	//netAmount := winAmount.Sub(betAmount)
	curGame, _ := utils.CacheGameFindOne("playstar", req.GameId)
	gameId := fmt.Sprintf("%d", 0)
	round := fmt.Sprintf("%d", req.SubgameId)
	billNo := fmt.Sprintf("%d", req.TxnId)
	_, err = utils.TransactionMapFindOne(modules.TransactionPromoWin, mb.Uid, billNo, round, curGame.PlatformId, 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.StatusCode = 2
		fmt.Println("PlaystarPromo", err)
		return baseRsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		baseRsp.StatusCode = 2
		fmt.Println("PlaystarPromo.Already accepted", err)
		return baseRsp
	}

	// 解析时间
	ts := ctx.Time()
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: round,
		PlatformID:  curGame.PlatformId,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "fastspin",
		CashType:    modules.TransactionPromoWin,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionPromoWinExecWithMap(mb, billNo, round,
	//	pid, balance, winAmount, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Mul(utils.Hundred).IntPart()
			return rsp
		}

		baseRsp.StatusCode = 2
		return baseRsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        round,
		PlatformBillNo: billNo,
		PlatformId:     curGame.PlatformId,
		PlatformName:   "playstar",
		PlayerName:     req.AccessToken,
		Detail:         "[]",
		GameName:       "",
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      curGame.GameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		NetAmount:      winAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("playstar", mb.Uid, gameId),
	}

	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}
	ctx.Logger().Printf("PlaystarPromo.StreamXAdd.round=%v, transactionId=%v\n", billNo, "")

	//实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                   // 用户ID
	//	BillNo:         billNo,                   // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),           // 投注时间
	//	PlatformId:     pid,                      // 接口平台 如 AG MG
	//	Username:       mb.Username,              // 玩家账号
	//	GameClass:      gameType,                 // 游戏类型
	//	GameCode:       gameId,                   // 第三方游戏名称编码
	//	ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
	//	State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),           // 结算时间
	//	Prefix:         utils.Prefix,             // 前缀
	//}
	//utils.RealtimeRebate(gr)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart()
		return rsp
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}
