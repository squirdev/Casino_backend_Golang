package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"time"

	"github.com/valyala/fasthttp"
)

var (
	geminiLoc = time.FixedZone("GMT", -4*3600)

	geminiLanguage = map[string]string{
		"zh_CN": "zh-CN", //简体中文
		"en_US": "en",    //英语
		"vi_VN": "vi",    //越南语
		"pt_BR": "pt",    //葡萄牙语
		"th_TH": "th",    //泰语
		"ko_KR": "ko",    //韩语
		"hi_IN": "hi",    //印地语
		"in_ID": "id",    //印尼语
	}
)

func geminiKeyG() string {
	ts := time.Now().In(geminiLoc)
	keyG := fmt.Sprintf("%02d%02d%d", ts.Year()%100, int(ts.Month()), ts.Day())
	keyG += utils.SubPlatConfig.GEMINI.AgentID
	return utils.MD5Hash(keyG)
}

type single_gemini_t struct{}

// 试玩游戏启动
func (single_gemini_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_gemini_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_gemini_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	ip := args["ip"]
	code := args["gamecode"]
	gameProvider := "gemini"
	gamecategory := "hashes"
	lang := geminiLanguage[args["lang"]]

	config, curNode := utils.GetPlatConfig(args["uid"], "gemini", code)
	token := utils.GenVenuePlayerId(curNode, args["phone"])
	queryString := fmt.Sprintf("category=%s&user_ip=%s&locale=%s", gamecategory, ip, lang)

	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": fmt.Sprintf("Bearer %s", config.GEMINI.AgentKey),
	}

	requestURI := fmt.Sprintf("%s/v5/%s/player/login/%s/%s/%s?%s", config.GEMINI.API, config.GEMINI.AgentID, token, gameProvider, code, queryString)
	statusCode, body, err := utils.HttpGetHeaderWithPushLog(args["username"], "GEMINI", requestURI, headers)
	ctx.Logger().Printf("gemini.Launch.curNode=%d, requestURI=%s, status=%d, res=%s err=%v\n",
		curNode, requestURI, statusCode, string(body), err)
	if err != nil {
		return "", errors.New("platform login error")
	}

	if statusCode != fasthttp.StatusOK {
		return "", errors.New("platform login error")
	}

	rsp := GeminiLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		ctx.Logger().Printf("gemini.Launch.Unmarshal.ERR %v\n", err)
		return "", errors.New("format error")
	}

	if rsp.Code == 0 {
		return rsp.LoginUrl, nil
	}

	return "", errors.New("platform login error")
}

func GeminiBalance(ctx *fasthttp.RequestCtx) GeminiBalanceRsp {

	rsp := GeminiBalanceRsp{
		Code:    0,
		Message: "Success",
	}

	player := ctx.UserValue("player").(string)
	playerId := utils.ParsePlayerId(player)
	result, err := utils.Balance(utils.BalanceFd{
		Phone: playerId,
	})
	if err != nil {
		ctx.Logger().Printf("GeminiBalance.Rsp err= %s %v\n", player, err)
	}

	rsp.Player = player
	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.Code = 4
		rsp.Message = "player frozen"
		return rsp
	case utils.InternalError:
		rsp.Code = 7
		rsp.Message = "internal error"
		return rsp
	default:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	}
}

func GeminiBet(ctx *fasthttp.RequestCtx) GeminiBetRsp {

	rsp := GeminiBetRsp{
		Code:    0,
		Message: "Success",
	}

	req := GeminiBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiBet.JsonUnmarshal.ERR %v\n", err)
		return rsp
	}

	ctx.Logger().Printf("GeminiBet.Req=%v\n", string(ctx.PostBody()))
	rsp.Player = req.Player
	betAmount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiBet.BetAmount.ERR %s %v\n", req.BetNum, err)
		return rsp
	}

	playerId := utils.ParsePlayerId(req.Player)
	result, err := utils.Bet(utils.BetFd{
		Phone:       playerId,
		Amount:      betAmount,
		Provider:    "gemini",
		GameId:      req.Channel,
		BillNo:      req.BetNum,
		OperationNo: req.ApiId,
		Time:        time.Now(),
	})
	if err != nil {
		ctx.Logger().Printf("GeminiBet.Rsp err= %s %v\n", req.BetNum, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.Code = 4
		rsp.Message = "player frozen"
		return rsp
	case utils.InsufficientBalance:
		rsp.Code = 1
		rsp.Message = "insufficient balance"
		return rsp
	case utils.GameNotFound, utils.InternalError, utils.InvalidParameter:
		rsp.Code = 7
		rsp.Message = "internal error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	default:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	}
}

func GeminiCancelBet(ctx *fasthttp.RequestCtx) GeminiCancelBetRsp {

	rsp := GeminiCancelBetRsp{
		Code:    0,
		Message: "Success",
	}
	req := GeminiCancelBetReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiCancelBet.helper.JsonUnmarshal.err=%v\n", err)
		return rsp
	}

	ctx.Logger().Printf("GeminiCancelBet.Req=%v\n", string(ctx.PostBody()))
	rsp.Player = req.Player
	betAmount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiCancelBet.Amount.ERR %s %v %v\n", req.BetNum, req.Amount, err)
		return rsp
	}

	playerId := utils.ParsePlayerId(req.Player)
	result, err := utils.Cancel(utils.CancelFd{
		Phone:       playerId,
		Amount:      betAmount,
		Provider:    "gemini",
		BillNo:      fmt.Sprintf("%s", req.BetNum),
		OperationNo: fmt.Sprintf("%s", req.ApiId),
		Time:        time.Now(),
	})
	if err != nil {
		ctx.Logger().Printf("GeminiCancelBet.ERR %s %v\n", req.BetNum, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.Code = 4
		rsp.Message = "player frozen"
		return rsp
	case utils.InsufficientBalance:
		rsp.Code = 1
		rsp.Message = "insufficient balance"
		return rsp
	case utils.GameNotFound, utils.RecordNotFound, utils.InternalError, utils.InvalidRemark, utils.InvalidParameter:
		rsp.Code = 7
		rsp.Message = "internal error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	default:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	}
}

func GeminiSettle(ctx *fasthttp.RequestCtx) GeminiSettleRsp {

	rsp := GeminiSettleRsp{
		Code:    0,
		Message: "Success",
	}

	req := GeminiSettleReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.Code = 5
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiSettle.helper.JsonUnmarshal.err=%v\n", err)
		return rsp
	}

	ctx.Logger().Printf("GeminiSettle.Req=%v\n", string(ctx.PostBody()))
	betAmount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiSettle.Amount.ERR %s %v %v\n", req.BetNum, req.Amount, err)
		return rsp
	}

	rsp.Player = req.Player
	playerId := utils.ParsePlayerId(req.Player)
	result, err := utils.Settle(utils.SettleFd{
		Phone:       playerId,
		Amount:      betAmount,
		Provider:    "gemini",
		BillNo:      req.BetNum,
		OperationNo: req.ApiId,
		Time:        time.Now(),
	})
	if err != nil {
		ctx.Logger().Printf("GeminiSettle.err=%s %v\n", req.BetNum, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.Code = 4
		rsp.Message = "player frozen"
		return rsp
	case utils.InsufficientBalance:
		rsp.Code = 1
		rsp.Message = "insufficient balance"
		return rsp
	case utils.GameNotFound, utils.RecordNotFound, utils.InvalidRemark, utils.InternalError, utils.InvalidParameter:
		rsp.Code = 7
		rsp.Message = "internal error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	default:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	}
}

func GeminiCheck(ctx *fasthttp.RequestCtx) GeminiCheckRsp {

	var betTypeClass = map[string]int{
		"bet":    modules.TransactionBet,
		"cancel": modules.TransactionSettledBetCancel,
		"settle": modules.TransactionPayout,
	}

	rsp := GeminiCheckRsp{
		Code:    0,
		Message: "Success",
	}

	operationNo := ctx.UserValue("apiid").(string)
	rsp.ApiId = operationNo

	player := string(ctx.QueryArgs().Peek("player"))
	betNum := string(ctx.QueryArgs().Peek("bet_num"))
	bet_type := string(ctx.QueryArgs().Peek("type"))
	//provider := string(ctx.QueryArgs().Peek("provider"))

	ctx.Logger().Printf("GeminiCheck.Req=%v\n", ctx.QueryArgs().String())
	playerId := utils.ParsePlayerId(player)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Code = 2
		rsp.Message = "Token expired"
		ctx.Logger().Printf("GeminiCheck.MemberFind.Failed %s %s %s %v\n", betNum, player, mb.Phone, err)
		return rsp
	}

	cashType, ok := betTypeClass[bet_type]
	if !ok {
		cashType = modules.TransactionBet
	}

	billNo := fmt.Sprintf("%s", betNum)
	_, err = utils.TransactionMapFindOne(cashType, mb.Uid, billNo, operationNo, modules.GeminiSlot, 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Code = 7
		rsp.Message = "Other error"
		return rsp
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		rsp.Code = 0
		rsp.Message = "Round not found"
		return rsp
	}

	return rsp
}

func GeminiJackpot(ctx *fasthttp.RequestCtx) GeminiJackpotRsp {

	rsp := GeminiJackpotRsp{
		Code:    0,
		Message: "Success",
	}
	req := GeminiJackpotReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiJackpot.helper.JsonUnmarshal.err=%v\n", err)
		return rsp
	}

	ctx.Logger().Printf("GeminiJackpot.Req=%v\n", string(ctx.PostBody()))
	rsp.Player = req.Player
	betAmount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiJackpot.Amount.ERR %s %v %v\n", req.BetNum, req.Amount, err)
		return rsp
	}

	playerId := utils.ParsePlayerId(req.Player)
	result, err := utils.Jackpot(utils.JackpotFd{
		Phone:       playerId,
		Amount:      betAmount,
		Provider:    "gemini",
		GameId:      req.Channel,
		BillNo:      req.BetNum,
		OperationNo: req.ApiId,
		Time:        time.Now(),
	})
	if err != nil {
		ctx.Logger().Printf("GeminiJackpot.err= %s %v\n", req.BetNum, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.Code = 4
		rsp.Message = "player frozen"
		return rsp
	case utils.InsufficientBalance:
		rsp.Code = 1
		rsp.Message = "insufficient balance"
		return rsp
	case utils.GameNotFound, utils.RecordNotFound, utils.InvalidRemark, utils.InternalError, utils.InvalidParameter:
		rsp.Code = 7
		rsp.Message = "internal error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	default:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	}
}

// 此 API 為 provider = "gemini_marble_regulated" 專用
func GeminiTableStatus(ctx *fasthttp.RequestCtx) GeminiTableStatusRsp {

	rsp := GeminiTableStatusRsp{
		Code:    0,
		Message: "Success",
	}

	req := GeminiTableStatusReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiTableStatus.helper.JsonUnmarshal.err=%v\n", err)
		return rsp
	}

	ctx.Logger().Printf("GeminiBet.GeminiBetReq=%v\n", string(ctx.PostBody()))
	return rsp
}

func GeminiReSettle(ctx *fasthttp.RequestCtx) GeminiReSettleRsp {

	rsp := GeminiReSettleRsp{
		Code:    0,
		Message: "Success",
	}
	req := GeminiReSettleReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		rsp.Code = 5
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiResettle.helper.JsonUnmarshal.err=%v\n", err)
		return rsp
	}

	ctx.Logger().Printf("GeminiResettle.Req=%v\n", string(ctx.PostBody()))
	rsp.Player = req.Player
	betAmount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		rsp.Code = 7
		rsp.Message = "Other error"
		ctx.Logger().Printf("GeminiResettle.Amount.ERR %s %v %v\n", req.BetNum, req.Amount, err)
		return rsp
	}

	playerId := utils.ParsePlayerId(req.Player)
	result, err := utils.ReSettle(utils.ReSettleFd{
		Phone:       playerId,
		Amount:      betAmount,
		Provider:    "gemini",
		BillNo:      req.BetNum,
		OperationNo: req.ApiId,
		Time:        time.Now(),
	})
	if err != nil {
		ctx.Logger().Printf("GeminiResettle.err=%s %v\n", req.BetNum, err)
	}

	switch result.Code {
	case utils.PlayerNotFound, utils.PlayerFrozen:
		rsp.Code = 4
		rsp.Message = "player frozen"
		return rsp
	case utils.InsufficientBalance:
		rsp.Code = 1
		rsp.Message = "insufficient balance"
		return rsp
	case utils.GameNotFound, utils.RecordNotFound, utils.InvalidRemark, utils.InternalError, utils.InvalidParameter:
		rsp.Code = 7
		rsp.Message = "internal error"
		return rsp
	case utils.RecordAlreadyExists:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	default:
		rsp.Balance = result.Balance.Truncate(2).String()
		return rsp
	}
}
