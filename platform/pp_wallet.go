package platform

import (
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"github.com/valyala/fasthttp/fasthttpproxy"
	"net/http"
	"strconv"
	"time"

	"github.com/levi380/contrib/helper"

	"game/utils"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	/*
		CNY VND BLR THB INR EUR JPY CAD ARS CLP PEN MXN
		USDT BTC ETH BNB DOGE BCH XRP TRX BNB USDC APE BUSD CRO LINK SAND SHIB UNI
	*/

	ppLanguage = map[string]string{
		"zh_CN": "zh",
		"en_US": "en",
		"vi_VN": "vi",
		"pt_BR": "pt",
		"th_TH": "th",
		"hi_IN": "hi",
		"ko_KR": "ko", //韩语
		"in_ID": "id", //印尼语
	}
	apiTimeOut = time.Second * 20
	fc         = &fasthttp.Client{
		MaxConnsPerHost: 60000,
		TLSConfig:       &tls.Config{InsecureSkipVerify: true},
		ReadTimeout:     apiTimeOut,
		WriteTimeout:    apiTimeOut,
	}
)

type single_pp_t struct{}

func (single_pp_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_pp_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_pp_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "pp", gameCode)
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])
	language := ppLanguage[args["lang"]]

	req := map[string]string{
		"secureLogin":      config.PP.SecureLogin,
		"symbol":           gameCode,
		"language":         language,
		"token":            playerID,
		"externalPlayerId": playerID,
		"currency":         "PHP",
		"lobbyUrl":         fmt.Sprintf("https://%s", args["host"]),
	}
	//if args["deviceType"] == "1" {
	//	req["lobbyUrl"] = utils.WebURL
	//}
	hash := ppHash(config.PP.SecretKey, req)
	req["hash"] = hash
	requestBody := utils.ParamEncode(req)
	header := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/game/url", config.PP.API)
	fc.Dial = fasthttpproxy.FasthttpHTTPDialer(utils.Socket5)
	body, statusCode, err := helper.HttpProxyTimeout(fc, []byte(requestBody), http.MethodPost, requestURI, header, apiTimeOut)
	ctx.Logger().Printf("PP.Launch.curNode=%d, requestURI=%v,requestBody=%v, res=%v, statusCode=%v, err=%v \n",
		curNode, requestURI, requestBody, string(body), statusCode, err)
	if err != nil {
		return "", err
	}

	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("statusCode=%v", statusCode)
	}

	rsp := PPLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return "", err
	}

	return rsp.GameURL, nil
}

func ppHash(secretKey string, req map[string]string) string {

	var (
		ks     []string
		sorted string
	)
	for k := range req {
		ks = append(ks, k)
	}
	//fmt.Println("before sort", ks)
	sort.Strings(ks)
	//fmt.Println("after sort", ks)
	for k, v := range ks {
		if k == 0 {
			sorted += fmt.Sprintf("%s=%s", v, req[v])
		} else {
			sorted += fmt.Sprintf("&%s=%s", v, req[v])
		}
	}
	sorted += secretKey
	//fmt.Println(sorted)
	return utils.MD5Hash(sorted)
}

func PPAuthenticate(ctx *fasthttp.RequestCtx) PPAuthRsp {

	//fmt.Println(ctx.PostArgs().String())
	token := string(ctx.PostArgs().Peek("token"))
	providerId := string(ctx.PostArgs().Peek("providerId"))
	gameId := string(ctx.PostArgs().Peek("gameId"))       //可选
	ipAddress := string(ctx.PostArgs().Peek("ipAddress")) //可选

	rsp := PPAuthRsp{
		Error:       0,
		Description: "Success",
	}
	req := map[string]string{
		"providerId": providerId,
		"token":      token,
	}
	if gameId != "" {
		req["gameId"] = gameId
	}
	if ipAddress != "" {
		req["ipAddress"] = ipAddress
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	if token == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(token)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	rsp.UserId = token
	rsp.Currency = "PHP"
	rsp.Country = "PH"
	rsp.Cash, _ = balance.Truncate(2).Float64()
	rsp.Bonus = 0

	return rsp
}

func PPBalance(ctx *fasthttp.RequestCtx) PPBalanceRsp {

	userId := string(ctx.PostArgs().Peek("userId"))
	providerId := string(ctx.PostArgs().Peek("providerId"))
	token := string(ctx.PostArgs().Peek("token")) //可选

	rsp := PPBalanceRsp{
		Error:       0,
		Description: "Success",
	}
	req := map[string]string{
		"providerId": providerId,
		"userId":     userId,
	}
	if token != "" {
		req["token"] = token
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	rsp.Currency = "PHP"
	rsp.Cash, _ = balance.Truncate(2).Float64()
	rsp.Bonus = 0

	return rsp
}

/*
amount=6.0&gameId=vs20fruitsw&hash=a3dc74346d067e52cf40fa49c1086065&providerId=PragmaticPlay&reference=659f762e733cde77b72e3f4f&roundDetails=spin&roundId=569123368000&timestamp=1704949294693&userId=devH7PV5Vts45LPkMTDM
*/

func PPBet(ctx *fasthttp.RequestCtx) PPBetRsp {

	userId := string(ctx.PostArgs().Peek("userId"))
	gameId := string(ctx.PostArgs().Peek("gameId"))
	roundId := string(ctx.PostArgs().Peek("roundId"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	reference := string(ctx.PostArgs().Peek("reference"))
	providerId := string(ctx.PostArgs().Peek("providerId"))
	timestamp := string(ctx.PostArgs().Peek("timestamp"))
	roundDetails := string(ctx.PostArgs().Peek("roundDetails"))
	bonusCode := string(ctx.PostArgs().Peek("bonusCode"))                     //可选
	platform := string(ctx.PostArgs().Peek("platform"))                       //可选
	language := string(ctx.PostArgs().Peek("language"))                       //可选
	jackpotContribution := string(ctx.PostArgs().Peek("jackpotContribution")) //可选
	jackpotId := string(ctx.PostArgs().Peek("jackpotId"))                     //可选
	jackpotDetails := string(ctx.PostArgs().Peek("jackpotDetails"))           //可选
	token := string(ctx.PostArgs().Peek("token"))                             //可选
	ipAddress := string(ctx.PostArgs().Peek("ipAddress"))                     //可选

	ctx.Logger().Printf("PPBet.req=%v", ctx.PostArgs().String())
	rsp := PPBetRsp{
		Error:       0,
		Description: "Success",
	}
	req := map[string]string{
		"userId":       userId,
		"gameId":       gameId,
		"roundId":      roundId,
		"amount":       sAmount,
		"reference":    reference,
		"providerId":   providerId,
		"timestamp":    timestamp,
		"roundDetails": roundDetails,
	}
	if bonusCode != "" {
		req["bonusCode"] = bonusCode
	}
	if platform != "" {
		req["platform"] = platform
	}
	if language != "" {
		req["language"] = language
	}
	if jackpotContribution != "" {
		req["jackpotContribution"] = jackpotContribution
	}
	if jackpotId != "" {
		req["jackpotId"] = jackpotId
	}
	if jackpotDetails != "" {
		req["jackpotDetails"] = jackpotDetails
	}
	if token != "" {
		req["token"] = token
	}
	if ipAddress != "" {
		req["ipAddress"] = ipAddress
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	{
		g, err := utils.CacheGameFindOne("pp", gameId)
		if err != nil {
			ctx.Logger().Printf("PPBet.CacheGameFindOne.gameId=%s err=%v", gameId, err)
		} else {
			switch g.Maintained {
			case "2", "3":
				utils.TgSend("pp.Maintained.%v,%v,%v", g.GameId, g.EnName, userId)
				rsp.Error = 100
				rsp.Description = "System Error"
				return rsp
			}
		}
	}

	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	rsp.Currency = "PHP"
	betAmount, err := decimal.NewFromString(sAmount)
	if err != nil {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if betAmount.GreaterThan(balance) {
		rsp.Error = 1
		rsp.Description = "Lack Of Balance"
		return rsp
	}

	trx, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, roundId, reference, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if err == nil {
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		rsp.Cash, _ = afterAmount.Truncate(2).Float64()
		rsp.TransactionId = trx.Id
		rsp.Bonus = 0
		rsp.UsedPromo = 0
		return rsp
	}

	g, err := utils.CacheGameFindOne("pp", gameId)
	if err != nil {
		ctx.Logger().Printf("PPBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	//投注
	ut, _ := strconv.ParseInt(timestamp, 10, 64)
	ts := time.UnixMilli(ut)
	BillNoHash := utils.Xxhash(roundId, 0)
	err = utils.SetOrderTime(BillNoHash, ts.UnixMilli(), time.Hour*3)
	if err != nil {
		ctx.Logger().Printf("PPBet.utils.SetOrderTime.err=%v", err)
		return rsp
	}

	transArg := utils.TransactionArg{
		BillNo:      roundId,
		OperationNo: reference,
		PlatformID:  modules.CQ9Slot,
		Amount:      betAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "pp",
		CashType:    modules.TransactionBet,
	}
	rsp.TransactionId, err = utils.TransactionSub(mb, transArg)
	//rsp.TransactionId, err = utils.TransactionBetExecWithMap(mb,
	//	roundId, reference, bonusCode, g.PlatformId, balance, betAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pp %s %v", roundId, err)
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			rsp.Cash, _ = afterAmount.Truncate(2).Float64()
			rsp.TransactionId = trx.Id
			rsp.Bonus = 0
			rsp.UsedPromo = 0
			return rsp
		}

		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Cash, _ = balance.Truncate(2).Float64()
	rsp.Bonus = 0
	rsp.UsedPromo = 0

	return rsp
}

func PPResult(ctx *fasthttp.RequestCtx) PPResultRsp {

	userId := string(ctx.PostArgs().Peek("userId"))
	gameId := string(ctx.PostArgs().Peek("gameId"))
	roundId := string(ctx.PostArgs().Peek("roundId"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	reference := string(ctx.PostArgs().Peek("reference"))
	providerId := string(ctx.PostArgs().Peek("providerId"))
	timestamp := string(ctx.PostArgs().Peek("timestamp"))
	roundDetails := string(ctx.PostArgs().Peek("roundDetails"))
	bonusCode := string(ctx.PostArgs().Peek("bonusCode"))                 //可选
	platform := string(ctx.PostArgs().Peek("platform"))                   //可选
	token := string(ctx.PostArgs().Peek("token"))                         //可选
	sPromoWinAmount := string(ctx.PostArgs().Peek("promoWinAmount"))      //可选
	promoWinReference := string(ctx.PostArgs().Peek("promoWinReference")) //可选
	promoCampaignID := string(ctx.PostArgs().Peek("promoCampaignID"))     //可选
	promoCampaignType := string(ctx.PostArgs().Peek("promoCampaignType")) //可选
	ctx.Logger().Printf("PPResult.req=%v", ctx.PostArgs().String())

	rsp := PPResultRsp{
		Error:       0,
		Description: "Success",
	}
	req := map[string]string{
		"userId":       userId,
		"gameId":       gameId,
		"roundId":      roundId,
		"amount":       sAmount,
		"reference":    reference,
		"providerId":   providerId,
		"timestamp":    timestamp,
		"roundDetails": roundDetails,
	}
	if bonusCode != "" {
		req["bonusCode"] = bonusCode
	}
	if platform != "" {
		req["platform"] = platform
	}
	if token != "" {
		req["token"] = token
	}
	if sPromoWinAmount != "" {
		req["promoWinAmount"] = sPromoWinAmount
	}
	if promoWinReference != "" {
		req["promoWinReference"] = promoWinReference
	}
	if promoCampaignID != "" {
		req["promoCampaignID"] = promoCampaignID
	}
	if promoCampaignType != "" {
		req["promoCampaignType"] = promoCampaignType
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	rsp.Currency = "PHP"
	amount, err := decimal.NewFromString(sAmount)
	if err != nil {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	settleAmount := amount
	if sPromoWinAmount != "" {
		promoWinAmount, err := decimal.NewFromString(sPromoWinAmount)
		if err != nil {
			rsp.Error = 100
			rsp.Description = "System Error"
			return rsp
		}

		if promoWinAmount.GreaterThan(decimal.Zero) {
			settleAmount = settleAmount.Add(promoWinAmount)
		}
	}

	bTrxs, err := utils.TransactionsByMap(modules.TransactionBet, mb.Uid, "", 2, roundId)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 0
		rsp.Description = "NOT FOUND TRANSACTION"
		return rsp
	}

	trx, err := utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, roundId, reference, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if err == nil {
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		rsp.TransactionId = trx.Id
		rsp.Cash, _ = afterAmount.Truncate(2).Float64()
		rsp.Bonus = 0
		return rsp
	}

	var (
		platformName = "pp"
	)
	g, err := utils.CacheGameFindOne("pp", gameId)
	if err != nil {
		ctx.Logger().Printf("PPBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}
	// 派彩
	ut, _ := strconv.ParseInt(timestamp, 10, 64)
	ts := time.UnixMilli(ut)
	BillNoHash := utils.Xxhash(roundId, 0)
	betTime, err := utils.GetOrderTime(BillNoHash)
	if err != nil && betTime != -1 {
		betTime = ts.UnixMilli()
	}

	transArg := utils.TransactionArg{
		BillNo:      roundId,
		OperationNo: reference,
		PlatformID:  g.PlatformId,
		Remark:      bonusCode,
		Amount:      settleAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "pp",
		CashType:    modules.TransactionPayout,
	}
	rsp.TransactionId, err = utils.TransactionAdd(mb, transArg)
	//rsp.TransactionId, err = utils.TransactionSettleExecWithMap(mb,
	//	roundId, reference, bonusCode, g.PlatformId, balance, settleAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pp %s %v", roundId, err)
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			rsp.Cash, _ = afterAmount.Truncate(2).Float64()
			rsp.TransactionId = trx.Id
			rsp.Bonus = 0
			return rsp
		}

		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	betAmount := decimal.Zero
	for _, bTrx := range bTrxs {
		bAmount, _ := decimal.NewFromString(bTrx.Amount)
		betAmount = betAmount.Add(bAmount)
	}
	netAmount := settleAmount.Sub(betAmount)

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(roundId, 0),
		BillNo:         roundId,
		RoundId:        roundId,
		PlatformBillNo: roundId,
		PlatformId:     g.PlatformId,
		PlatformName:   platformName,
		PlayerName:     userId,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      betTime,
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      g.GameType,
		BetAmount:      betAmount.Abs().String(),
		ValidBetAmount: betAmount.Abs().String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        betTime,
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode(platformName, mb.Uid, gameId),
	}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}
	// 实时返水
	gr := modules.GameRebate{
		Uid:            mb.Uid,                   // 用户ID
		BillNo:         roundId,                  // 平台唯一注单流水号
		BetTime:        ts.UnixMilli(),           // 投注时间
		PlatformId:     g.PlatformId,             // 接口平台 如 AG MG
		Username:       mb.Username,              // 玩家账号
		GameClass:      g.GameType,               // 游戏类型
		GameCode:       gameId,                   // 第三方游戏名称编码
		ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
		State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
		SettleTime:     ts.UnixMilli(),           // 结算时间
		Prefix:         utils.Prefix,             // 前缀
	}

	utils.RealtimeRebate(gr)

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Cash, _ = balance.Truncate(2).Float64()
	rsp.Bonus = 0

	return rsp
}

func PPBonusWin(ctx *fasthttp.RequestCtx) PPBonusWinRsp {

	userId := string(ctx.PostArgs().Peek("userId"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	reference := string(ctx.PostArgs().Peek("reference"))
	providerId := string(ctx.PostArgs().Peek("providerId"))
	timestamp := string(ctx.PostArgs().Peek("timestamp"))
	bonusCode := string(ctx.PostArgs().Peek("bonusCode"))       //可选
	roundId := string(ctx.PostArgs().Peek("roundId"))           //可选
	gameId := string(ctx.PostArgs().Peek("gameId"))             //可选
	token := string(ctx.PostArgs().Peek("token"))               //可选
	requestId := string(ctx.PostArgs().Peek("requestId"))       //可选
	remainAmount := string(ctx.PostArgs().Peek("remainAmount")) //可选
	ctx.Logger().Printf("PPBonusWin.req=%v", ctx.PostArgs().String())

	rsp := PPBonusWinRsp{
		Error:       0,
		Description: "Success",
		Cash:        0,
		Bonus:       0,
	}
	req := map[string]string{
		"userId":     userId,
		"amount":     sAmount,
		"reference":  reference,
		"providerId": providerId,
		"timestamp":  timestamp,
	}
	if bonusCode != "" {
		req["bonusCode"] = bonusCode
	}
	if roundId != "" {
		req["roundId"] = roundId
	}
	if gameId != "" {
		req["gameId"] = gameId
	}
	if token != "" {
		req["token"] = token
	}
	if requestId != "" {
		req["requestId"] = requestId
	}
	if remainAmount != "" {
		req["remainAmount"] = remainAmount
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	rsp.Currency = "PHP"
	amount, err := decimal.NewFromString(sAmount)
	if err != nil {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	trx, err := utils.TransactionFindOneByMap(modules.TransactionBonusWin, mb.Uid, roundId, bonusCode, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if err == nil {
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		rsp.Cash, _ = afterAmount.Truncate(2).Float64()
		rsp.TransactionId = trx.Id
		return rsp
	}

	g, err := utils.CacheGameFindOne("pp", gameId)
	if err != nil {
		ctx.Logger().Printf("PPBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}
	//免费旋转奖金
	ut, _ := strconv.ParseInt(timestamp, 10, 64)
	ts := time.UnixMilli(ut)
	BillNoHash := utils.Xxhash(roundId, 0)
	betTime, err := utils.GetOrderTime(BillNoHash)
	if err != nil && betTime != -1 {
		betTime = ts.UnixMilli()
	}

	transArg := utils.TransactionArg{
		BillNo:      roundId,
		OperationNo: bonusCode,
		PlatformID:  g.PlatformId,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "pp",
		CashType:    modules.TransactionBonusWin,
	}
	rsp.TransactionId, err = utils.TransactionAdd(mb, transArg)
	//rsp.TransactionId, err = utils.TransactionBonusWinExecWithMap(mb,
	//	roundId, bonusCode, g.PlatformId, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pp %s %v", roundId, err)
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			rsp.Cash, _ = afterAmount.Truncate(2).Float64()
			rsp.TransactionId = trx.Id
			return rsp
		}

		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(roundId, 0),
		BillNo:         roundId,
		RoundId:        roundId,
		PlatformBillNo: roundId,
		PlatformId:     g.PlatformId,
		PlatformName:   g.PlatformName,
		PlayerName:     userId,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      betTime,
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      g.GameType,
		BetAmount:      "0",
		ValidBetAmount: "0",
		NetAmount:      amount.Abs().String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        betTime,
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode(g.PlatformName, mb.Uid, gameId),
	}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Cash, _ = balance.Truncate(2).Float64()
	return rsp
}

func PPJackpotWin(ctx *fasthttp.RequestCtx) PPJackpotWinRsp {

	providerId := string(ctx.PostArgs().Peek("providerId"))
	timestamp := string(ctx.PostArgs().Peek("timestamp"))
	userId := string(ctx.PostArgs().Peek("userId"))
	gameId := string(ctx.PostArgs().Peek("gameId"))
	roundId := string(ctx.PostArgs().Peek("roundId"))
	jackpotId := string(ctx.PostArgs().Peek("jackpotId"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	reference := string(ctx.PostArgs().Peek("reference"))
	jackpotDetails := string(ctx.PostArgs().Peek("jackpotDetails")) //可选
	platform := string(ctx.PostArgs().Peek("platform"))             //可选
	token := string(ctx.PostArgs().Peek("token"))                   //可选
	ctx.Logger().Printf("PPJackpotWin.req=%v", ctx.PostArgs().String())

	rsp := PPJackpotWinRsp{
		Error:       0,
		Description: "Success",
		Cash:        0,
		Bonus:       0,
	}
	req := map[string]string{
		"providerId": providerId,
		"userId":     userId,
		"amount":     sAmount,
		"gameId":     gameId,
		"roundId":    roundId,
		"timestamp":  timestamp,
		"jackpotId":  jackpotId,
		"reference":  reference,
	}
	if jackpotDetails != "" {
		req["jackpotDetails"] = jackpotDetails
	}
	if platform != "" {
		req["platform"] = platform
	}
	if token != "" {
		req["token"] = token
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	rsp.Currency = "PHP"
	amount, err := decimal.NewFromString(sAmount)
	if err != nil {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	trx, err := utils.TransactionFindOneByMap(modules.TransactionJackPotWin, mb.Uid, roundId, reference, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if err == nil {
		rsp.Cash, _ = balance.Truncate(2).Float64()
		rsp.TransactionId = trx.Id
		return rsp
	}
	g, err := utils.CacheGameFindOne("pp", gameId)
	if err != nil {
		ctx.Logger().Printf("PPBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}
	// 累积奖金赢奖
	ut, _ := strconv.ParseInt(timestamp, 10, 64)
	ts := time.UnixMilli(ut)
	BillNoHash := utils.Xxhash(roundId, 0)
	betTime, err := utils.GetOrderTime(BillNoHash)
	if err != nil && betTime != -1 {
		betTime = ts.UnixMilli()
	}

	transArg := utils.TransactionArg{
		BillNo:      roundId,
		OperationNo: reference,
		PlatformID:  g.PlatformId,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "pp",
		CashType:    modules.TransactionJackPotWin,
	}
	rsp.TransactionId, err = utils.TransactionAdd(mb, transArg)
	//rsp.TransactionId, err = utils.TransactionJackPotWinExecWithMap(mb,
	//	roundId, reference, g.PlatformId, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pp %s %v", roundId, err)
			rsp.Cash, _ = balance.Truncate(2).Float64()
			rsp.TransactionId = trx.Id
			return rsp
		}

		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(roundId, 0),
		BillNo:         roundId,
		RoundId:        roundId,
		PlatformBillNo: roundId,
		PlatformId:     g.PlatformId,
		PlatformName:   g.PlatformName,
		PlayerName:     userId,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      betTime,
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      g.GameType,
		BetAmount:      "0",
		ValidBetAmount: "0",
		NetAmount:      amount.Abs().String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        betTime,
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode(g.PlatformName, mb.Uid, gameId),
	}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Cash, _ = balance.Truncate(2).Float64()
	return rsp
}

func PPEndRound(ctx *fasthttp.RequestCtx) PPEndRoundRsp {

	userId := string(ctx.PostArgs().Peek("userId"))
	gameId := string(ctx.PostArgs().Peek("gameId"))
	roundId := string(ctx.PostArgs().Peek("roundId"))
	providerId := string(ctx.PostArgs().Peek("providerId"))
	bonusCode := string(ctx.PostArgs().Peek("bonusCode"))       //可选
	platform := string(ctx.PostArgs().Peek("platform"))         //可选
	token := string(ctx.PostArgs().Peek("token"))               //可选
	roundDetails := string(ctx.PostArgs().Peek("roundDetails")) //可选
	win := string(ctx.PostArgs().Peek("win"))                   //可选

	ctx.Logger().Printf("PPEndRound.req=%v", ctx.PostArgs().String())

	rsp := PPEndRoundRsp{
		Error:       0,
		Description: "Success",
	}
	req := map[string]string{
		"providerId": providerId,
		"gameId":     gameId,
		"roundId":    roundId,
		"userId":     userId,
	}
	if bonusCode != "" {
		req["bonusCode"] = bonusCode
	}
	if platform != "" {
		req["platform"] = platform
	}
	if token != "" {
		req["token"] = token
	}
	if roundDetails != "" {
		req["roundDetails"] = roundDetails
	}
	if win != "" {
		req["win"] = win
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	rsp.Cash, _ = balance.Truncate(2).Float64()
	rsp.Bonus = 0
	trxs, err := utils.TransactionsByMap(modules.TransactionBet, mb.Uid, "", 1, roundId)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 0
		rsp.Description = "NOT FOUND TRANSACTION"
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, roundId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if err == nil {
		balance, _ = utils.MemberBalance(mb.Uid)
		rsp.Cash, _ = balance.Truncate(2).Float64()
		return rsp
	}

	g, err := utils.CacheGameFindOne("pp", gameId)
	if err != nil {
		ctx.Logger().Printf("PPBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}
	// 派彩
	ts := utils.UTCUnixMilli(ctx)
	BillNoHash := utils.Xxhash(roundId, 0)
	betTime, err := utils.GetOrderTime(BillNoHash)
	if err != nil && betTime != -1 {
		betTime = ts
	}

	transArg := utils.TransactionArg{
		BillNo:      roundId,
		OperationNo: "",
		PlatformID:  g.PlatformId,
		Remark:      bonusCode,
		Amount:      decimal.Zero,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "pp",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, roundId, "", bonusCode, g.PlatformId, balance, decimal.Zero, ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pp %s %v", roundId, err)
			return rsp
		}

		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	betAmount := decimal.Zero
	for _, trx := range trxs {
		bAmount, _ := decimal.NewFromString(trx.Amount)
		betAmount = betAmount.Add(bAmount)
	}
	netAmount := decimal.Zero.Sub(betAmount)

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(roundId, 0),
		BillNo:         roundId,
		RoundId:        roundId,
		PlatformBillNo: roundId,
		PlatformId:     g.PlatformId,
		PlatformName:   g.PlatformName,
		PlayerName:     userId,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      betTime,
		UpdatedAt:      ts,
		GameClass:      g.GameType,
		BetAmount:      betAmount.Abs().String(),
		ValidBetAmount: betAmount.Abs().String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        betTime,
		SettleTime:     ts,
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode(g.PlatformName, mb.Uid, gameId),
	}

	// 实时返水
	gr := modules.GameRebate{
		Uid:            mb.Uid,                   // 用户ID
		BillNo:         roundId,                  // 平台唯一注单流水号
		BetTime:        ts,                       // 投注时间
		PlatformId:     g.PlatformId,             // 接口平台 如 AG MG
		Username:       mb.Username,              // 玩家账号
		GameClass:      g.GameType,               // 游戏类型
		GameCode:       gameId,                   // 第三方游戏名称编码
		ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
		State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
		SettleTime:     ts,                       // 结算时间
		Prefix:         utils.Prefix,             // 前缀
	}
	//if gameType == modules.GameTypeCasino && netAmount.IsPositive() && betAmount.GreaterThan(netAmount) {
	//gm.ValidBetAmount = netAmount.Abs().String()
	//}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	utils.RealtimeRebate(gr)

	return rsp
}

func PPRefund(ctx *fasthttp.RequestCtx) PPRefundRsp {

	userId := string(ctx.PostArgs().Peek("userId"))
	reference := string(ctx.PostArgs().Peek("reference"))
	providerId := string(ctx.PostArgs().Peek("providerId"))
	platform := string(ctx.PostArgs().Peek("platform"))         //可选
	sAmount := string(ctx.PostArgs().Peek("amount"))            //可选
	gameId := string(ctx.PostArgs().Peek("gameId"))             //可选
	roundId := string(ctx.PostArgs().Peek("roundId"))           //可选
	timestamp := string(ctx.PostArgs().Peek("timestamp"))       //可选
	roundDetails := string(ctx.PostArgs().Peek("roundDetails")) //可选
	bonusCode := string(ctx.PostArgs().Peek("bonusCode"))       //可选
	token := string(ctx.PostArgs().Peek("token"))               //可选
	ctx.Logger().Printf("PPRefund.req=%v", ctx.PostArgs().String())

	rsp := PPRefundRsp{
		Error:       0,
		Description: "Success",
	}
	req := map[string]string{
		"userId":     userId,
		"reference":  reference,
		"providerId": providerId,
	}
	if platform != "" {
		req["platform"] = platform
	}
	if sAmount != "" {
		req["amount"] = sAmount
	}
	if gameId != "" {
		req["gameId"] = gameId
	}
	if roundId != "" {
		req["roundId"] = roundId
	}
	if timestamp != "" {
		req["timestamp"] = timestamp
	}
	if roundDetails != "" {
		req["roundDetails"] = roundDetails
	}
	if bonusCode != "" {
		req["bonusCode"] = bonusCode
	}
	if token != "" {
		req["token"] = token
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	trx, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, roundId, reference, "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 0
		rsp.Description = "NOT FOUND TRANSACTION"
		return rsp
	}

	if roundId == "" {
		roundId = trx.BillNo
	}
	trxC, err := utils.TransactionFindOneByMap(modules.TransactionBetCancel, mb.Uid, roundId, reference, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if err == nil {
		rsp.TransactionId = trxC.Id
		return rsp
	}

	//balance, err := utils.MemberBalance(mb.Uid)
	//if err != nil {
	//	fmt.Println("pp utils.MemberBalance", err)
	//	rsp.Error = 7
	//	rsp.Description = "Invalid Parameter"
	//	return rsp
	//}

	amount, err := decimal.NewFromString(trx.Amount)
	if err != nil {
		fmt.Println("pp decimal.NewFromString", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}
	g, err := utils.CacheGameFindOne("pp", gameId)
	if err != nil {
		ctx.Logger().Printf("PPBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	//取消投注
	ut, _ := strconv.ParseInt(timestamp, 10, 64)
	ts := time.UnixMilli(ut)
	transArg := utils.TransactionArg{
		BillNo:      roundId,
		OperationNo: reference,
		PlatformID:  g.PlatformId,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "pp",
		CashType:    modules.TransactionBetCancel,
	}
	rsp.TransactionId, err = utils.TransactionAdd(mb, transArg)
	//rsp.TransactionId, err = utils.TransactionCancelExecWithMap(mb,
	//	roundId, reference, g.PlatformId, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pp %s %v", roundId, err)
			rsp.TransactionId = trxC.Id
			return rsp
		}

		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(roundId, 0),
		"bill_no":          roundId,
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

	return rsp
}

func PPPromoWin(ctx *fasthttp.RequestCtx) PPPromoWinRsp {

	providerId := string(ctx.PostArgs().Peek("providerId"))
	timestamp := string(ctx.PostArgs().Peek("timestamp"))
	userId := string(ctx.PostArgs().Peek("userId"))
	campaignId := string(ctx.PostArgs().Peek("campaignId"))
	campaignType := string(ctx.PostArgs().Peek("campaignType"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	currency := string(ctx.PostArgs().Peek("currency"))
	reference := string(ctx.PostArgs().Peek("reference"))
	roundId := string(ctx.PostArgs().Peek("roundId"))   //可选
	gameId := string(ctx.PostArgs().Peek("gameId"))     //可选
	dataType := string(ctx.PostArgs().Peek("dataType")) //可选
	ctx.Logger().Printf("PPPromoWin.req=%v", ctx.PostArgs().String())

	rsp := PPPromoWinRsp{
		Error:       0,
		Description: "Success",
		Cash:        0,
		Bonus:       0,
	}
	req := map[string]string{
		"providerId":   providerId,
		"userId":       userId,
		"amount":       sAmount,
		"timestamp":    timestamp,
		"campaignId":   campaignId,
		"campaignType": campaignType,
		"currency":     currency,
		"reference":    reference,
	}
	if roundId != "" {
		req["roundId"] = roundId
	}
	if gameId != "" {
		req["gameId"] = gameId
	}
	if dataType != "" {
		req["dataType"] = dataType
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}

	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	rsp.Currency = "PHP"
	amount, err := decimal.NewFromString(sAmount)
	if err != nil {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	trx, err := utils.TransactionFindOneByMap(modules.TransactionPromoWin, mb.Uid, roundId, reference, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if err == nil {
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		rsp.Cash, _ = afterAmount.Truncate(2).Float64()
		rsp.TransactionId = trx.Id
		return rsp
	}

	g, err := utils.CacheGameFindOne("pp", gameId)
	if err != nil {
		ctx.Logger().Printf("PPBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}
	//促销赢奖
	ut, _ := strconv.ParseInt(timestamp, 10, 64)
	ts := time.UnixMilli(ut)
	BillNoHash := utils.Xxhash(roundId, 0)
	betTime, err := utils.GetOrderTime(BillNoHash)
	if err != nil {
		betTime = ts.UnixMilli()
	}

	transArg := utils.TransactionArg{
		BillNo:      roundId,
		OperationNo: reference,
		PlatformID:  g.PlatformId,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "pp",
		CashType:    modules.TransactionPromoWin,
	}
	rsp.TransactionId, err = utils.TransactionAdd(mb, transArg)
	//rsp.TransactionId, err = utils.TransactionPromoWinExecWithMap(mb,
	//	roundId, reference, g.PlatformId, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pp %s %v", roundId, err)
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			rsp.Cash, _ = afterAmount.Truncate(2).Float64()
			rsp.TransactionId = trx.Id
			return rsp
		}

		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(roundId, 0),
		BillNo:         roundId,
		RoundId:        roundId,
		PlatformBillNo: roundId,
		PlatformId:     g.PlatformId,
		PlatformName:   g.PlatformName,
		PlayerName:     userId,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      betTime,
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      g.GameType,
		BetAmount:      "0",
		ValidBetAmount: "0",
		NetAmount:      amount.Abs().String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        betTime,
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode(g.PlatformName, mb.Uid, gameId),
	}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Cash, _ = balance.Truncate(2).Float64()
	return rsp
}

func PPAdjustment(ctx *fasthttp.RequestCtx) interface{} {

	userId := string(ctx.PostArgs().Peek("userId"))
	gameId := string(ctx.PostArgs().Peek("gameId"))
	roundId := string(ctx.PostArgs().Peek("roundId"))
	sAmount := string(ctx.PostArgs().Peek("amount"))
	reference := string(ctx.PostArgs().Peek("reference"))
	providerId := string(ctx.PostArgs().Peek("providerId"))
	timestamp := string(ctx.PostArgs().Peek("timestamp"))
	token := string(ctx.PostArgs().Peek("token"))                   //可选
	validBetAmount := string(ctx.PostArgs().Peek("validBetAmount")) //可选
	ctx.Logger().Printf("PPAdjustment.req=%v", ctx.PostArgs().String())

	rsp := PPAdjustmentRsp{
		Error:       0,
		Description: "Success",
		Cash:        0,
		Bonus:       0,
	}
	req := map[string]string{
		"providerId": providerId,
		"userId":     userId,
		"amount":     sAmount,
		"gameId":     gameId,
		"roundId":    roundId,
		"timestamp":  timestamp,
		"reference":  reference,
	}
	if token != "" {
		req["token"] = token
	}
	if validBetAmount != "" {
		req["validBetAmount"] = validBetAmount
	}

	errno, des := ppAuth(ctx, req)
	if errno > 0 {
		rsp.Error = errno
		rsp.Description = des
		return rsp
	}
	if userId == "" {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	playerId := utils.ParsePlayerId(userId)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = 2
		rsp.Description = "Invalid User"
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	rsp.Currency = "PHP"
	amount, err := decimal.NewFromString(sAmount)
	if err != nil {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if amount.Equal(decimal.Zero) {
		rsp.Error = 7
		rsp.Description = "Invalid Parameter"
		return rsp
	}

	cashType := modules.TransactionAdjustPlus
	if decimal.Zero.GreaterThan(amount) {
		cashType = modules.TransactionAdjustDiv
	}

	trx, err := utils.TransactionFindOneByMap(cashType, mb.Uid, roundId, reference, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	if err == nil {
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		rsp.Cash, _ = afterAmount.Truncate(2).Float64()
		rsp.TransactionId = trx.Id
		return rsp
	}

	if decimal.Zero.GreaterThan(balance.Add(amount)) {
		return PPInsufficientBalanceRsp{
			Error:       1,
			Description: "Insufficient balance",
		}
	}

	var (
		apiName = "pp"
		//apiName  = "PP Casino"
		gameType = modules.GameTypeCasino
	)
	g, err := utils.CacheGameFindOne("pp", gameId)
	if err != nil {
		ctx.Logger().Printf("PPBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}
	//场馆调整
	ut, _ := strconv.ParseInt(timestamp, 10, 64)
	ts := time.UnixMilli(ut)
	BillNoHash := utils.Xxhash(roundId, 0)
	betTime, err := utils.GetOrderTime(BillNoHash)
	if err != nil && betTime != -1 {
		betTime = ts.UnixMilli()
	}

	transArg := utils.TransactionArg{
		BillNo:      roundId,
		OperationNo: reference,
		PlatformID:  g.PlatformId,
		Remark:      roundId + reference,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "pp",
		CashType:    cashType,
	}

	if cashType == modules.TransactionAdjustPlus {
		rsp.TransactionId, err = utils.TransactionAdd(mb, transArg)
	} else {
		rsp.TransactionId, err = utils.TransactionSub(mb, transArg)
	}
	//rsp.TransactionId, err = utils.TransactionAdjustExecWithMap(mb, roundId, reference, g.PlatformId, roundId+reference,
	//	balance, amount.Abs(), cashType, ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pp %s %v", roundId, err)
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			rsp.Cash, _ = afterAmount.Truncate(2).Float64()
			rsp.TransactionId = trx.Id
			return rsp
		}

		rsp.Error = 100
		rsp.Description = "System Error"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(roundId, 0),
		BillNo:         roundId,
		RoundId:        roundId,
		PlatformBillNo: roundId,
		PlatformId:     g.PlatformId,
		PlatformName:   apiName,
		PlayerName:     userId,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      betTime,
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      gameType,
		BetAmount:      "0",
		ValidBetAmount: "0",
		NetAmount:      amount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        betTime,
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode(apiName, mb.Uid, gameId),
	}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	rsp.Cash, _ = balance.Truncate(2).Float64()
	return rsp
}

func ppAuth(ctx *fasthttp.RequestCtx, req map[string]string) (int, string) {

	var (
		errno int
		des   string
	)

	hash := string(ctx.PostArgs().Peek("hash"))
	providerId := string(ctx.PostArgs().Peek("providerId"))

	if ppHash(utils.SubPlatConfig.PP.SecretKey, req) != hash &&
		ppHash(utils.PlatConfig.PP.SecretKey, req) != hash {
		errno = 5
		des = "Invalid Hash"
		return errno, des
	}

	if providerId != utils.SubPlatConfig.PP.ProviderID &&
		providerId != utils.PlatConfig.PP.ProviderID {
		errno = 7
		des = "Invalid Parameter"
		return errno, des
	}

	return errno, des
}
