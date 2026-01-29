package platform

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"net/url"
	"strings"

	"github.com/levi380/contrib/helper"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	rtgLanguage = map[string]string{
		"zh_CN": "ZH-CH", //简体中文
		"en_US": "EN",    //英语
		"vi_VN": "VI",    //越南语
		"pt_BR": "PT",    //葡萄牙语
		"th_TH": "TH",    //泰语
		"ko_KR": "KO",    //韩语
		"hi_IN": "HI",    //印地语
		"in_ID": "ID",    //印尼语
	}
)

type single_rtg_t struct{}

func (single_rtg_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_rtg_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {

	config, _ := utils.GetPlatConfig(args["uid"], "rtg", args["gamecode"])
	phone := args["phone"]
	//三方不给这么玩
	// dst, err := openssl.DesECBEncrypt([]byte(phone), []byte(config.RTG.Key[:8]), openssl.PKCS7_PADDING)
	// if err != nil {
	// 	fmt.Println("rtg reg http DesECBDecrypt error ", err)
	// 	return errors.New("platform register error")
	// }

	param := RtgPlayerCreate{
		TokenType:        "external_token",
		CurrencyID:       "PHP",
		Login:            utils.Prefix + "_" + phone,
		FirstName:        args["username"],
		LastName:         args["username"],
		Password:         "8888888888",
		Email:            phone + "@unknown.com",
		DayPhone:         false,
		EveningPhone:     false,
		Address1:         "unknown",
		Address2:         "unknown",
		City:             "Makati",
		State:            "Maynila",
		SkinID:           1,
		Zip:              "1209",
		Country:          "Ph",
		CellPhone:        false,
		SmsMessage:       false,
		Gender:           false,
		IPAddress:        args["ip"],
		MacAddress:       "00-00-00-00-00-00",
		UserID:           0,
		DownloadID:       0,
		BirthDate:        "2000-08-03T09:37:07.085Z",
		CalledFromCasino: 0,
		NoSpam:           false,
	}
	headers := map[string]string{
		"Content-Type": "application/json",
		"Api_key":      config.RTG.Key,
	}

	requestBody, _ := helper.JsonMarshal(param)
	requestURI := fmt.Sprintf("%s/RTGWebAPI/api/players/external", config.RTG.BaseApi)
	//statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "RTG", requestURI, headers)
	body, statusCode, err := utils.StdHttp1Request("POST", requestURI, headers, bytes.NewBuffer(requestBody))
	ctx.Logger().Printf("single_rtg_t.Reg.StdHttp1Request.requestURI=%v, string(requestBody)=%v, string(body)=%v, statusCode=%v, err=%v\n", requestURI, string(requestBody), string(body), statusCode, err)
	if err != nil {
		fmt.Println("rtg reg http error ", err)
		return errors.New("platform register error")
	}

	switch statusCode {
	case 201, 409:
		return nil
	}

	fmt.Println("rtg reg unknow error")
	return errors.New("platform register error")
}

/*
RTG Launcher URL>/lobby.aspx?cdkModule=gameLauncher&skinid={skinId}&user={login}&forReal={forReal}&token=
{token}&gameId={gameId}&machId={machId}&width={width}&height={height}&returnurl={returnurl}&gameName={gameName}
*/
func (that single_rtg_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gamecode := args["gamecode"]
	config, _ := utils.GetPlatConfig(args["uid"], "rtg", gamecode)
	token, err := that.GetPlayerToken(config, args)
	if err != nil {
		return "", errors.New("platform login error")
	}

	phone := args["phone"]

	user := utils.Prefix + "_" + phone
	arr := strings.Split(gamecode, "_")
	if len(arr) != 2 {
		return "", errors.New("invalid gamecode")
	}
	gameId := arr[0]
	machineID := arr[1]

	lang := rtgLanguage[args["lang"]]
	host := args["host"]
	if host == "" {
		host = config.RTG.ReturnUrl
	}
	if !strings.HasPrefix(host, "https://") {
		host = "https://" + host
	}
	requestURI := fmt.Sprintf("%s/lobby.aspx?cdkModule=gameLauncher&skinid=1&gameId=%s&machId=%s&user=%s&token=%s&language=%s&forReal=true&returnurl=%s", config.RTG.GameApi, gameId, machineID, user, token, lang, url.PathEscape(host))
	ctx.Logger().Printf("single_rtg_t.Launch.requestURI=%v\n", requestURI)

	return requestURI, nil

}

func (that single_rtg_t) GetPlayerID(config utils.PlatCfg_t, args map[string]string) (string, error) {
	headers := map[string]string{
		"Content-Type": "application/json",
		"Api_key":      config.RTG.Key,
	}

	user := utils.Prefix + "_" + args["phone"]
	requestURI := fmt.Sprintf("%s/RTGWebAPI/api/accounts/playerid?login=%s", config.RTG.BaseApi, user)
	body, _, err := utils.StdHttp1Request("GET", requestURI, headers, nil)
	if err != nil {
		fmt.Println("rtg url getplayer error ", err)
		return "", err
	}
	fmt.Println("rtg:accounts:url", requestURI)
	fmt.Println("rtg:accounts:body:", string(body))
	return strings.ReplaceAll(string(body), "\"", ""), nil
}

func (that single_rtg_t) GetPlayerToken(config utils.PlatCfg_t, args map[string]string) (string, error) {

	headers := map[string]string{
		"Content-Type": "application/json",
		"Api_key":      config.RTG.Key,
	}
	player, _ := that.GetPlayerID(config, args)
	if player == "" {
		return "", errors.New("rtg http get playerid error")
	}

	param := map[string]string{}
	param["token_type"] = "external_token"
	requestBody, _ := helper.JsonMarshal(param)
	requestURI := fmt.Sprintf("%s/RTGWEBAPI/api/players/%s/token?applicationId=%s", config.RTG.BaseApi, player, url.PathEscape("External Token"))
	//statusCode, body, err := utils.HttpPostWithPushLog(requestBody, args["username"], "RTG", requestURI, headers)
	body, statusCode, err := utils.StdHttp1Request("POST", requestURI, headers, bytes.NewBuffer(requestBody))
	fmt.Println("rtg:gettoken:url", requestURI)
	fmt.Println("rtg:gettoken:request:body", string(requestBody))
	fmt.Println("rtg:gettoken:body:", string(body))

	if err != nil {
		fmt.Println("rtg url gettoken  error ", err)
		return "", err
	}

	if statusCode != fasthttp.StatusOK {
		fmt.Println("rtg http get status code ", statusCode)
		return "", errors.New("rtg http get token status error")
	}

	token := strings.ReplaceAll(string(body), "\"", "")
	return token, nil
}

func RtgGetBalance(ctx *fasthttp.RequestCtx) RtgBalanceResponse {

	resp := RtgBalanceResponse{}

	memberCode := ctx.UserValue("memberCode").(string)

	mb, err := utils.MemberFindOne(memberCode[4:])
	if err != nil || mb.State != 0 {
		resp.Code = 53
		fmt.Println("RtgGetBalance MemberFindOne error ", err, " state", mb.State)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Code = -1
		fmt.Println("RtgGetBalance MemberBalance error", err)
		return resp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	resp.Code = 0
	resp.Currency = "PHP"
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

func RtgPlaceBet(ctx *fasthttp.RequestCtx) RtgResponse {

	ctx.Logger().Printf("RtgPlaceBet.ctx.PostBody()=%v\n", string(ctx.PostBody()))
	resp := RtgResponse{
		Status:  "",
		Code:    -1,
		Message: "internal server error",
	}

	req := RtgBetRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		resp.Code = 1
		ctx.Logger().Printf("RtgPlaceBet.helper.JsonUnmarshal.err=%v\n", err)
		return resp
	}

	mb, err := utils.MemberFindOne(req.MemberCode[4:])
	if err != nil || mb.State != 0 {
		resp.Code = 53
		ctx.Logger().Printf("RtgPlaceBet.MemberFindOne.req.MemberCode=%v,err=%v\n", req.MemberCode, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Code = -1
		ctx.Logger().Printf("RtgPlaceBet.MemberBalance.err=%v\n", err)
		return resp
	}

	amount := decimal.NewFromFloat(req.Amount).Abs()
	// 输赢金额加余额是否大于0
	if balance.LessThan(amount.Abs()) {
		resp.Code = 404
		ctx.Logger().Printf("RtgPlaceBet.balance.LessThan(amount.Abs())\n")
		return resp
	}

	billNo := fmt.Sprintf("%v", req.Gamenum)
	operationNo := req.TransactionID
	//获取转账
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, billNo, operationNo, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Code = -1
		ctx.Logger().Printf("RtgPlaceBet.BetTransactionFindOne.err=%v\n", err)
		return resp
	}

	ts := ctx.Time()
	gameid := fmt.Sprintf("%d", req.GameID)
	curGame, _ := utils.CacheGameFindOne("rtg", gameid)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  modules.TPGSlot,
		Amount:      amount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "rtg",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, billNo, operationNo, "", modules.TPGSlot, balance, amount, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Code = 0
			resp.Message = "success"
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		resp.Code = -1
		ctx.Logger().Printf("RtgPlaceBet.TransactionBetExec.err=%v\n", err)
		return resp
	}

	pid := rtgPlatformIds[gameid]
	gamename := rtgGameNameIDMap[gameid]
	//
	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		PlatformBillNo: billNo,
		PlatformId:     pid,
		PlatformName:   "rtg",
		PlayerName:     req.MemberCode,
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
		GameClass:      modules.GameTypeSlot,
		BetAmount:      amount.Abs().String(),
		ValidBetAmount: "0",
		NetAmount:      "0",
		Tester:         mb.Tester,
		State:          0,
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("rtg", mb.Uid, gameid),
	}
	// 写入到数据库中
	data, _ := helper.JsonMarshal(&gm)
	_, err = utils.StreamXAdd("game_record", data)
	if err != nil {
		ctx.Logger().Printf("RtgPlaceBet.streamX.err=%v\n", err)
	}

	resp.Code = 0
	resp.Message = "success"
	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

func RtgSettlement(ctx *fasthttp.RequestCtx) RtgResponse {

	resp := RtgResponse{
		Status:  "",
		Code:    -1,
		Message: "internal server error",
	}
	req := RtgGameSettlement{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		fmt.Println("rtg http get place bet format error ", err)
		return resp
	}

	mb, err := utils.MemberFindOne(req.MemberCode[4:])
	if err != nil || mb.State != 0 {
		resp.Code = 53
		fmt.Println("RtgSettlement MemberFindOne", " state:", mb.State, " error", err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Code = -1
		fmt.Println("RtgSettlement MemberBalance", " error", err)
		return resp
	}

	billNo := fmt.Sprintf("%v", req.GameNum)
	operationNo := req.TransactionID

	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, "", "", 1)
	if err != nil {
		ctx.Logger().Printf("RtgSettlement.TransactionFindOneByMap.err=%v\n", err)
		resp.Code = -1
		return resp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, billNo, operationNo, "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Code = -1
		fmt.Println("RtgSettleFindBetERR", mb.Uid, req.RoundID, req.GameNum, err)
		return resp
	}
	if err == nil {
		ctx.Logger().Printf("RtgSettlement.TransactionFindOneByMap.already settled\n")
		resp.Code = 0
		resp.Message = "success"
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}

	ts := ctx.Time()
	gameid := fmt.Sprintf("%d", req.GameID)
	pid := rtgPlatformIds[gameid]
	gamename := rtgGameNameIDMap[gameid]
	betAmount, _ := decimal.NewFromString(trans.Amount)
	winAmount := decimal.NewFromFloat(req.Amount)
	netAmount := winAmount.Sub(betAmount)

	curGame, _ := utils.CacheGameFindOne("rtg", gameid)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  pid,
		Amount:      winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "rtg",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb,
	//	billNo, operationNo, "", modules.TPGSlot, balance, winAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Code = 0
			resp.Message = "success"
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		resp.Code = -1
		fmt.Println("RtgSettlement TransactionSettleExec", " error", err)
		return resp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		PlatformBillNo: billNo,
		PlatformId:     pid,
		PlatformName:   "rtg",
		PlayerName:     req.MemberCode,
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
		GameClass:      modules.GameTypeSlot,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("rtg", mb.Uid, gameid),
	}

	data, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", data)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	resp.Code = 0
	resp.Message = "success"
	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

func RtgCancelBet(ctx *fasthttp.RequestCtx) RtgResponse {

	resp := RtgResponse{
		Status:  "",
		Code:    -1,
		Message: "internal server error",
	}

	req := RtgCancelBetRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		fmt.Println("RtgCancelBet JsonUnmarshal ", err)
		return resp
	}

	mb, err := utils.MemberFindOne(req.MemberCode[4:])
	if err != nil || mb.State != 0 {
		resp.Code = 53
		fmt.Println("RtgCancelBet MemberFindOne", " state:", mb.State, " error", err)
		return resp
	}
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Code = -1
		fmt.Println("RtgCancelBet MemberBalance ", err)
		return resp
	}

	transferId := req.Txnreferenceid

	//是否已经取消
	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Code = -1
		fmt.Println("RtgCancelBet CancelBetTransactionFindOne ", err)
		return resp
	}
	if err == nil {
		resp.Code = 0
		resp.Message = "success"
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}
	// 查找要取消注单的投注账变
	trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Code = 1
		fmt.Println("RtgCancelBet BetTransactionFindOne ", err)
		return resp
	}

	betAmount, err := decimal.NewFromString(trans.Amount)
	if err != nil {
		resp.Code = -1
		fmt.Println("RtgCancelBet NewFromString ", err)
		return resp
	}
	winAmount := decimal.NewFromFloat(req.Amount)
	amount := betAmount.Sub(winAmount)

	gameid := fmt.Sprintf("%d", req.Gameid)
	pid := rtgPlatformIds[gameid]
	ts := ctx.Time()

	//取消投注
	curGame, _ := utils.CacheGameFindOne("rtg", gameid)
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      amount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "rtg",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb, transferId, "", pid, balance, amount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Code = 0
			resp.Message = "success"
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		resp.Code = -1
		fmt.Println("RtgCancelBet.TransactionBetCancel.ERR ", transferId, err)
		return resp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(transferId, 0),
		"bill_no":          transferId,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
	}
	data, _ := helper.JsonMarshal(&record)
	_, err = utils.StreamXAdd("game_record", data)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	resp.Code = 0
	resp.Message = "success"
	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}
