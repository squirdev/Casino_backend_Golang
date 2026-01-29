package platform

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/levi380/contrib/helper"

	"game/modules"
	"game/utils"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/forgoer/openssl"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

type single_pg_t struct{}

var (
	/*
		["zh_CN", "en_US", "vi_VN", "pt_BR", "th_TH"]
	*/
	pgLanguage = map[string]string{
		"zh_CN": "zh",
		"en_US": "en",
		"vi_VN": "vi",
		"pt_BR": "pt",
		"th_TH": "th",
		"hi_IN": "hi",
		"ko_KR": "ko", //韩语
		"in_ID": "id", //印尼语
	}
)

// 试玩游戏启动
func (that single_pg_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

// 游戏启动
func (that single_pg_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	config, curNode := utils.GetPlatConfig(args["uid"], "pg", args["gamecode"])

	language := pgLanguage[args["lang"]]
	headers := map[string]string{
		"Content-Type":  "application/x-www-form-urlencoded",
		"Cache-Control": "no-cache, no-store, must-revalidate",
	}

	dst, _ := openssl.DesECBEncrypt([]byte(args["phone"]), []byte(config.PG.Salt[:8]), openssl.PKCS7_PADDING)
	playerName := utils.GenVenuePlayerId(curNode, hex.EncodeToString(dst))
	requestBody := url.Values{}
	requestBody.Set("operator_token", config.PG.OperatorToken)
	requestBody.Set("path", fmt.Sprintf("/%s/index.html", args["gamecode"]))
	extraArgs := fmt.Sprintf("btt=1&l=%s&ops=%s", language, playerName)
	requestBody.Set("extra_args", extraArgs)
	requestBody.Set("url_type", "game-entry")
	requestBody.Set("client_ip", args["ip"])
	requestBody.Set("iwk", "1")

	requestURI := fmt.Sprintf("%s/api/v1/GetLaunchURLHTML?trace_id=%s", config.PG.LaunchAPI, utils.UUID())
	statusCode, body, err := utils.HttpPostWithPushLog([]byte(requestBody.Encode()), args["username"], "PG", requestURI, headers)
	ctx.Logger().Printf("pgGetLaunchURLHTML.curNode=%d, requestURI=%v, requestBody=%s, statusCode=%v, res=%v, err=%v\n",
		curNode, requestURI, requestBody.Encode(), statusCode, string(body), err)
	if err != nil {
		return "", err
	}
	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("pgGetLaunchURLHTML.requestURI=%v, statusCode=%v", requestURI, statusCode)
	}

	ctx.Response.Header.Set("Cache-Control", "no-cache, no-store, must-revalidate")
	return string(body), nil
}

// 场馆注册
func (that single_pg_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {

	config, curNode := utils.GetPlatConfig(args["uid"], "pg", args["gamecode"])
	playerID := utils.GenVenuePlayerId(curNode, args["phone"])

	params := url.Values{}
	params.Set("operator_token", config.PG.OperatorToken)
	params.Set("secret_key", config.PG.SecretKey)
	params.Set("player_name", playerID)
	params.Set("currency", "PHP")
	params.Set("nickname", args["username"])
	requestBody := params.Encode()

	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}

	requestURI := fmt.Sprintf("%s/v3/Player/Create?trace_id=%s", config.PG.API, utils.UUID())
	statusCode, body, err := utils.HttpPostWithPushLog([]byte(requestBody), args["username"], "PG", requestURI, headers)
	ctx.Logger().Printf("pgReg.curNode=%d, requestURI=%v, requestBody=%s, statusCode=%v, res=%v, err=%v\n",
		curNode, requestURI, requestBody, statusCode, string(body), err)
	if err != nil {
		return errors.New("platform register error")
	}

	if statusCode != fasthttp.StatusOK {
		return errors.New("platform register error")
	}

	rsp := pgRegRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		ctx.Logger().Printf("PGRegUnmarshal.err=%s", err)
		return errors.New("format error")
	}

	// 注册成功，重复注册
	if rsp.Data.ActionResult == 1 || rsp.Error.Code == "1305" {
		return nil
	}

	return errors.New("platform register error")
}

func PGVerifySession(ctx *fasthttp.RequestCtx) PGResponse {
	return pgCheckToken(ctx, true)
}

// token检查
func pgCheckToken(ctx *fasthttp.RequestCtx, checkSession bool) PGResponse {

	rsp := PGResponse{
		Error: nil,
	}

	config, err := pgCbGetConfig(ctx)
	if err != nil {

		rsp.Error = PGError{
			Code:    "1034",
			Message: err.Error(),
		}

		return rsp
	}

	if checkSession {
		session := string(ctx.PostArgs().Peek("operator_player_session"))
		fmt.Printf("pgCheckToken session : %s\n", session)

		if strings.Contains(session, "Invalid") {
			rsp.Error = PGError{
				Code:    "1034",
				Message: "token err",
			}
			return rsp
		}

		cbPlayer := utils.ParsePlayerId(session)
		s, err := hex.DecodeString(cbPlayer)
		if err != nil {
			fmt.Println("pg hex.DecodeString", err.Error())
			rsp.Error = PGError{
				Code:    "1034",
				Message: "token err",
			}
			return rsp
		}

		dst, err := openssl.DesECBDecrypt(s, []byte(config.PG.Salt[:8]), openssl.PKCS7_PADDING)
		if err != nil {
			fmt.Println("pg openssl.DesECBDecrypt", err.Error())
			rsp.Error = PGError{
				Code:    "1034",
				Message: "token err",
			}
			return rsp
		}

		mb, err := utils.MemberFindOne(string(dst))
		if err != nil || mb.State != 0 {
			rsp.Error = PGError{
				Code:    "1034",
				Message: "token err",
			}
			return rsp
		}

		playerID := utils.Prefix + "_" + string(dst)
		rsp.Data = PGVerifyData{
			PlayerName: playerID,
			Nickname:   mb.Username,
			Currency:   "PHP",
		}
	}

	return rsp
}

// PGCashGet 获取余额
func PGCashGet(ctx *fasthttp.RequestCtx) PGResponse {

	playerName := string(ctx.PostArgs().Peek("player_name"))

	rsp := pgCheckToken(ctx, false)
	if rsp.Error != nil {
		return rsp
	}

	playerId := utils.ParsePlayerId(playerName)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = PGError{
			Code:    "1034",
			Message: "playerName err",
		}
		rsp.Data = nil
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = PGError{
			Code:    "3005",
			Message: "balance error",
		}
		return rsp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	fBalance, _ := balance.Truncate(2).Float64()
	rsp.Data = PGBalanceData{
		CurrencyCode:  "PHP",
		BalanceAmount: fBalance,
		UpdatedTime:   time.Now().UnixMilli(),
	}

	return rsp
}

/*
operator_token=32b7ddd99f36c0d1b3263033aa52cfa3&secret_key=4a80a1f30df8cf464fc4d2b127adcec2&operator_player_session=7824c795561d65b786409f4b779e722d&game_id=100&parent_bet_id=1548251938284908545&bet_id=1548251953808027648&player_name=w88test2241&currency_code=VND&transfer_amount=0.00&wallet_type=C&bet_type=1&transaction_id=1548251953808027648-1548251938284908545-106-0&updated_time=1657967005565&is_feature=True&is_minus_count=False&is_end_round=True&bet_amount=0.00&win_amount=0.00&platform=2&create_time=1657967005565&is_parent_zero_stake=False&jackpot_rtp_contribution_amount=0&jackpot_win_amount=0&jackpot_pool_id=0&jackpot_type=0
*/

// PGCashTransferInOut 投注/派彩
func PGCashTransferInOut(ctx *fasthttp.RequestCtx) PGResponse {

	start := time.Now()
	updatedTime := string(ctx.PostArgs().Peek("updated_time"))
	playerName := string(ctx.PostArgs().Peek("player_name"))
	transactionID := string(ctx.PostArgs().Peek("transaction_id"))
	parentBetId := string(ctx.PostArgs().Peek("parent_bet_id"))
	currencyCode := string(ctx.PostArgs().Peek("currency_code"))
	betID := string(ctx.PostArgs().Peek("bet_id"))
	sTransferAmount := string(ctx.PostArgs().Peek("transfer_amount"))
	sRealTransferAmount := string(ctx.PostArgs().Peek("real_transfer_amount"))
	sBetAmount := string(ctx.PostArgs().Peek("bet_amount"))
	sWinAmount := string(ctx.PostArgs().Peek("win_amount"))
	isValidateBet := ctx.PostArgs().GetBool("is_validate_bet")
	isAdjustment := ctx.PostArgs().GetBool("is_adjustment")
	walletType := string(ctx.PostArgs().Peek("wallet_type"))
	gameID := string(ctx.PostArgs().Peek("game_id"))
	//isEndRound := string(ctx.PostArgs().Peek("is_end_round"))

	ctx.Logger().Printf("PGCashTransferInOut %s", ctx.PostArgs().String())
	checkSession := true
	if isValidateBet {
		checkSession = false
		transactionID += "-v"
	}
	if isAdjustment {
		checkSession = false
		transactionID += "-a"
	}

	rsp := pgCheckToken(ctx, checkSession)
	if rsp.Error != nil {
		return rsp
	}

	if currencyCode != "PHP" {
		rsp.Error = PGError{
			Code:    "1034",
			Message: "currency_code err",
		}
		rsp.Data = nil
		return rsp
	}

	if sRealTransferAmount != sTransferAmount {
		rsp.Error = PGError{
			Code:    "3107",
			Message: "3107 err",
		}
		rsp.Data = nil
		return rsp
	}

	playerId := utils.ParsePlayerId(playerName)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = PGError{
			Code:    "3004",
			Message: "playerName err",
		}
		rsp.Data = nil
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = PGError{
			Code:    "3005",
			Message: "balance error",
		}
		return rsp
	}

	// 投注金额
	betAmount, err := decimal.NewFromString(sBetAmount)
	if err != nil {
		rsp.Error = PGError{
			Code:    "3033",
			Message: "amount error",
		}
		return rsp
	}

	winAmount, err := decimal.NewFromString(sWinAmount)
	if err != nil {
		rsp.Error = PGError{
			Code:    "3033",
			Message: "amount error",
		}
		return rsp
	}

	ut, _ := strconv.ParseInt(updatedTime, 10, 64)
	trx, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, betID, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = PGError{
			Code:    "3033",
			Message: "transaction error",
		}
		return rsp
	}

	if err == nil {
		//以下2种情况不做幂等
		if (strings.Contains(transactionID, "-400-") && walletType == "B") || //红利转现金
			(strings.Contains(transactionID, "-403-") && walletType == "G") { //免费游戏转现金
			betID += "-"
			betID += walletType
			fmt.Println("PGCashTransferInOut 红利转现金/免费游戏转现金", transactionID, walletType, betID)
		} else {
			pTrx, err := utils.TransactionFindOneByMap(modules.TransactionPayout, mb.Uid, betID, "", "", 1)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				rsp.Error = PGError{
					Code:    "3033",
					Message: "transaction error",
				}
				return rsp
			}

			// 只有投注
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			// 有投注和结算
			if err == nil {
				afterAmount, _ = decimal.NewFromString(pTrx.AfterAmount)
			}
			fBalance, _ := afterAmount.Truncate(2).Float64()
			rsp.Data = PGTransferData{
				CurrencyCode:       "PHP",
				BalanceAmount:      fBalance,
				UpdatedTime:        ut,
				RealTransferAmount: sRealTransferAmount,
			}
			rsp.Error = nil
			return rsp
		}
	}

	//派彩金额
	transferAmount, err := decimal.NewFromString(sTransferAmount)
	if err != nil {
		rsp.Error = PGError{
			Code:    "3033",
			Message: "amount error",
		}
		return rsp
	}

	if !winAmount.Sub(betAmount).Equal(transferAmount) {
		rsp.Error = PGError{
			Code:    "3073",
			Message: "BetFailedException",
		}
		rsp.Data = nil
		return rsp
	}

	// 输赢金额加余额是否大于0
	if balance.LessThan(betAmount.Abs()) {
		rsp.Error = PGError{
			Code:    "3202",
			Message: "player balance not enough",
		}
		rsp.Data = nil
		return rsp
	}

	isExec := true
	if betAmount.IsZero() && transferAmount.IsZero() {
		// fBalance, _ := balance.Truncate(2).Float64()
		// rsp.Data = PGBalanceData{
		// 	CurrencyCode:  "PHP",
		// 	BalanceAmount: fBalance,
		// 	UpdatedTime:   ut,
		// }
		// return rsp
		isExec = false
	}
	ts := time.UnixMilli(ut)
	if isExec {
		if isAdjustment {
			curGame, _ := utils.CacheGameFindOne("pg", gameID)
			transArg := utils.TransactionArg{
				BillNo:      transactionID,
				OperationNo: "",
				PlatformID:  curGame.PlatformId,
				Remark:      transactionID,
				Amount:      transferAmount.Abs(),
				CreatedAt:   ts.UnixMilli(),
				GenType:     1,
				IsCmpl:      utils.GameIsCompliance(curGame),
				Provider:    "pg",
				CashType:    modules.TransactionAdjustDiv,
			}
			if transferAmount.IsNegative() {
				_, err = utils.TransactionSub(mb, transArg)
			} else {
				transArg.CashType = modules.TransactionAdjustPlus
				_, err = utils.TransactionAdd(mb, transArg)
			}
			//_, err = utils.TransactionAdjustExecWithMap(mb, transactionID, "", modules.PG, transactionID,
			//	balance, transferAmount.Abs(), cashType, ts.UnixMilli(), 1)
			ctx.Logger().Printf("PGCashTransferInOut.TransactionAdjustRes %s %v\n", transactionID, err)
		} else {
			//投注
			curGame, _ := utils.CacheGameFindOne("pg", gameID)
			transArg := utils.TransactionBetAndPayoutArg{
				BillNo:      betID,
				OperationNo: parentBetId,
				PlatformID:  modules.PG,
				BetAmount:   betAmount.Abs(),
				PriceAmount: betAmount.Abs().Add(transferAmount),
				CreatedAt:   ts.UnixMilli(),
				GenType:     2,
				IsCmpl:      utils.GameIsCompliance(curGame),
				Provider:    "pg",
				CashType:    modules.TransactionPromoWin,
			}
			err = utils.TransactionBetAndPayout(mb, transArg)
			//err = utils.TransactionPGSlotBetNSettleExecWithMap(mb, betID, parentBetId, modules.PG,
			//	balance, betAmount.Abs(), transferAmount, ts.UnixMilli(), 2)
			ctx.Logger().Printf("PGCashTransferInOut.TransactionBetAndPayout.%s %s %s \n",
				betID, betAmount.Abs(), betAmount.Abs().Add(transferAmount))
		}
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				fBalance, _ := balance.Truncate(2).Float64()
				rsp.Data = PGTransferData{
					CurrencyCode:       "PHP",
					BalanceAmount:      fBalance,
					UpdatedTime:        ut,
					RealTransferAmount: sRealTransferAmount,
				}
				ctx.Logger().Printf("1062ERR pg %s %v", betID, err)
				return rsp
			}
			rsp.Error = PGError{
				Code:    "3033",
				Message: "transaction error",
			}
			return rsp
		}
	}
	g, err := utils.CacheGameFindOne("pg", gameID)
	if err != nil {
		ctx.Logger().Printf("JILIBet.CacheGameFindOne err:%v\n", err)
		rsp.Error = PGError{
			Code:    "3033",
			Message: "transaction error",
		}
		return rsp
	}

	ctx.Logger().Printf("PGCashTransferInOut.timeout.CacheGameFindOne=%v\n", time.Since(start).Seconds())
	if !isAdjustment {
		netAmount := winAmount.Sub(betAmount)
		domain, _ := utils.GetLoginDomain(mb.Uid)
		gm := modules.GameRecord{
			Id:             helper.GenId(),
			BillNoHash:     utils.Xxhash(betID, 0),
			BillNo:         betID,
			RoundId:        betID,
			PlatformBillNo: parentBetId,
			PlatformId:     g.PlatformId,
			PlatformName:   g.PlatformName,
			PlayerName:     playerName,
			Detail:         "[]",
			GameName:       g.EnName,
			GameCode:       gameID,
			ParentName:     mb.ParentName,
			ParentUid:      mb.ParentUid,
			Uid:            mb.Uid,
			Username:       mb.Username,
			Phone:          mb.Phone,
			Prefix:         utils.Prefix,
			CreatedAt:      ts.UnixMilli(),
			UpdatedAt:      ts.UnixMilli(),
			GameClass:      g.GameType,
			BetAmount:      betAmount.String(),
			ValidBetAmount: betAmount.String(),
			NetAmount:      netAmount.String(),
			Tester:         mb.Tester,
			State:          1,
			BetTime:        ts.UnixMilli(),
			SettleTime:     ts.UnixMilli(),
			Domain:         domain,
			ShopId:         uint64(mb.Sid),
			Node:           utils.GetOrderGameNode(g.PlatformName, mb.Uid, gameID),
		}
		bytes, _ := helper.JsonMarshal(gm)
		//err = utils.RocketPublish("game_record", bytes)
		_, err = utils.StreamXAdd("game_record", bytes)
		if err != nil {
			fmt.Println("RocketPublish", err)
		}
		ctx.Logger().Printf("PGCashTransferInOut.StreamXAdd.bytes=%v\n", string(bytes))
	}
	ctx.Logger().Printf("PGCashTransferInOut.timeout.GameRecord=%v\n", time.Since(start).Seconds())
	balance, _ = utils.MemberBalance(mb.Uid)
	fBalance, _ := balance.Truncate(2).Float64()
	rsp.Data = PGTransferData{
		CurrencyCode:       "PHP",
		BalanceAmount:      fBalance,
		UpdatedTime:        ut,
		RealTransferAmount: sRealTransferAmount,
	}
	ctx.Logger().Printf("PGCashTransferInOut.timeout.MemberBalance=%v\n", time.Since(start).Seconds())
	return rsp
}

// PGCashAdjustment 余额调整
func PGCashAdjustment(ctx *fasthttp.RequestCtx) PGResponse {

	playerName := string(ctx.PostArgs().Peek("player_name"))
	currencyCode := string(ctx.PostArgs().Peek("currency_code"))
	adjustmentID := string(ctx.PostArgs().Peek("adjustment_id"))
	transactionID := string(ctx.PostArgs().Peek("adjustment_transaction_id"))
	transferAmount := string(ctx.PostArgs().Peek("transfer_amount"))
	sRealTransferAmount := string(ctx.PostArgs().Peek("real_transfer_amount"))
	isValidateBet := string(ctx.PostArgs().Peek("is_validate_bet"))
	isAdjustment := string(ctx.PostArgs().Peek("is_adjustment"))
	adjustmentTime := string(ctx.PostArgs().Peek("adjustment_time"))

	ctx.Logger().Printf("PGCashAdjustment.adjustmentTime=%v", adjustmentTime)

	checkSession := false
	if isValidateBet == "True" || isAdjustment == "True" {
		checkSession = true
	} else {

	}
	rsp := pgCheckToken(ctx, checkSession)
	if rsp.Error != nil {
		return rsp
	}

	if sRealTransferAmount != transferAmount {
		rsp.Error = PGError{
			Code:    "3107",
			Message: "3107 err",
		}
		rsp.Data = nil
		return rsp
	}

	if currencyCode != "PHP" {
		rsp.Error = PGError{
			Code:    "1034",
			Message: "currency_code err",
		}
		rsp.Data = nil
		return rsp
	}

	playerId := utils.ParsePlayerId(playerName)
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		rsp.Error = PGError{
			Code:    "3004",
			Message: "playerName err",
		}
		rsp.Data = nil
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		rsp.Error = PGError{
			Code:    "3005",
			Message: "balance error",
		}
		return rsp
	}

	amount, err := decimal.NewFromString(transferAmount)
	if err != nil {
		rsp.Error = PGError{
			Code:    "3033",
			Message: "amount error",
		}
		return rsp
	}

	ts := utils.UTCUnixMilli(ctx)
	ut, _ := strconv.ParseInt(adjustmentTime, 10, 64)
	if amount.IsZero() {
		rsp.Error = nil
		data := PGAdjustData{
			UpdatedTime: ut,
		}
		data.BalanceBefore, _ = balance.Truncate(2).Float64()
		data.BalanceAfter, _ = balance.Truncate(2).Float64()
		data.AdjustAmount, _ = amount.Truncate(2).Float64()
		data.RealTransferAmount = sRealTransferAmount
		rsp.Data = data
		return rsp
	}

	cashTypes := []int{
		modules.TransactionAdjustPlus,
		modules.TransactionAdjustDiv,
	}
	trans, err := utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, transactionID, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		rsp.Error = PGError{
			Code:    "3033",
			Message: "transaction error",
		}
		return rsp
	}
	ctx.Logger().Printf("PGCashAdjustment.BetNSettleTransactionsByMap.transactionID=%v\n", transactionID)

	if err == nil {
		rsp.Error = nil
		data := PGAdjustData{
			UpdatedTime: ut,
		}
		balanceBefore, _ := decimal.NewFromString(trans[0].BeforeAmount)
		data.BalanceBefore, _ = balanceBefore.Truncate(2).Float64()
		balanceAfter, _ := decimal.NewFromString(trans[0].AfterAmount)
		data.BalanceAfter, _ = balanceAfter.Truncate(2).Float64()
		data.AdjustAmount, _ = amount.Truncate(2).Float64()
		data.RealTransferAmount = sRealTransferAmount
		rsp.Data = data
		return rsp
	}

	//todo pg 该接口不会传游戏，则默认作用在合规钱包
	transArg := utils.TransactionArg{
		BillNo:      transactionID,
		OperationNo: "",
		PlatformID:  modules.PG,
		Remark:      adjustmentID,
		Amount:      amount.Abs(),
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      true,
		Provider:    "pg",
		CashType:    modules.TransactionAdjustDiv,
	}
	if amount.IsNegative() {
		if balance.Add(amount).IsNegative() {
			rsp.Error = PGError{
				Code:    "3202",
				Message: "player balance not enough",
			}
			rsp.Data = nil
			return rsp
		}
		_, err = utils.TransactionSub(mb, transArg)
	} else {
		transArg.CashType = modules.TransactionAdjustPlus
		_, err = utils.TransactionAdd(mb, transArg)
	}
	//_, err = utils.TransactionAdjustExecWithMap(mb,
	//	transactionID, "", modules.PG, adjustmentID, balance, amount.Abs(), cashType, ts, 1)
	ctx.Logger().Printf("PGCashAdjustment.AdjustExecRes %s %v\n", transactionID, err)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			ctx.Logger().Printf("1062ERR pg %s %v", transactionID, err)
			rsp.Error = nil
			return rsp
		}

		rsp.Error = PGError{
			Code:    "3033",
			Message: "transaction error",
		}
		return rsp
	}

	data := PGAdjustData{
		UpdatedTime: ut,
	}
	data.BalanceBefore, _ = balance.Truncate(2).Float64()
	data.BalanceAfter, _ = balance.Add(amount).Truncate(2).Float64()
	data.AdjustAmount, _ = amount.Float64()
	data.RealTransferAmount = sRealTransferAmount
	rsp.Data = data
	return rsp
}

func pgCbGetConfig(ctx *fasthttp.RequestCtx) (utils.PlatCfg_t, error) {

	token := string(ctx.PostArgs().Peek("operator_token"))
	secretKey := string(ctx.PostArgs().Peek("secret_key"))

	config := utils.PlatConfig
	subConfig := utils.SubPlatConfig

	if token == subConfig.PG.OperatorToken && secretKey == subConfig.PG.SecretKey {
		return subConfig, nil
	}

	if token == config.PG.OperatorToken && secretKey == config.PG.SecretKey {
		return config, nil
	}

	fmt.Printf("pgCheckTokenFailed operator_token:%s secret_key:%s", token, secretKey)
	return utils.PlatCfg_t{}, errors.New("token err")
}
