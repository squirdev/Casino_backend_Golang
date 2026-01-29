package platform

import (
	"errors"
	"fmt"
	"game/modules"
	"game/utils"

	"strings"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	ygrLanguage = map[string]string{
		"zh_CN": "zh-CN", //简体中文
		"en_US": "en-US", //英语
		"vi_VN": "vi-VN", //越南语
		"pt_BR": "pt-PT", //葡萄牙语
		"th_TH": "th-TH", //泰语
		"ko_KR": "ko-KR", //韩语
		"hi_IN": "hi-IN", //印地语
		"in_ID": "in-ID", //印尼语
	}
	ygrSecretKey = "filebet8" //自定义
	ygrLoc       = utils.LocUTC8
)

type YGRLoginRsp struct {
	ErrorCode int    `json:"ErrorCode"`
	Message   string `json:"Message"`
	Data      struct {
		Url string `json:"Url"`
	} `json:"Data"`
}

type single_ygr_t struct{}

func (single_ygr_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_ygr_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

const (
	cacheYgrGameId = "game:ygr:game_id:%v"
)

func (single_ygr_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	{
		g := modules.Game{}
		data, ok := args["game_detail"]
		if !ok {
			ctx.Logger().Printf("single_ygr_t.Launch game_details not found\n")
			return "", fmt.Errorf("ygr login error[1]")
		}
		ctx.Logger().Printf("single_ygr_t.Launch game_details: %s\n", data)
		err := helper.JsonUnmarshal([]byte(data), &g)
		if err != nil {
			ctx.Logger().Printf("single_ygr_t.Launch json unmarshal error: %v\n", err)
			return "", err
		}
		{
			err := utils.MerchantRedis.Set(ctx, fmt.Sprintf(cacheYgrGameId, g.GameId), data, 0).Err()
			if err != nil {
				ctx.Logger().Printf("single_ygr_t.Launch redis set error: %v\n", err)
				return "", err
			}
		}
	}

	config, curNode := utils.GetPlatConfig(args["uid"], "ygr", args["gamecode"])
	//组装playerID
	playerId := utils.GenVenuePlayerId(curNode, args["phone"])
	token := fmt.Sprintf("%s,%v", playerId, args["gamecode"])
	requestURI := fmt.Sprintf("%s/launch?token=%s&language=%s", config.YGR.API, token, ygrLanguage[args["lang"]])
	headers := map[string]string{
		"Supplier": config.YGR.Supplier,
	}
	statusCode, body, err := utils.HttpGetHeaderWithPushLog(args["username"], "YGR", requestURI, headers)
	ctx.Logger().Printf("ygr.Launch.curNode=%d, requestURI=%v, statusCode=%v, res=%v, err=%v \n",
		curNode, requestURI, statusCode, string(body), err)
	if err != nil {
		return "", fmt.Errorf("ygr login error[2]")
	}

	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("ygr login error[3]")
	}

	rsp := YGRLoginRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		ctx.Logger().Printf("ygr.Launch.JsonUnmarshal.err=%v\n", err)
		return "", fmt.Errorf("ygr login error[4]")
	}

	if rsp.ErrorCode != 0 {
		return "", fmt.Errorf("ygr login error[5]")
	}
	return rsp.Data.Url, nil

}

func YGRCreateGuestToken(ctx *fasthttp.RequestCtx) YGRCreateTokenResp {
	//测试用的
	resp := YGRCreateTokenResp{}
	// account := ctx.UserValue("account").(string)
	// currency := ctx.UserValue("currency").(string)
	// gameID := ctx.UserValue("gameID").(string)
	return resp
}

// 验证账户
func YGRAuthorizationToken(ctx *fasthttp.RequestCtx) YGRAuthTokenResp {

	now := ctx.Time().In(ygrLoc).Format(utils.YgrTimeFormat)
	resp := YGRAuthTokenResp{
		Data: YGRAuthTokenData{},
		Status: YGRStatus{
			Code:      "0",
			DateTime:  now,
			TraceCode: utils.MD5Hash(now),
		},
	}

	req := YGRCreateTokenData{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("YGRAuthorizationToken.helper.JsonUnmarshal.err=%v\n", err)
		resp.Status.Code = "999"
		return resp
	}

	ctx.Logger().Printf("YGRAuthorizationToken.player", req.ConnectToken)
	strs := strings.Split(req.ConnectToken, ",")
	if len(strs) != 2 {
		ctx.Logger().Printf("YGRAuthorizationTokenLengthERR")
		resp.Status.Code = "999"
		return resp
	}

	playerId := utils.ParsePlayerId(strs[0])
	mb, err := utils.MemberFindOne(playerId)
	if err != nil {
		ctx.Logger().Printf("YGRAuthorizationToken.MemberFindOne.err=%v\n", err)
		resp.Status.Code = "205"
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("YGRAuthorizationToken.MemberBalance.err=%v\n", err)
		resp.Status.Code = "999"
		return resp
	}

	resp.Data.ParentID = ""
	resp.Data.OwnerID = ""
	resp.Data.GameID = strs[1]
	resp.Data.UserID = strs[0]
	resp.Data.Nickname = strs[0]
	resp.Data.Currency = "PHP"
	resp.Data.Amount, _ = balance.Truncate(2).Float64()
	ctx.Logger().Printf("YGRAuthorizationToken.success.resp=%+v\n", resp)
	return resp
}

// 获取余额
func YGRGetTokenAmount(ctx *fasthttp.RequestCtx) YGRTokenAmountResp {

	now := ctx.Time().In(ygrLoc).Format(utils.YgrTimeFormat)
	resp := YGRTokenAmountResp{
		Data: YGRTokenAmountData{
			Currency: "PHP",
		},
		Status: YGRStatus{
			Code:      "0",
			DateTime:  now,
			TraceCode: utils.MD5Hash(now),
		},
	}
	connectToken := string(ctx.QueryArgs().Peek("connectToken"))
	fmt.Println("ygr:GetTokenAmount token:", connectToken)
	strs := strings.Split(connectToken, ",")
	if len(strs) != 2 {
		fmt.Println("ygr:AuthorizationToken split len error")
		resp.Status.Code = "999"
		return resp
	}

	playerId := utils.ParsePlayerId(strs[0])
	mb, err := utils.MemberFindOne(playerId)
	if err != nil {
		fmt.Println("ygr:GetTokenAmount MemberFindOne error", err)
		resp.Status.Code = "205"
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		fmt.Println("ygr:GetTokenAmount MemberFindOne error", err)
		resp.Status.Code = "205"
		return resp
	}

	resp.Data.Amount, _ = balance.Truncate(2).Float64()
	fmt.Println("GetTokenAmount success resp:", resp)
	return resp
}

func YGRDelDelToken(ctx *fasthttp.RequestCtx) DeleteTokenResp {

	now := ctx.Time().In(ygrLoc).Format(utils.YgrTimeFormat)
	resp := DeleteTokenResp{
		Data: YGRDeleteData{},
		Status: YGRStatus{
			Code:      "0",
			DateTime:  now,
			TraceCode: utils.MD5Hash(now),
		},
	}
	connectToken := ctx.UserValue("connectToken").(string)
	strs := strings.Split(connectToken, ",")
	if len(strs) != 2 {
		fmt.Println("ygr:YGRDelDelToken split len error")
		resp.Status.Code = "999"
		return resp
	}

	phone := strings.TrimPrefix(strs[0], fmt.Sprintf("%s_", utils.Prefix))
	ctx.Logger().Printf("YGRDelDelToken success.connectToken=%v,phone=%v, resp:%+v\n", connectToken, phone, resp)
	return resp
}

// 返回游戏结果
func YGRAddGameResult(ctx *fasthttp.RequestCtx) YGRGameResultResp {

	now := ctx.Time().In(ygrLoc).Format(utils.YgrTimeFormat)
	resp := YGRGameResultResp{
		Data: YGRGameResultData{
			Currency: "PHP",
		},
		Status: YGRStatus{
			Code:      "0",
			DateTime:  now,
			TraceCode: utils.MD5Hash(now),
		},
	}

	req := YGRGameRecordReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("YGRAddGameResult.unmarshal.err=%v\n", err)
		resp.Status.Code = "999"
		return resp
	}

	strs := strings.Split(req.ConnectToken, ",")
	if len(strs) != 2 {
		fmt.Println("ygr:YGRAddGameResult split len error")
		resp.Status.Code = "999"
		return resp
	}

	ctx.Logger().Printf("YGRAddGameResult.Token=%s\n", req.ConnectToken)
	gameId := strs[1]
	playerId := utils.ParsePlayerId(strs[0])
	mb, err := utils.MemberFindOne(playerId)
	if err != nil {
		ctx.Logger().Printf("YGRAddGameResult.MemberFindOne.playerId=%s, err=%v\n", playerId, err)
		resp.Status.Code = "205"
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("YGRAddGameResult.MemberBalance.err=%v\n", err)
		resp.Status.Code = "999"
		return resp
	}

	betAmount := decimal.NewFromFloat(req.BetAmount)
	payoutAmount := decimal.NewFromFloat(req.PayoutAmount)
	netAmount := decimal.NewFromFloat(req.WinLoseAmount)
	billNo := req.RoundID
	operationNo := req.TransID

	g := modules.Game{}
	{
		bytes, err := utils.MerchantRedis.Get(ctx, fmt.Sprintf(cacheYgrGameId, gameId)).Bytes()
		if err != nil {
			ctx.Logger().Printf("YGRAddGameResult.utils.MerchantRedis.Get(ctx, fmt.Sprintf(cacheYgrGameId, gameId)).Bytes().err=%v\n", err)
			resp.Status.Code = "999"
			return resp
		}
		err = helper.JsonUnmarshal(bytes, &g)
		if err != nil {
			ctx.Logger().Printf("YGRAddGameResult.utils.MerchantRedis.Get(ctx, fmt.Sprintf(cacheYgrGameId, gameId)).Bytes().err=%v\n", err)
			resp.Status.Code = "999"
			return resp
		}
	}

	gameType := g.GameType
	pid := g.PlatformId
	if betAmount.GreaterThan(balance) {
		ctx.Logger().Printf("YGRAddGameResult.betAmount.GreaterThan(balance).err=%v\n", err)
		resp.Status.Code = "999"
		return resp
	}

	ts := utils.UTCUnixMilli(ctx)
	transArg := utils.TransactionBetAndPayoutArg{
		BillNo:      billNo,
		OperationNo: operationNo,
		PlatformID:  pid,
		BetAmount:   betAmount.Abs(),
		PriceAmount: payoutAmount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "ygr",
	}
	err = utils.TransactionBetAndPayout(mb, transArg)
	//err = utils.TransactionSlotBetNSettleExecWithMap(mb,
	//	billNo, operationNo, pid, balance, betAmount.Abs(), payoutAmount, ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Data.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		resp.Status.Code = "999"
		ctx.Logger().Printf("YGRAddGameResult.TransactionSlotBetNSettleExecWithMap.err=%v\n", err)
		return resp
	}

	b, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("YGRAddGameResult.MemberBalance.v2.err=%v\n", err)
		resp.Status.Code = "999"
		return resp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: operationNo,
		PlatformId:     pid,
		PlatformName:   "ygr",
		PlayerName:     strs[0],
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts,
		UpdatedAt:      ts,
		GameClass:      gameType,
		BetAmount:      betAmount.Abs().String(),
		ValidBetAmount: betAmount.Abs().String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts,
		SettleTime:     ts,
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("ygr", mb.Uid, gameId),
	}

	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		ctx.Logger().Printf("YGRAddGameResult.RocketPublish.err=%v\n", err)
	}

	resp.Data.Balance, _ = b.Truncate(2).Float64()
	fmt.Println("YGRAddGameResult success resp:", resp)
	ctx.Logger().Printf("YGRAddGameResult.success.resp=%+v\n", resp)
	return resp
}
