package platform

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"strconv"
	"strings"
	"time"

	"github.com/bytedance/sonic"
	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

type single_panda_t struct{}

// 试玩游戏启动
func (single_panda_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}
func (single_panda_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

// Launch 发起游戏启动请求
func (that single_panda_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	lang, ok := args["lang"]
	if !ok || lang == "" {
		return "", errors.New("lang is required")
	}

	// 获取配置
	config, curNode := utils.GetPlatConfig(args["uid"], "panda", gameCode)
	playerID := utils.GenSpecialVenuePlayerId(curNode, "A", args["uid"])

	mid := config.Panda.Mid
	secret := config.Panda.Secret
	apiAddress := config.Panda.API

	// 获取时间戳（UTC，秒级）
	ts := strconv.FormatInt(time.Now().UTC().Unix(), 10)
	// 构造请求参数
	params := map[string]interface{}{
		"client_ip": args["ip"],
		"currency":  "PHP",
		"game_code": gameCode,
		"lang":      "en",
		"user_id":   playerID,
		"username":  playerID,
		"version":   "1.1",
	}

	// 生成签名
	sign, body, err := generateSignature(params, mid, secret, ts)
	if err != nil {
		return "", fmt.Errorf("failed to generate signature: %v", err)
	}

	// 构造请求 URL
	url := fmt.Sprintf("%s/game/start?mid=%s&ts=%s&sign=%s", apiAddress, mid, ts, sign)

	// 设置请求头
	headers := map[string]string{
		"Content-Type": "application/json",
	}
	// 发送 POST 请求
	statusCode, respBody, err := utils.HttpPostWithPushLog(body, args["username"], "Panda", url, headers)
	ctx.Logger().Printf("panda.Launch.curNode=%d, launchAPI=%v,body=%v,statusCode=%v,res=%v, err=%v\n",
		curNode, url, string(body), statusCode, string(respBody), err)
	if err != nil {
		fmt.Println(err)
		return "", errors.New("platform login error")
	}

	// 检查响应状态码
	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("panda.Launch.StatusCode.ERR: %d, body: %s", statusCode, string(respBody))
	}

	// 解析响应
	var pandaRsp PandaRsp
	if err = helper.JsonUnmarshal(respBody, &pandaRsp); err != nil {
		return "", fmt.Errorf("panda.Launch.Unmarshal.ERR: %v", err)
	}

	// 检查 API 响应代码
	if pandaRsp.Code != 0 {
		return "", fmt.Errorf("panda.Launch.Code.ERR: code=%d, msg=%s", pandaRsp.Code, pandaRsp.Msg)
	}

	return pandaRsp.Data.GameURL, nil
}

func generateSignature(params map[string]interface{}, mid, secret, ts string) (string, []byte, error) {

	// POST 请求：直接序列化 params，无需排序
	paramBytes, err := sonic.Marshal(params)
	if err != nil {
		return "", nil, fmt.Errorf("marshal params: %v", err)
	}
	paramString := string(paramBytes)

	// 拼接 mid 和 ts
	midTsStr := fmt.Sprintf("{\"mid\":\"%v\",\"ts\":\"%v\"}", mid, ts)
	// 最终字符串
	finalString := paramString + midTsStr

	// 计算 HMAC-SHA256 签名
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(finalString))
	signature := hex.EncodeToString(h.Sum(nil))

	return signature, paramBytes, nil
}

func verifySignature(body []byte, mid, secret, ts, sign string) (bool, error) {

	finalString := string(body) + `{"mid":"` + mid + `","ts":"` + ts + `"}`

	// 计算 HMAC-SHA256
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(finalString))
	calculatedSign := hex.EncodeToString(h.Sum(nil))

	// 比较签名
	return calculatedSign == sign, nil
}

type pandaBalanceReq struct {
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
}

// GetBalance 处理 /balance 回调请求
func PandaGetBalance(ctx *fasthttp.RequestCtx) PandaBalanceRsp {

	resp := pandaCheckByCb(ctx, "PandaGetBalance")
	if resp.Code > 0 {
		return resp
	}

	resp.Code = 3004
	resp.Msg = "invalid user_id"
	// 解析 POST Body

	var params pandaBalanceReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &params); err != nil {
		return resp
	}

	// 验证必填参数
	if params.UserID == "" {
		return resp
	}
	if params.Currency == "" {
		return resp
	}

	// 查询用户信息
	playerId := utils.ParseSpecialPlayerId(params.UserID, "A")
	mb, err := utils.MemberFindOneByUID(playerId)
	if err != nil || mb.State != 0 {
		resp.Msg = "invalid user_id"
		return resp
	}

	// 查询余额
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Code = 3005
		resp.Msg = "failed to query balance"
		return resp
	}

	// 格式化余额（保留两位小数）
	balanceStr := balance.Truncate(2).String()

	// 构造响应
	return PandaBalanceRsp{
		Code: 0,
		Msg:  "",
		Data: PandaBalanceRspData{
			Balance: PandaBalance{
				UserID:   params.UserID,
				Currency: params.Currency,
				Amount:   balanceStr,
			},
		},
	}
}

// Debit 处理 /debit 回调请求
func PandaDebit(ctx *fasthttp.RequestCtx) PandaBalanceRsp {

	res := pandaCheckByCb(ctx, "PandaDebit")
	if res.Code > 0 {
		return res
	}

	// 解析 POST Body
	var params PandaDebitParams
	if err := helper.JsonUnmarshal(ctx.PostBody(), &params); err != nil {
		return PandaBalanceRsp{
			Code: 3003,
			Msg:  fmt.Sprintf("failed to unmarshal request body: %v", err),
		}
	}

	// 解析金额
	amount, err := decimal.NewFromString(params.Amount)
	if err != nil || amount.IsNegative() {
		return PandaBalanceRsp{
			Code: 3014,
			Msg:  "invalid amount",
		}
	}

	// 查询用户信息
	playerId := utils.ParseSpecialPlayerId(params.UserID, "A")
	mb, err := utils.MemberFindOneByUID(playerId)
	if err != nil || mb.State != 0 {
		return PandaBalanceRsp{
			Code: 3015,
			Msg:  "invalid user_id",
		}
	}

	// 查询余额
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		return PandaBalanceRsp{
			Code: 3016,
			Msg:  "failed to query balance",
		}
	}

	// 检查余额是否足够
	if balance.LessThan(amount) {
		return PandaBalanceRsp{
			Code: 3202,
			Msg:  "player balance not enough",
		}
	}
	billNo := fmt.Sprintf("%v_%v", params.RoundID, mb.Uid)
	operationNo := params.BizID

	g, err := utils.CacheGameFindOne("panda", params.GameCode)
	if err != nil {
		ctx.Logger().Printf("PandaDebit.CacheGameFindOne err:%v\n", err)
		return PandaBalanceRsp{
			Code: 3001,
			Msg:  "internal error",
		}
	}

	{
		trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, operationNo, g.PlatformId, 1)
		if err == nil {
			// 重复请求，返回之前的结果
			balanceAfter, _ := decimal.NewFromString(trans.AfterAmount)
			ctx.Logger().Printf("Debit: repeated request, biz_id=%s, user_id=%s, balance_after=%s", params.BizID, params.UserID, balanceAfter.String())
			return PandaBalanceRsp{
				Code: 0,
				Msg:  "",
				Data: PandaBalanceRspData{
					Balance: PandaBalance{
						UserID:   params.UserID,
						Currency: params.Currency,
						Amount:   balanceAfter.Truncate(2).String(),
					},
				},
			}
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return PandaBalanceRsp{
				Code: 3017,
				Msg:  fmt.Sprintf("failed to check transaction: %v", err),
			}
		}
	}

	// 执行扣款（事务性）
	tsUnix := utils.UTCUnixMilli(ctx)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  g.PlatformId,
		Amount:      amount,
		CreatedAt:   tsUnix,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "panda",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, billNo, operationNo, "", g.PlatformId, balance, amount, tsUnix, 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("PandaDebit.TransactionSub.ERR %s %v\n", billNo, err)
			return PandaBalanceRsp{
				Code: 0,
				Msg:  "",
				Data: PandaBalanceRspData{
					Balance: PandaBalance{
						UserID:   params.UserID,
						Currency: params.Currency,
						Amount:   balance.Truncate(2).String(),
					},
				},
			}
		}
		return PandaBalanceRsp{
			Code: 3018,
			Msg:  fmt.Sprintf("failed to execute transaction: %v", err),
		}
	}

	// 计算扣款后余额
	balanceAfter := balance.Sub(amount)

	// 构造响应
	return PandaBalanceRsp{
		Code: 0,
		Msg:  "",
		Data: PandaBalanceRspData{
			Balance: PandaBalance{
				UserID:   params.UserID,
				Currency: params.Currency,
				Amount:   balanceAfter.Truncate(2).String(),
			},
		},
	}
}

// 处理/credit_n_settle
func PandaCreditAndSettle(ctx *fasthttp.RequestCtx) PandaBalanceRsp {

	res := pandaCheckByCb(ctx, "PandaCreditAndSettle")
	if res.Code > 0 {
		return res
	}

	ts := string(ctx.QueryArgs().Peek("ts"))
	seconds, _ := strconv.ParseInt(ts, 10, 64)
	milliseconds := seconds * 1000

	// 解析 POST Body
	var params PandaCreditAndSettleParams
	if err := helper.JsonUnmarshal(ctx.PostBody(), &params); err != nil {
		return PandaBalanceRsp{
			Code: 3003,
			Msg:  fmt.Sprintf("failed to unmarshal request body: %v", err),
		}
	}

	// 查询用户信息
	playerId := utils.ParseSpecialPlayerId(params.UserID, "A")
	mb, err := utils.MemberFindOneByUID(playerId)
	if err != nil || mb.State != 0 {
		return PandaBalanceRsp{
			Code: 3015,
			Msg:  "invalid user_id",
		}
	}

	// 查询余额
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		return PandaBalanceRsp{
			Code: 3016,
			Msg:  "failed to query balance",
		}
	}
	billNo := fmt.Sprintf("%v_%v", params.RoundID, mb.Uid)
	operationNo := params.BizID

	g, err := utils.CacheGameFindOne("panda", params.GameCode)
	if err != nil {
		ctx.Logger().Printf("PandaDebit.CacheGameFindOne err:%v\n", err)
		return PandaBalanceRsp{
			Code: 3001,
			Msg:  "internal error",
		}
	}

	{
		_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, billNo, operationNo, g.PlatformId, 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger().Printf("PandaCreditAndSettle.TransactionMapFindOne err:%v\n", err)
			return PandaBalanceRsp{
				Code: 3016,
				Msg:  "invalid",
			}
		}

		if err == nil {
			return PandaBalanceRsp{
				Code: 3016,
				Msg:  "invalid",
			}
		}
	}

	payout, err := decimal.NewFromString(params.PayOut)
	if err != nil {
		payout = decimal.Zero
	}

	ts1 := utils.UTCUnixMilli(ctx)
	if payout.GreaterThan(decimal.Zero) {
		transArg := utils.TransactionArg{
			BillNo:      billNo,
			OperationNo: operationNo,
			PlatformID:  g.PlatformId,
			Amount:      payout.Abs(),
			CreatedAt:   milliseconds,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(g),
			Provider:    "panda",
			CashType:    modules.TransactionPayout,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionSettleExecWithMap(mb, billNo, operationNo, "", g.PlatformId, balance, payout.Abs(), milliseconds, 1)
		if err != nil {
			ctx.Logger().Printf("PandaCreditAndSettle.TransactionPayout.ERR %s %v\n", billNo, err)
			return PandaBalanceRsp{
				Code: 3016,
				Msg:  "BET_ALREADY_Result",
			}
		}
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	betAmount, err := decimal.NewFromString(params.BetAmount)
	if err != nil {
		ctx.Logger().Printf("PandaCreditAndSettle.PandaBetAmount err:%v\n", err)
		return PandaBalanceRsp{
			Code: 3016,
			Msg:  "BET_ALREADY_Result",
		}
	}

	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		PlatformBillNo: billNo,
		RoundId:        billNo,
		PlatformId:     g.PlatformId,
		PlatformName:   g.PlatformName,
		PlayerName:     params.UserID,
		Detail:         "[]",
		GameName:       params.GameName,
		GameCode:       params.GameCode,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts1,
		UpdatedAt:      ts1,
		GameClass:      g.GameType,
		BetAmount:      params.BetAmount,
		ValidBetAmount: params.ActualBetAmount,
		NetAmount:      payout.Sub(betAmount).String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        milliseconds,
		SettleTime:     milliseconds,
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode(g.PlatformName, mb.Uid, params.GameCode),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 查询余额
	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		return PandaBalanceRsp{
			Code: 3016,
			Msg:  "failed to query balance",
		}
	}

	return PandaBalanceRsp{
		Code: 0,
		Msg:  "",
		Data: PandaBalanceRspData{
			Balance: PandaBalance{
				UserID:   params.UserID,
				Currency: params.Currency,
				Amount:   balance.Truncate(2).String(),
			},
		},
	}
}

// 处理 error_notify
func PandaErrorNotify(ctx *fasthttp.RequestCtx) PandaBalanceRsp {

	rsp := pandaCheckByCb(ctx, "PandaErrorNotify")
	if rsp.Code > 0 {
		return rsp
	}

	// 解析 POST Body
	var params PandaErrorNotifyReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &params); err != nil {
		ctx.Logger().Printf("PandaErrorNotify.Unmarshal.ERR %+v\n", err)
		rsp.Code = 3016
		rsp.Msg = "data format error"
		return rsp
	}
	// 验证签名
	ctx.Logger().Printf("PandaErrorNotifyReq =%+v\n", params)
	rsp.Code = 0
	return rsp
}

type PandaCreditReq struct {
	BizId    string `json:"biz_id"`
	RoundId  string `json:"round_id"`
	GameCode string `json:"game_code"`
	UserId   string `json:"user_id"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
	Reason   string `json:"reason"`
	GameName string `json:"game_name"`
}

func PandaCredit(ctx *fasthttp.RequestCtx) PandaBalanceRsp {

	res := pandaCheckByCb(ctx, "PandaCredit")
	if res.Code > 0 {
		return res
	}

	// 解析 POST Body
	var params PandaCreditReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &params); err != nil {
		return PandaBalanceRsp{
			Code: 3003,
			Msg:  fmt.Sprintf("failed to unmarshal request body: %v", err),
		}
	}

	// 解析金额
	amount, err := decimal.NewFromString(params.Amount)
	if err != nil || amount.IsNegative() {
		return PandaBalanceRsp{
			Code: 3014,
			Msg:  "invalid amount",
		}
	}

	// 查询用户信息
	playerId := utils.ParseSpecialPlayerId(params.UserId, "A")
	mb, err := utils.MemberFindOneByUID(playerId)
	if err != nil || mb.State != 0 {
		return PandaBalanceRsp{
			Code: 3015,
			Msg:  "invalid user_id",
		}
	}

	// 查询余额
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		return PandaBalanceRsp{
			Code: 3016,
			Msg:  "failed to query balance",
		}
	}

	g, err := utils.CacheGameFindOne("panda", params.GameCode)
	if err != nil {
		ctx.Logger().Printf("PandaCredit.CacheGameFindOne err:%v\n", err)
		return PandaBalanceRsp{
			Code: 3001,
			Msg:  "internal error",
		}
	}
	billNo := fmt.Sprintf("%v_%v", params.RoundId, mb.Uid)
	operationNo := params.BizId

	tsUnix := utils.UTCUnixMilli(ctx)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  g.PlatformId,
		Amount:      amount,
		CreatedAt:   tsUnix,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "panda",
		CashType:    modules.TransactionAdjustPlus,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionAdjustExecWithMap(mb, billNo, operationNo, g.PlatformId, "", balance, amount, modules.TransactionAdjustPlus, tsUnix, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			balance, _ = utils.MemberBalance(mb.Uid)
			return PandaBalanceRsp{
				Code: 0,
				Msg:  "",
				Data: PandaBalanceRspData{
					Balance: PandaBalance{
						UserID:   params.UserId,
						Currency: params.Currency,
						Amount:   balance.Truncate(2).String(),
					},
				},
			}
		}

		return PandaBalanceRsp{
			Code: 3018,
			Msg:  fmt.Sprintf("failed to execute transaction: %v", err),
		}
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	return PandaBalanceRsp{
		Code: 0,
		Msg:  "",
		Data: PandaBalanceRspData{
			Balance: PandaBalance{
				UserID:   params.UserId,
				Currency: params.Currency,
				Amount:   balance.Truncate(2).String(),
			},
		},
	}
}

type PandaSettleReq struct {
	RoundId         string `json:"round_id"`
	GameId          int64  `json:"game_id"`
	UserId          string `json:"user_id"`
	Result          string `json:"result"`
	GameName        string `json:"game_name"`
	StartTime       int64  `json:"start_time"`
	EndTime         int64  `json:"end_time"`
	Currency        string `json:"currency"`
	BetAmount       string `json:"bet_amount"`
	PayOut          string `json:"pay_out"`
	Multiplier      string `json:"multiplier"`
	ProviderId      string `json:"provider_id"`
	ActualBetAmount string `json:"actual_bet_amount"`
	BizId           string `json:"biz_id"`
	GameCode        string `json:"game_code"`
}

func PandaSettle(ctx *fasthttp.RequestCtx) PandaBalanceRsp {

	res := pandaCheckByCb(ctx, "PandaSettle")
	if res.Code > 0 {
		return res
	}

	// 解析 POST Body
	var params PandaSettleReq
	if err := helper.JsonUnmarshal(ctx.PostBody(), &params); err != nil {
		return PandaBalanceRsp{
			Code: 3003,
			Msg:  fmt.Sprintf("failed to unmarshal request body: %v", err),
		}
	}

	// 查询用户信息
	playerId := utils.ParseSpecialPlayerId(params.UserId, "A")
	mb, err := utils.MemberFindOneByUID(playerId)
	if err != nil || mb.State != 0 {
		return PandaBalanceRsp{
			Code: 3015,
			Msg:  "invalid user_id",
		}
	}

	// 查询余额
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		return PandaBalanceRsp{
			Code: 3016,
			Msg:  "failed to query balance",
		}
	}

	settleAmount, err := decimal.NewFromString(params.PayOut)
	if err != nil {
		ctx.Logger().Printf("failed to parse settle_amount: %v", err)
		return PandaBalanceRsp{
			Code: 3001,
			Msg:  "internal error",
		}
	}

	betAmount, err := decimal.NewFromString(params.BetAmount)
	if err != nil {
		ctx.Logger().Printf("failed to parse bet_amount: %v", err)
		return PandaBalanceRsp{
			Code: 3001,
			Msg:  "internal error",
		}
	}

	actualBetAmount, err := decimal.NewFromString(params.ActualBetAmount)
	if err != nil {
		ctx.Logger().Printf("failed to parse actual_bet_amount: %v", err)
		return PandaBalanceRsp{
			Code: 3001,
			Msg:  "internal error",
		}
	}

	netAmount := settleAmount.Sub(actualBetAmount)
	g, err := utils.CacheGameFindOne("panda", params.GameCode)
	if err != nil {
		ctx.Logger().Printf("PandaSettle.CacheGameFindOne err:%v\n", err)
		return PandaBalanceRsp{
			Code: 3001,
			Msg:  "internal error",
		}
	}
	// 派彩
	tsUnix := utils.UTCUnixMilli(ctx)
	billNo := fmt.Sprintf("%v_%v", params.RoundId, mb.Uid)
	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		PlatformBillNo: billNo,
		RoundId:        billNo,
		PlatformId:     g.PlatformId,
		PlatformName:   g.PlatformName,
		PlayerName:     params.UserId,
		Uid:            mb.Uid,
		Prefix:         utils.Prefix,
		Username:       mb.Username,
		Phone:          mb.Phone,
		ParentUid:      mb.ParentUid,
		ParentName:     mb.ParentName,
		GameClass:      g.GameType,
		GameName:       params.GameName,
		GameCode:       strconv.FormatInt(params.GameId, 10),
		BetArea:        "",
		BetAmount:      betAmount.Abs().String(),
		ValidBetAmount: actualBetAmount.Abs().String(),
		NetAmount:      netAmount.String(),
		BetTime:        tsUnix,
		State:          1,
		Tester:         mb.Tester,
		SettleTime:     tsUnix,
		Detail:         "[]",
		CreatedAt:      tsUnix,
		UpdatedAt:      tsUnix,
		ShopId:         uint64(mb.Sid),
		Domain:         domain,
		Node:           utils.GetOrderGameNode(g.PlatformName, mb.Uid, strconv.FormatInt(params.GameId, 10)),
	}
	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	return PandaBalanceRsp{
		Code: 0,
		Msg:  "",
		Data: PandaBalanceRspData{
			Balance: PandaBalance{
				UserID:   params.UserId,
				Currency: params.Currency,
				Amount:   balance.Truncate(2).String(),
			},
		},
	}
}

func pandaCheckByCb(ctx *fasthttp.RequestCtx, action string) PandaBalanceRsp {

	rsp := PandaBalanceRsp{
		Code: 3001,
		Msg:  "params error",
	}

	cbMid := string(ctx.QueryArgs().Peek("mid"))
	sign := string(ctx.QueryArgs().Peek("sign"))
	ts := string(ctx.QueryArgs().Peek("ts"))
	if cbMid == "" || ts == "" || sign == "" {
		ctx.Logger().Printf("pandaCheckByCb.ParamsInvalid %s", action)
		return rsp
	}

	config := utils.PlatConfig.Panda
	subConfig := utils.SubPlatConfig.Panda
	if cbMid != subConfig.Mid && cbMid != config.Mid {
		ctx.Logger().Printf("pandaCheckByCb.CheckMid.Failed %s", action)
		return rsp
	}

	//先校验2线签名
	valid, err := verifySignature(ctx.PostBody(), subConfig.Mid, subConfig.Secret, ts, sign)
	if err != nil || !valid {
		valid, err = verifySignature(ctx.PostBody(), config.Mid, config.Secret, ts, sign)
	}

	if err != nil {
		ctx.Logger().Printf("pandaCheckByCb.CheckSign.ERR %s %v", action, err)
		rsp.Code = 3012
		rsp.Msg = "signature verify error"
		return rsp
	}

	if !valid {
		ctx.Logger().Printf("pandaCheckByCb.CheckSign.Failed %s", action)
		rsp.Code = 3013
		rsp.Msg = "invalid signature"
		return rsp
	}

	rsp.Code = 0
	return rsp
}
