package platform

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"net/url"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/forgoer/openssl"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	habaneroLanguage = map[string]string{
		"zh_CN": "zh-CH",
		"en_US": "en",
		"vi_VN": "vi",
		"th_TH": "th",
		"ko_KR": "ko", //韩语
		"in_ID": "id", //印度尼西亚
	}
)

type single_habanero_t struct{}

// 试玩游戏启动
func (single_habanero_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_habanero_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

const (
	cacheHabaneroGameId = "game:habanero:game_id:%v"
)

func (single_habanero_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	{
		g := modules.Game{}
		data, ok := args["game_detail"]
		if !ok {
			ctx.Logger().Printf("single_habanero_t.Launch game_details not found\n")
			return "", fmt.Errorf("habanero login error[1]")
		}
		ctx.Logger().Printf("single_habanero_t.Launch game_details: %s\n", data)
		err := helper.JsonUnmarshal([]byte(data), &g)
		if err != nil {
			ctx.Logger().Printf("single_habanero_t.Launch json unmarshal error: %v\n", err)
			return "", err
		}
		{
			err := utils.MerchantRedis.Set(ctx, fmt.Sprintf(cacheHabaneroGameId, g.GameId), data, 0).Err()
			if err != nil {
				ctx.Logger().Printf("single_habanero_t.Launch redis set error: %v\n", err)
				return "", err
			}
		}
	}

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "habanero", gameCode)
	lang := args["lang"]

	dst, _ := openssl.DesECBEncrypt([]byte(args["phone"]), []byte(config.HABANERO.Key[:8]), openssl.PKCS7_PADDING)
	token := utils.GenVenuePlayerId(curNode, hex.EncodeToString(dst))

	requestURI := fmt.Sprintf("%s/go.ashx?brandid=%s&keyname=%s&token=%s&mode=real&locale=%s&lobbyurl=%s",
		config.HABANERO.API, config.HABANERO.BrandId, gameCode, token, habaneroLanguage[lang], url.QueryEscape(utils.Cfg.LobbyUrl))
	ctx.Logger().Printf("habanero.Launch.curNode=%d requestURI=%s\n", curNode, requestURI)

	return requestURI, nil
}

// 验证账号
func HabaneroAuthRequest(ctx *fasthttp.RequestCtx) HabaneroResponse {

	resp := HabaneroResponse{}
	detail := HabaneroPlayerDetailResponse{
		Status: HabaneroStatus{
			Success: false,
		},
		CurrencyCode: "PHP",
	}

	req := HabaneroRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("HabaneroAuthRequest.helper.JsonUnmarshal.err=%v\n", err)
		resp.PlayerDetail = detail
		return resp
	}

	playerName := utils.ParsePlayerId(req.PlayerDetail.Token)
	s, err := hex.DecodeString(playerName)
	if err != nil {
		ctx.Logger().Printf("HabaneroAuthRequest.hex.DecodeString.err=%v\n", err)
		detail.Status.Message = "hex decode error"
		resp.PlayerDetail = detail
		return resp
	}

	mb, err := habaneroMemberFindByCb("AuthRequest", s)
	if err != nil {
		detail.Status.AuthError = true
		detail.Status.Message = err.Error()
		resp.PlayerDetail = detail
		return resp
	}

	if mb.State != 0 {
		ctx.Logger().Printf("HabaneroAuthRequest.utils.MemberFindOne.%s err=%v\n", mb.Phone, err)
		detail.Status.AuthError = true
		detail.Status.Message = "token find user error"
		resp.PlayerDetail = detail
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("HabaneroAuthRequest.utils.MemberBalance.err=%v\n", err)
		detail.Status.Message = "token find user balance error"
		resp.PlayerDetail = detail
		return resp
	}

	detail.Status.Success = true

	//如果为真，则为初始身份验证请求，否则用于余额刷新
	if req.PlayerDetail.GameLaunch {
		detail.AccountID = req.PlayerDetail.Token
		detail.AccountName = req.PlayerDetail.Token
	}

	detail.Balance, _ = balance.Truncate(2).Float64()
	resp.PlayerDetail = detail
	return resp
}

func HabaneroTxRequest(ctx *fasthttp.RequestCtx) HabaneroResponse {

	resp := HabaneroResponse{}
	transfer := HabaneroFundTransferResponse{
		Status: HabaneroStatus{
			Success: false,
		},
		CurrencyCode: "PHP",
	}

	req := HabaneroRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("HabaneroTxRequest.helper.JsonUnmarshal.err=%v\n", err)
		resp.FundTransfer = transfer
		return resp
	}

	p := &req.FundTransfer
	playerName := utils.ParsePlayerId(p.Token)
	s, err := hex.DecodeString(playerName)
	if err != nil {
		ctx.Logger().Printf("HabaneroTxRequest.hex.DecodeString.err=%v\n", err)
		resp.FundTransfer = transfer
		return resp
	}

	mb, err := habaneroMemberFindByCb("AuthRequest", s)
	if err != nil {
		ctx.Logger().Printf("HabaneroTxRequest.openssl.DesECBDecrypt.err=%v\n", err)
		resp.FundTransfer = transfer
		return resp
	}

	ts := ctx.Time()
	phone := mb.Phone

	if p.IsRefund {
		//退款
		resp.FundTransfer = habaneroRefund(ctx, fmt.Sprintf("%v", p.FriendlyGameInstID), req.BaseGame.KeyName, phone, ts)
	} else {
		//投注和派彩
		if p.Funds.DebitAndCredit {
			if len(p.Funds.FundInfo) <= 0 {
				ctx.Logger().Printf("HabaneroTxRequest.len(p.Funds.FundInfo) <= 0\n")
				resp.FundTransfer = transfer
				return resp
			}
			resp.FundTransfer = habaneroDebitAndCredit(ctx, fmt.Sprintf("%v", p.FriendlyGameInstID), phone, p.AccountID, ts, req.BaseGame.KeyName, p.Funds.FundInfo)
		} else {
			if len(p.Funds.FundInfo) != 1 {
				ctx.Logger().Printf("HabaneroTxRequest.len(p.Funds.FundInfo) != 1\n")
				resp.FundTransfer = transfer
				return resp
			}
			resp.FundTransfer = habaneroTransfer(ctx, fmt.Sprintf("%v", p.FriendlyGameInstID), phone, p.AccountID, ts, req.BaseGame.KeyName, &p.Funds.FundInfo[0])
		}
	}
	return resp
}

func habaneroTransfer(ctx *fasthttp.RequestCtx, transferId, phone, account string, ts time.Time, gamekey string, pFundInfo *HabaneroFundInfo) interface{} {

	resp := HabaneroFundTransferResponse{
		Status: HabaneroStatus{
			Success: false,
		},
		CurrencyCode: "PHP",
	}

	mb, err := utils.MemberFindOne(phone)
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("habaneroTransfer.MemberFindOne.err=%v\n", err)
		resp.Status.AuthError = true
		return resp
	}
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("habaneroTransfer.MemberBalance.err=%v\n", err)
		return resp
	}

	g := modules.Game{}
	{
		bytes, err := utils.MerchantRedis.Get(ctx, fmt.Sprintf(cacheHabaneroGameId, gamekey)).Bytes()
		if err != nil {
			ctx.Logger().Printf("habaneroTransfer.MerchantRedis.Get err=%v\n", err)
			return resp
		}
		err = helper.JsonUnmarshal(bytes, &g)
		if err != nil {
			ctx.Logger().Printf("habaneroTransfer.MerchantRedis.JsonUnmarshal err=%v\n", err)
			return resp
		}
	}

	pid := g.PlatformId
	amount := decimal.NewFromFloat(pFundInfo.Amount)
	operationNo := pFundInfo.TransferID

	//扣款
	if amount.LessThan(decimal.Zero) {

		if balance.LessThan(amount.Abs()) {
			// 额度不足
			resp.Status.NoFunds = true
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, transferId, operationNo, pid, 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger().Printf("habaneroTransfer.utils.TransactionMapFindOne.err=%v\n", err)
			resp.Status.Success = false
			return resp
		}

		if err == nil {
			resp.Status.Success = true
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}

		transArg := utils.TransactionArg{
			BillNo:      transferId,
			OperationNo: operationNo,
			PlatformID:  pid,
			Amount:      amount.Abs(),
			CreatedAt:   ts.UnixMilli(),
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(g),
			Provider:    "habanero",
			CashType:    modules.TransactionBet,
		}
		_, err = utils.TransactionSub(mb, transArg)
		//下注
		//_, err = utils.TransactionBetExecWithMap(mb, transferId, operationNo, "", pid, balance, amount.Abs(), ts.UnixMilli(), 1)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				resp.Status.Success = true
				resp.Balance, _ = balance.Truncate(2).Float64()
				return resp
			}
			ctx.Logger().Printf("habaneroTransfer.utils.TransactionBetExec.err=%v\n", err)
			resp.Status.Success = false
			return resp
		}

	} else {
		_, err = utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, transferId, operationNo, pid, 1)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger().Printf("habaneroTransfer.TransactionFindOneByMap.ERR %s %v", transferId, err)
			return resp
		}
		if err == nil {
			resp.Status.Success = true
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}

		//派彩
		transArg := utils.TransactionArg{
			BillNo:      transferId,
			OperationNo: operationNo,
			PlatformID:  pid,
			Amount:      amount,
			CreatedAt:   ts.UnixMilli(),
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(g),
			Provider:    "habanero",
			CashType:    modules.TransactionPayout,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionSettleExecWithMap(mb, transferId, operationNo, "", pid, balance, amount, ts.UnixMilli(), 1)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				resp.Status.Success = true
				resp.Balance, _ = balance.Truncate(2).Float64()
				return resp
			}
			resp.Status.Success = false
			ctx.Logger().Printf("habaneroTransfer.utils.TransactionSettleExec.err=%v\n", err)
			return resp
		}
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("habaneroTransfer.utils.MemberBalance.err=%v\n", err)
		return resp
	}

	resp.Balance, _ = balance.Truncate(2).Float64()
	resp.Status.Success = true
	return resp
}

func habaneroDebitAndCredit(ctx *fasthttp.RequestCtx, transferId, phone, account string, ts time.Time, gamekey string, fundInfos []HabaneroFundInfo) interface{} {

	resp := HabaneroFundTransferResponse{
		Status: HabaneroStatus{
			Success: false,
		},
		CurrencyCode: "PHP",
	}

	mb, err := utils.MemberFindOne(phone)
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("habaneroDebitAndCredit.utils.MemberFindOne.err=%v\n", err)
		resp.Status.AuthError = true
		return resp
	}
	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("habaneroDebitAndCredit.utils.MemberBalance.err=%v\n", err)
		return resp
	}

	g := modules.Game{}
	{
		bytes, err := utils.MerchantRedis.Get(ctx, fmt.Sprintf(cacheHabaneroGameId, gamekey)).Bytes()
		if err != nil {
			ctx.Logger().Printf("habaneroTransfer.MerchantRedis.Get err=%v\n", err)
			return resp
		}
		err = helper.JsonUnmarshal(bytes, &g)
		if err != nil {
			ctx.Logger().Printf("habaneroTransfer.MerchantRedis.JsonUnmarshal err=%v\n", err)
			return resp
		}
	}
	pid := g.PlatformId

	betAmount := decimal.NewFromFloat(fundInfos[0].Amount)
	if balance.LessThan(betAmount.Abs()) {
		// 额度不足
		resp.Status.NoFunds = true
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}

	winAmount := decimal.Zero
	if len(fundInfos) == 2 {
		winAmount = decimal.NewFromFloat(fundInfos[1].Amount)
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, transferId, transferId, pid, 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status.Success = false
		ctx.Logger().Printf("habaneroDebitAndCredit.utils.TransactionMapFindOne.err=%v\n", err)
		return resp
	}

	if err == nil {
		resp.Status.Success = true
		resp.Balance, _ = balance.Truncate(2).Float64()
		return resp
	}

	transArg := utils.TransactionBetAndPayoutArg{
		BillNo:      transferId,
		OperationNo: transferId,
		PlatformID:  pid,
		BetAmount:   betAmount.Abs(),
		PriceAmount: winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(g),
		Provider:    "habanero",
	}
	err = utils.TransactionBetAndPayout(mb, transArg)
	//err = utils.TransactionSlotBetNSettleExecWithMap(mb, transferId, transferId, pid, balance, betAmount.Abs(), winAmount.Abs(), ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Status.Success = true
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		resp.Status.Success = false
		ctx.Logger().Printf("habaneroDebitAndCredit.utils.TransactionBetExec.err=%v\n", err)
		return resp
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance, _ = balance.Truncate(2).Float64()

	resp.Status.Success = true
	resp.Status.Successcredit = true
	resp.Status.Successdebit = true
	return resp
}

func habaneroRefund(ctx *fasthttp.RequestCtx, transferId string, gameCode, phone string, ts time.Time) interface{} {

	resp := HabaneroFundTransferResponse{
		Status: HabaneroStatus{
			Success: false,
		},
		CurrencyCode: "PHP",
	}

	mb, err := utils.MemberFindOne(phone)
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("habaneroRefund.utils.MemberFindOne.err=%v\n", err)
		resp.Status.AuthError = true
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		ctx.Logger().Printf("habaneroRefund.utils.MemberBalance.err=%v\n", err)
		return resp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionSettledBetCancel, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status.Refundstatus = 2
		return resp
	}

	if err == nil {
		resp.Status.Refundstatus = 1
		return resp
	}

	cashTypes := []int{
		modules.TransactionBet,
		modules.TransactionPayout,
	}
	//trans, err := utils.BetNSettleTransactions(transferId, "")
	trans, err := utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Printf("habaneroRefund.BetNSettleTransactionsByMap.ERR %s %v\n", transferId, err)
		return resp
	}

	if len(trans) == 0 {
		resp.Status.Refundstatus = 2
		return resp
	}

	settleAmount := decimal.Zero
	betAmount, _ := decimal.NewFromString(trans[0].Amount)
	pid := trans[0].PlatformId
	if len(trans) == 2 {
		settleAmount, _ = decimal.NewFromString(trans[1].Amount)
	}

	curGame, _ := utils.CacheGameFindOne("habanero", gameCode)
	winAmount := betAmount.Sub(settleAmount)
	transArg := utils.TransactionArg{
		BillNo:      transferId,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "habanero",
		CashType:    modules.TransactionSettledBetCancel,
	}
	err = utils.TransactionSettleCancel(mb, transArg)
	//err = utils.TransactionSlotBetNSettleCancelExecWithMap(mb, transferId, "", pid, cashType, balance, winAmount, ts.UnixMilli(), 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Status.Success = true
			resp.Status.Refundstatus = 1
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}
		ctx.Logger().Printf("habaneroRefund.utils.TransactionSettleCancel.err=%v\n", err)
		return resp
	}

	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance, _ = balance.Truncate(2).Float64()
	resp.Status.Refundstatus = 1
	resp.Status.Success = true
	return resp
}

func HabaneroQueryRequest(ctx *fasthttp.RequestCtx) HabaneroResponse {

	resp := HabaneroResponse{}

	req := HabaneroRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("HabaneroQueryRequest.helper.JsonUnmarshal.err=%v\n", err)
		return resp
	}

	fundtransfer := HabaneroFundTransferResponse{
		Status: HabaneroStatus{
			Success: false,
		},
	}

	transferId := req.Query.TransferID
	trans, err := utils.BetNSettleTransactions(ctx, transferId, "")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Printf("HabaneroQueryRequest.BetNSettleTransactions.ERR %s %v", transferId, err)
		resp.FundTransfer = fundtransfer
		return resp
	}

	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("HabaneroQueryRequest.BetNSettleTransactions.NotFound", transferId, err)
		resp.FundTransfer = fundtransfer
		return resp
	}

	betAmount := decimal.Zero //小于0定义为下注
	winAmount := decimal.Zero //大于则是派彩
	queryAmount := decimal.NewFromFloat(req.Query.QueryAmount)

	if queryAmount.LessThan(decimal.Zero) {
		betAmount = queryAmount
	} else {
		winAmount = queryAmount
	}

	if !betAmount.Equal(decimal.Zero) {
		if len(trans) == 1 {
			fundtransfer.Status.Success = true
		}
	} else if !winAmount.Equal(decimal.Zero) {
		if len(trans) == 2 {
			fundtransfer.Status.Success = true
		}
	}

	resp.FundTransfer = fundtransfer
	return resp
}

func HabaneroAlternateFundsRequest(ctx *fasthttp.RequestCtx) RtgResponse {
	return RtgResponse{}
}

func habaneroMemberFindByCb(action string, src []byte) (modules.Member, error) {

	var mb modules.Member

	key := utils.SubPlatConfig.HABANERO.Key
	dst, err := openssl.DesECBDecrypt(src, []byte(key[:8]), openssl.PKCS7_PADDING)
	if err != nil {
		fmt.Printf("habanero req %s subplat decrypt error: %s \n", action, err.Error())
	} else {
		phone := string(dst)
		mb, _ = utils.MemberFindOne(phone)
		if mb.Uid != "" {
			return mb, nil
		}
		fmt.Printf("habanero req %s subplat phone:%s member not found \n", action, phone)
	}

	key = utils.PlatConfig.HABANERO.Key
	dst, err = openssl.DesECBDecrypt(src, []byte(key[:8]), openssl.PKCS7_PADDING)
	if err != nil {
		fmt.Printf("habanero req %s plat decrypt error: %s \n", action, err.Error())
		return mb, errors.New("token decrypt error")
	}

	phone := string(dst)
	mb, err = utils.MemberFindOne(phone)
	if err != nil {
		fmt.Printf("habanero req %s plat phone:%s member find error: %s \n", action, phone, err.Error())
		return mb, errors.New("token find user error")
	}

	if mb.Uid == "" {
		fmt.Printf("habanero req %s plat phone:%s member not found \n", action, phone)
		return mb, errors.New("token find user error")
	}

	return mb, nil
}
