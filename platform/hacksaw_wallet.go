package platform

import (
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/valyala/fasthttp/fasthttpproxy"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	hacksawLanguage = map[string]string{
		"zh_CN": "zh", //简体中文
		"en_US": "en", //英语
		"vi_VN": "vi", //越南语
		"pt_BR": "pt", //葡萄牙语
		"th_TH": "th", //泰语
		"ko_KR": "ko", //韩语
		"hi_IN": "",   //印地语
		"in_ID": "",   //印尼语
	}
	hacksawLoc = time.FixedZone("GMT", -4*3600)

	//apiTimeOut = time.Second * 20
	//fc         = &fasthttp.Client{
	//	MaxConnsPerHost: 60000,
	//	TLSConfig:       &tls.Config{InsecureSkipVerify: true},
	//	ReadTimeout:     apiTimeOut,
	//	WriteTimeout:    apiTimeOut,
	//}
)

type single_hacksaw_t struct{}

func (single_hacksaw_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_hacksaw_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_hacksaw_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "hacksaw", gameCode)
	//gType, ok := hacksawGameTypes[gameCode]
	//if !ok {
	//	return "", errors.New("hacksaw platform login error")
	//}
	gameplat := "mobile"
	if args["deviceType"] == "1" {
		gameplat = "desktop"
	}

	language := args["lang"]
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])
	//password := utils.MD5Hash(playerID)
	params := map[string]string{
		"username": config.HACKSAW.Username,
		"password": config.HACKSAW.Password,
		"channel":  gameplat,
		"gameid":   gameCode,
		"partner":  config.HACKSAW.Partner,
		"language": hacksawLanguage[language],
		"mode":     "live",
		"token":    playerID,
		"currency": "PHP",
		"lobbyurl": utils.Cfg.LobbyUrl,
	}

	requestURI := fmt.Sprintf("%s/api/v1/partner/%s/backendLaunch", config.HACKSAW.API, config.HACKSAW.Partner)
	headers := map[string]string{
		"Content-Type": "application/json",
		//"cache-control": "no-cache",
	}
	//requestBody := []byte(utils.ParamEncode(params))
	requestBody, err := helper.JsonMarshal(params)
	fc.Dial = fasthttpproxy.FasthttpHTTPDialer(utils.Socket5)
	body, statusCode, err := helper.HttpProxyTimeout(fc, requestBody, "POST", requestURI, headers, apiTimeOut)

	ctx.Logger().Printf("hacksaw.Launch.requestURI=%v,body=%v,statusCode=%v, res=%v, err=%v\n",
		requestURI, string(requestBody), statusCode, strings.ReplaceAll(strings.ReplaceAll(string(body), "\n", " "), "\r", ";"), err)
	if err != nil {
		return "", errors.New("platform login error")
	}

	if statusCode != fasthttp.StatusOK {
		return "", errors.New("hacksaw platform login error")
	}

	rsp := HacksawLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		ctx.Logger().Printf("hacksaw.Launch.Unmarshal.ERR", err)
		return "", errors.New("format error")
	}

	if rsp.StatusCode == 0 {
		return rsp.Url, nil
	}

	return "", errors.New("platform login error")
}

func HacksawAction(ctx *fasthttp.RequestCtx) interface{} {

	rsp := HacksawBaseResponse{}

	baseReq := HacksawBaseRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &baseReq)
	if err != nil {
		fmt.Println("HacksawAction.JsonUnmarshal.ERR", err)
		return baseReq
	}

	action := baseReq.Action
	switch action {
	case "Authenticate":
		return HacksawAuth(ctx)
	case "Balance":
		return HacksawBalance(ctx)
	case "Bet":
		return HacksawBet(ctx)
	case "Win":
		return HacksawSettle(ctx)
	case "Rollback":
		return HacksawCancelBet(ctx)
	case "EndSession":
		return HacksawEndSession(ctx)
	case "PromoPayout":
		return HacksawPromo(ctx)
	default:
	}

	rsp.StatusCode = 12
	rsp.StatusMessage = "Unknown action."
	return rsp
}

func HacksawAuth(ctx *fasthttp.RequestCtx) HacksawAuthRsp {

	rsp := HacksawAuthRsp{
		StatusCode:    0,
		StatusMessage: "Success",
	}
	req := HacksawAuthReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.StatusCode = 11
		rsp.StatusMessage = "Other error"
		fmt.Println("HacksawAuth.JsonUnmarshal.ERR", err)
		return rsp
	}

	fmt.Println("HacksawAuth.Req", string(ctx.PostBody()))
	playerId := utils.ParsePlayerId(req.Token)
	result, err := utils.Balance(utils.BalanceFd{
		Phone: playerId,
	})
	if err != nil {
		ctx.Logger().Printf("HacksawAuth.ERR %s %v\n", req.Token, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.StatusCode = 2
		rsp.StatusMessage = "player not found"
		return rsp
	case utils.InternalError:
		rsp.StatusCode = 11
		rsp.StatusMessage = "internal error"
		return rsp
	default:
		rsp.ExternalPlayerId = req.Token
		rsp.Name = result.Member.NickName
		rsp.AccountCurrency = "PHP"
		rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
		return rsp
	}
}

func HacksawBalance(ctx *fasthttp.RequestCtx) HacksawBalanceRsp {

	rsp := HacksawBalanceRsp{
		StatusCode:    0,
		StatusMessage: "Success",
	}
	req := HacksawBalanceReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.StatusCode = 11
		rsp.StatusMessage = "Other error"
		fmt.Println("HacksawBalance.JsonUnmarshal.ERR", err)
		return rsp
	}

	fmt.Println("HacksawBalance.Req", string(ctx.PostBody()))
	playerId := utils.ParsePlayerId(req.ExternalPlayerId)
	result, err := utils.Balance(utils.BalanceFd{
		Phone: playerId,
	})
	if err != nil {
		ctx.Logger().Printf("HacksawBalance.ERR %s %v\n", req.ExternalPlayerId, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.StatusCode = 2
		rsp.StatusMessage = "player not found"
		return rsp
	case utils.InternalError:
		rsp.StatusCode = 11
		rsp.StatusMessage = "internal error"
		return rsp
	default:
		rsp.AccountCurrency = "PHP"
		rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
		return rsp
	}
}

func HacksawBet(ctx *fasthttp.RequestCtx) HacksawBetRsp {

	rsp := HacksawBetRsp{
		StatusCode:    0,
		StatusMessage: "Success",
	}
	req := HacksawBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.StatusCode = 1
		rsp.StatusMessage = "Other error"
		fmt.Println("HacksawBet.JsonUnmarshal.ERR", err)
		return rsp
	}

	ctx.Logger().Printf("HacksawBet.BetReq=%v\n", string(ctx.PostBody()))
	rsp.ExternalTransactionId = fmt.Sprintf("%d", req.TransactionId)
	mb, err := utils.MemberFindOne(req.ExternalPlayerId[4:])
	if err != nil || mb.State != 0 {
		rsp.StatusCode = 2
		rsp.StatusMessage = "Invalid username."
		ctx.Logger().Printf("HacksawBet.MemberFind.ERR %s %v\n", req.RoundId, err)
		return rsp
	}

	betAmount := decimal.NewFromInt(req.Amount)
	betAmount = betAmount.Abs().Div(utils.Hundred)
	playerId := utils.ParsePlayerId(req.ExternalPlayerId)
	result, err := utils.Bet(utils.BetFd{
		Phone:       playerId,
		Amount:      betAmount,
		Provider:    "hacksaw",
		GameId:      fmt.Sprintf("%v", req.GameId),
		BillNo:      fmt.Sprintf("%d", req.RoundId),
		OperationNo: fmt.Sprintf("%v", req.TransactionId),
		Time:        time.Now(),
	})
	if err != nil {
		ctx.Logger().Printf("HacksawBet.ERR %s %v\n", req.RoundId, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.StatusCode = 3
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.InsufficientBalance:
		rsp.StatusCode = 3
		rsp.StatusMessage = "Your Cash Balance not enough."
		return rsp
	case utils.GameNotFound, utils.InternalError, utils.InvalidParameter:
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
		return rsp
	default:
		rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
		return rsp
	}
}

func HacksawCancelBet(ctx *fasthttp.RequestCtx) HacksawCancelBetRsp {

	rsp := HacksawCancelBetRsp{
		StatusCode:    0,
		StatusMessage: "Success",
	}
	req := HacksawCancelBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.StatusCode = 1
		rsp.StatusMessage = "Other error"
		ctx.Logger().Printf("HacksawCancelBet.Unmarshal.err=%v\n", err)
		return rsp
	}

	ctx.Logger().Printf("HacksawCancelBet.Req=%v\n", string(ctx.PostBody()))

	now := time.Now()
	betAmount := decimal.NewFromInt(req.Amount) // 投注金额
	betAmount = betAmount.Abs().Div(utils.Hundred)
	billNo := fmt.Sprintf("%d", req.RoundId)
	operationNo := fmt.Sprintf("%d", req.RolledBackTransactionId)
	rsp.ExternalTransactionId = fmt.Sprintf("%d", req.TransactionId)

	playerId := utils.ParsePlayerId(req.ExternalPlayerId)
	result, err := utils.Cancel(utils.CancelFd{
		Phone:       playerId,
		Amount:      betAmount,
		Provider:    "hacksaw",
		BillNo:      billNo,
		OperationNo: operationNo,
		Time:        now,
	})
	if err != nil {
		ctx.Logger().Printf("HacksawCancelBet.ERR %s %v\n", billNo, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.StatusCode = 3
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.InsufficientBalance:
		rsp.StatusCode = 3
		rsp.StatusMessage = "Your Cash Balance not enough."
		return rsp
	case utils.GameNotFound, utils.InternalError, utils.InvalidParameter:
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.RecordNotFound:
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
		return rsp
	default:
		rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
	}

	record := map[string]interface{}{
		"prefix":           utils.Prefix,
		"bill_no_hash":     utils.Xxhash(billNo, 0),
		"bill_no":          billNo,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       now.UnixMilli(),
	}

	bytes, _ := helper.JsonMarshal(record)
	_, _ = utils.StreamXAdd("game_record", bytes)

	return rsp
}

func HacksawSettle(ctx *fasthttp.RequestCtx) HacksawSettleRsp {

	rsp := HacksawSettleRsp{
		StatusCode:    0,
		StatusMessage: "Success",
	}

	req := HacksawSettleReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("HacksawSettle.JsonUnmarshal.err=%v\n", err)
		rsp.StatusCode = 1
		rsp.StatusMessage = "Other error"
		return rsp
	}

	ctx.Logger().Printf("HacksawSettle.BetReq=%v\n", string(ctx.PostBody()))

	now := time.Now()
	winAmount := decimal.NewFromInt(req.Amount)
	winAmount = winAmount.Div(utils.Hundred)
	billNo := fmt.Sprintf("%d", req.RoundId)
	rsp.ExternalTransactionId = fmt.Sprintf("%d", req.TransactionId)

	playerId := utils.ParsePlayerId(req.ExternalPlayerId)
	result, err := utils.Settle(utils.SettleFd{
		Phone:       playerId,
		Amount:      winAmount,
		Provider:    "hacksaw",
		BillNo:      billNo,
		OperationNo: fmt.Sprintf("%v", req.TransactionId),
		Time:        now,
	})
	if err != nil {
		ctx.Logger().Printf("HacksawSettle.ERR %s %v\n", billNo, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.StatusCode = 3
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.InsufficientBalance:
		rsp.StatusCode = 3
		rsp.StatusMessage = "Your Cash Balance not enough."
		return rsp
	case utils.GameNotFound, utils.InternalError, utils.InvalidParameter:
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.RecordNotFound:
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
		return rsp
	default:
	}

	rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
	netAmount := winAmount.Sub(result.BetAmount)
	domain, _ := utils.GetLoginDomain(result.Member.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		PlatformBillNo: billNo,
		PlatformId:     result.Game.PlatformId,
		PlatformName:   "hacksaw",
		PlayerName:     req.ExternalPlayerId,
		Uid:            result.Member.Uid,
		Prefix:         utils.Prefix,
		Username:       result.Member.Username,
		Phone:          result.Member.Phone,
		ParentUid:      result.Member.ParentUid,
		ParentName:     result.Member.ParentName,
		GameClass:      result.Game.GameType,
		GameName:       result.Game.EnName,
		GameCode:       result.Game.GameId,
		RoundId:        billNo,
		BetAmount:      result.BetAmount.String(),
		ValidBetAmount: result.BetAmount.String(),
		NetAmount:      netAmount.String(),
		BetTime:        now.UnixMilli(),
		State:          1,
		Tester:         result.Member.Tester,
		SettleTime:     now.UnixMilli(),
		Detail:         "[]",
		CreatedAt:      now.UnixMilli(),
		UpdatedAt:      now.UnixMilli(),
		MongoRecordId:  0,
		PayoutAmount:   winAmount.String(),
		ShopId:         uint64(result.Member.Sid),
		Domain:         domain,
		Node:           utils.GetOrderGameNode("hacksaw", result.Member.Uid, result.Game.GameId),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	_, _ = utils.StreamXAdd("game_record", bytes)

	rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
	return rsp
}

func HacksawPromo(ctx *fasthttp.RequestCtx) HacksawPromoRsp {

	rsp := HacksawPromoRsp{
		StatusCode:    0,
		StatusMessage: "Success",
	}

	req := HacksawPromoReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("HacksawPromo.JsonUnmarshal.err=%v\n", err)
		rsp.StatusCode = 1
		rsp.StatusMessage = "Other error"
		return rsp
	}

	ctx.Logger().Printf("HacksawPromo.BetReq=%v\n", string(ctx.PostBody()))

	now := time.Now()
	gameId := "1001"
	betAmount := decimal.Zero // 投注金额
	winAmount := decimal.NewFromInt(req.Amount)
	winAmount = winAmount.Div(utils.Hundred)
	winAmount = winAmount.Div(utils.Hundred)
	billNo := fmt.Sprintf("%d", req.PromoPayoutId)
	operationNo := fmt.Sprintf("%d", req.PromotionId)
	rsp.ExternalTransactionId = fmt.Sprintf("%d", req.PromoPayoutId)

	playerId := utils.ParsePlayerId(req.ExternalPlayerId)
	result, err := utils.Jackpot(utils.JackpotFd{
		Phone:       playerId,
		Amount:      winAmount,
		Provider:    "hacksaw",
		GameId:      gameId, //默认挂一个游戏 Platinum Scratch
		BillNo:      billNo,
		OperationNo: operationNo,
		Time:        now,
	})
	if err != nil {
		ctx.Logger().Printf("HacksawPromo.err %s %v \n", billNo, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.StatusCode = 3
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.InsufficientBalance:
		rsp.StatusCode = 3
		rsp.StatusMessage = "Your Cash Balance not enough."
		return rsp
	case utils.GameNotFound, utils.InternalError, utils.InvalidParameter:
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.RecordNotFound:
		rsp.StatusMessage = "Other error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
		return rsp
	default:
	}

	domain, _ := utils.GetLoginDomain(result.Member.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		PlatformBillNo: billNo,
		PlatformId:     modules.HacksawSlot,
		PlatformName:   "hacksaw",
		PlayerName:     req.ExternalPlayerId,
		Uid:            result.Member.Uid,
		Prefix:         utils.Prefix,
		Username:       result.Member.Username,
		Phone:          result.Member.Phone,
		ParentUid:      result.Member.ParentUid,
		ParentName:     result.Member.ParentName,
		GameClass:      result.Game.GameType,
		GameName:       result.Game.EnName,
		GameCode:       gameId,
		RoundId:        billNo,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		NetAmount:      winAmount.String(),
		BetTime:        now.UnixMilli(),
		State:          1,
		Tester:         result.Member.Tester,
		SettleTime:     now.UnixMilli(),
		Detail:         "[]",
		CreatedAt:      now.UnixMilli(),
		UpdatedAt:      now.UnixMilli(),
		MongoRecordId:  0,
		Domain:         domain,
		ShopId:         uint64(result.Member.Sid),
		Node:           utils.GetOrderGameNode("hacksaw", result.Member.Uid, gameId),
	}

	bytes, _ := helper.JsonMarshal(gm)
	_, _ = utils.StreamXAdd("game_record", bytes)

	rsp.AccountBalance = result.Balance.Mul(utils.Hundred).IntPart()
	return rsp
}

func HacksawEndSession(ctx *fasthttp.RequestCtx) HacksawEndSessionRsp {

	rsp := HacksawEndSessionRsp{
		StatusCode:    0,
		StatusMessage: "Success",
	}

	req := HacksawEndSessionReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("HacksawEndSession.JsonUnmarshal.err=%v\n", err)
		rsp.StatusCode = 1
		rsp.StatusMessage = "Other error"
		return rsp
	}

	ctx.Logger().Printf("HacksawEndSession.Req %v\n", string(ctx.PostBody()))

	//playerId := utils.ParsePlayerId(req.ExternalPlayerId)
	//mb, err := utils.MemberFindOne(playerId)
	//if err != nil || mb.State != 0 {
	//	ctx.Logger().Printf("HacksawEndSession.MemberFindOne.err=%v, mb.State=%v\n", err, mb.State)
	//	rsp.StatusCode = 2
	//	rsp.StatusMessage = "Invalid username."
	//	return rsp
	//}

	//无其他逻辑

	return rsp

}
