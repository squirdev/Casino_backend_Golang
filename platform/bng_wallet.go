package platform

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/forgoer/openssl"

	"github.com/valyala/fastjson"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	bngLanguage = map[string]string{
		"zh_CN": "zh", //简体中文
		"en_US": "en", //英语
		"vi_VN": "vi", //越南语
		"pt_BR": "pt", //葡萄牙语
		"th_TH": "th", //泰语
		"ko_KR": "ko", //韩语
		"hi_IN": "hi", //印地语
		"in_ID": "id", //印尼语
	}
)

type single_bng_t struct{}

func (single_bng_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_bng_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func EncodeUsername(token, in string) string {
	if len(in) > 11 {
		return fmt.Sprintf("uid_%v", in)
	}
	dst, _ := openssl.DesECBEncrypt([]byte(in), []byte(token), openssl.PKCS7_PADDING)
	in = hex.EncodeToString(dst)
	return in
}

func DecodeUsername(token, in string) (string, error) {

	if strings.Contains(in, "uid") {
		return strings.TrimPrefix(in, fmt.Sprintf("%v_uid_", utils.Prefix)), nil
	}
	s, err := hex.DecodeString(in[4:])
	if err != nil {
		return in, err
	}

	dst, err := openssl.DesECBDecrypt(s, []byte(token), openssl.PKCS7_PADDING)
	if err != nil {
		return in, err
	}
	phone := string(dst)
	return phone, nil
}

func (single_bng_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	gameCode := args["gamecode"]
	config, curNode := utils.GetPlatConfig(args["uid"], "bng", gameCode)
	uname := EncodeUsername(config.BNG.AptToken[:8], args["phone"])
	token := utils.GenVenuePlayerId(curNode, uname)
	lang := bngLanguage[args["lang"]]

	requestURI := fmt.Sprintf("%s/%s/game.html?token=%s&game=%s&ts=%s&platform=%s&wl=%s&lang=%s",
		config.BNG.API, config.BNG.Projectname, token, gameCode, args["ms"], "mobile", config.BNG.Wl, lang)
	ctx.Logger().Printf("BNG.LaunchURL curNode=%d, requestURI=%s", curNode, requestURI)

	return requestURI, nil
}

func Bng(ctx *fasthttp.RequestCtx) BngResponse {

	resp := BngResponse{
		Error: BngError{
			Code: "OTHER_EXCEED",
		},
	}
	var p fastjson.Parser
	v, err := p.ParseBytes([]byte(ctx.PostBody()))
	if err != nil {
		fmt.Println("ParseBytes ", err)
		return resp
	}

	action := string(v.GetStringBytes("name"))
	switch action {
	case "login": //登录
		return bngLogin(ctx)
	case "transaction": //账变
		return bngTransaction(ctx)
	case "rollback": //回滚
		return bngRollback(ctx)
	case "getbalance": //获取余额
		return bngBalance(ctx)
	}

	return resp
}

/*
	{
	    "name": "login",
	    "uid": "",           // string, [0-9a-zA-Z]{35}, 唯一请求ID
	    "token": "",         // string, 由营运商生成并用于验证玩家
	    "session": "",       // string, [0-9a-zA-Z]{32}, 游戏session的ID
	    "game_id": "",       // string, 由平台提供关于游戏的数字ID
	    "game_name": "",     // string, 游戏名称，包含游戏名和供应商的缩写，例如: gods_temple_provider1
	    "provider_id": "",   // string, 游戏供应商ID
	    "provider_name": "", // string, 游戏供应商名称
	    "c_at": "",          // string, ISO-8601 datetime ("YYYY-MM-DDThh:mm:ss±hh:mm"), 指令生成时间
	    "sent_at": "",       // string, ISO-8601 datetime ("YYYY-MM-DDThh:mm:ss±hh:mm"), 指令发送时间
	    "args": {
	        "platform": ""   // string, 玩家使用什么设备进行游戏，DESKTOP|MOBILE 之一
	    }
	}
*/
func bngLogin(ctx *fasthttp.RequestCtx) BngResponse {

	resp := BngResponse{
		Error: BngError{
			Code: "GAME_NOT_ALLOWED",
		},
	}
	ctx.Logger().Printf("bng req login req:%s", string(ctx.PostBody()))
	req := BngLoginRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("bng req login format err=%s", err.Error())
		return resp
	}

	//与第三方一致
	resp.UID = req.UID
	mb, err := bngMemberFindByCb("Login", req.Token)
	if err != nil {
		resp.Error = BngError{
			Code: "INVALID_TOKEN",
		}
		ctx.Logger().Printf("bng req login hit err=%s", err.Error())
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Error = BngError{
			Code: "GAME_NOT_ALLOWED",
		}
		ctx.Logger().Printf("bng req login balance find err=%s", err.Error())
		return resp
	}

	if balance.LessThan(decimal.Zero) {
		balance = decimal.Zero
	}

	resp.Player = BngPlayer{
		ID:       req.Token,
		Currency: "PHP",
		Mode:     "REAL",
	}
	resp.Balance = BngBalance{
		Value:   balance.Truncate(3).String(),
		Version: time.Now().UnixMilli(),
	}
	resp.Error = nil

	ctx.Logger().Printf("bng req login res %+v", resp)
	return resp
}

/*
	{
	    "name": "getbalance",
	    "uid": "",                  // string, [0-9a-zA-Z]{35}, 唯一请求ID
	    "token": "",                // string, 由营运商生成并用于验证玩家
	    "session": "",              // string, [0-9a-zA-Z]{32}, 游戏session的ID
	    "game_id": "",              // string, 由平台提供关于游戏的数字ID
	    "game_name": "",            // string, 游戏名称，包含游戏名和供应商的缩写，例如: gods_temple_provider1
	    "provider_id": "",          // string, 游戏供应商ID
	    "provider_name": "",        // string, 游戏供应商名称
	    "c_at": "",                 // string, ISO-8601 datetime ("YYYY-MM-DDThh:mm:ss±hh:mm"), 指令生成时间
	    "sent_at": "",              // string, ISO-8601 datetime ("YYYY-MM-DDThh:mm:ss±hh:mm"), 指令发送时间
	    "args": {
	       "player": {
	           "id": "",            // string, [-_*@.0-9a-zA-Z]+, 玩家在营运方资料库的ID
	           "currency": "",      // string, ISO-4217的货币代码, 例如: USD, CNY, TWD
	           "mode": "",          // string, "FUN" 或 "REAL", 预设为 "REAL"。玩家的模式。"FUN" 娱乐模式玩家使用虚拟的货币进行游戏, "REAL" 真钱模式玩家使用真实的货币进行游戏
	           "is_test": false,    // boolean, 预设为false, 在此指玩家是否为测试或正式玩家。请注意, 所有 'is_test: false' 的玩家都会纳入正式环境的对帐数据
	           "brand": ""          // string, [-_*@.0-9a-zA-Z]+, 站点名称; 在login响应内容之中接收到的站点名称或 '*' 为预设值
	         },
	       "tag": ""                // string, [-_*@.0-9a-zA-Z]+ 在login响应内容之中接收到的自定义的session标签
	    }
	}
*/
func bngBalance(ctx *fasthttp.RequestCtx) BngResponse {

	resp := BngResponse{
		Error: BngError{
			Code: "SESSION_CLOSED",
		},
	}
	req := BngBalanceRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		resp.Error = BngError{
			Code: "INVALID_TOKEN",
		}
		ctx.Logger().Printf("bng req balance format err=%s", err.Error())
		return resp
	}

	//与第三方一致
	resp.UID = req.UID
	mb, err := bngMemberFindByCb("Balance", req.Token)
	if err != nil {
		resp.Error = BngError{
			Code: "INVALID_TOKEN",
		}
		ctx.Logger().Printf(err.Error())
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Error = BngError{
			Code: "GAME_NOT_ALLOWED",
		}
		ctx.Logger().Printf("bng req balance balance find err=%s", err.Error())
		return resp
	}

	resp.Balance = BngBalance{
		Value:   balance.Truncate(3).String(),
		Version: time.Now().UnixMilli(),
	}
	resp.Error = nil
	return resp
}

/*
	{
	    "name": "transaction",
	    "uid": "",                    // string, [0-9a-zA-Z]{35}, 唯一请求ID
	    "token": "",                  // string, 由营运商生成并用于验证玩家
	    "session": "",                // string, [0-9a-zA-Z]{32}, 游戏session的ID
	    "game_id": "",                // string, 由平台提供关于游戏的数字ID
	    "game_name": "",              // string, 游戏名称，包含游戏名和供应商的缩写，例如 gods_temple_provider1
	    "provider_id": "",            // string, 游戏供应商ID
	    "provider_name": "",          // string, 游戏供应商名称
	    "c_at": "",                   // string, ISO-8601 datetime ("YYYY-MM-DDThh:mm:ss±hh:mm"), 指令生成时间
	    "sent_at": "",                // string, ISO-8601 datetime ("YYYY-MM-DDThh:mm:ss±hh:mm"), 指令发送时间
	    "args": {
	        "bet": null,              // decimal string 或 null
	        "win": null,              // decimal string 或 null
	        "round_started": true,    // boolean, 表示当前游戏的动作是否为开始游戏回合
	        "round_finished": true,   // boolean, 表示当前游戏的动作是否为结束游戏回合
	        "round_id": 1,            // biginteger
	        "bonus": {                // 如果不是奖金注单则为null
	            "campaign": "",          // string, 活动系列名称
	            "source": "OPERATOR",    // string, 将会是 OPERATOR/PROVIDER其中之一, 这代表由哪一方创立了奖金
	            "bonus_id":              // biginteger, 奖励ID，由我们平台的游戏服务器生成
	            "ext_bonus_id": "",      // string, 营运商(如果source=OPERATOR)或是供应商(如果source=PROVIDER)生成的奖金ID
	            "bonus_type": "",        // string, 奖励类型, 其中之一: "FIXED_FREEBET", "FLEXIBLE_FREEBET", "FEATURE_FREESPINS", "AWARD", "SOUVENIR"
	            "event": "",             // string, "TOURNAMENT", "DAILY_REWARD", "JACKPOT", "LOTTERY", "WHEEL", "OPERATOR" 其中之一
	            "start_date": "",        // string, ISO-8601 或 null
	            "end_date": "",          // string, ISO-8601 或 null
	            "total_bet": null        // decimal string, 仅适用于 "FIXED_FREEBET", "FLEXIBLE_FREEBET", "FEATURE_FREESPINS" 奖励类型, 否则 - null
	            "total_win": null,       // decimal string, 仅适用于 "AWARD", "SOUVENIR" 奖励类型, 否则 - null
	            "played_bet": "0",       // decimal string, 奖励当前的累积投注金额
	            "played_win": "0",       // decimal string, 奖励当前的累积奖金金额
	            "status": ""             // string, "STARTED", "FINISHED" 其中之一
	        },
	        "player": {
	           "id": "",              // string, [-_*@.0-9a-zA-Z]+, 玩家在营运方资料库的ID
	           "currency": "",        // string, ISO-4217的货币代码, 例如: USD, CNY, TWD
	           "mode": "",            // string, FUN" 或 "REAL", 预设为 "REAL"。玩家的模式。"FUN" 娱乐模式玩家使用虚拟的货币进行游戏, "REAL" 真钱模式玩家使用真实的货币进行游戏
	           "is_test": false,      // boolean, 预设为false, 在此指玩家是否为测试或正式玩家。请注意，所有 'is_test: false' 的玩家都会纳入正式环境的对帐数据
	           "brand": ""            // string, [-_*@.0-9a-zA-Z]+, 站点名称; 在login响应内容之中接收到的站点名称或 '*' 为预设值
	        },
	        "tag": ""                 // string, [-_*@.0-9a-zA-Z]+ 在login响应内容之中接收到的自定义的session标签
	    }
	}
*/
func bngTransaction(ctx *fasthttp.RequestCtx) BngResponse {

	resp := BngResponse{
		Error: BngError{
			Code: "OTHER_EXCEED",
		},
	}
	req := BngTransactionRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("bng req transaction format err=%s", err.Error())
		return resp
	}

	ts := ctx.Time()
	//与第三方一致
	resp.UID = req.UID
	mb, err := bngMemberFindByCb("Transaction", req.Token)
	if err != nil {
		resp.Error = BngError{
			Code: "INVALID_TOKEN",
		}
		ctx.Logger().Printf(err.Error())
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Error = BngError{
			Code: "GAME_NOT_ALLOWED",
		}
		ctx.Logger().Printf("bng req transaction balance find err=%s", err.Error())
		return resp
	}

	var (
		betAmount = decimal.Zero
		winAmount = decimal.Zero
	)
	b, ok := req.Args.Bet.(string)
	if ok {
		betAmount, err = decimal.NewFromString(b)
		if err != nil {
			resp.Error = BngError{
				Code: "GAME_NOT_ALLOWED",
			}
			ctx.Logger().Printf("bng req transaction betAmount err=%s", err.Error())
			return resp
		}

		betAmount = betAmount.Abs()
	}
	//bonus!=null 只需要加win
	if req.Args.Bonus.BonusType != "" {
		betAmount = decimal.Zero
	}

	w, ok := req.Args.Win.(string)
	if ok {
		winAmount, err = decimal.NewFromString(w)
		if err != nil {
			resp.Error = BngError{
				Code: "GAME_NOT_ALLOWED",
			}
			ctx.Logger().Printf("bng req transaction winAmount err=%s", err.Error())
			return resp
		}

		winAmount = winAmount.Abs()
	}

	isExec := true
	if betAmount.IsZero() {
		// 投注，派彩金额均为0，无需处理
		if winAmount.IsZero() {
			isExec = false
		}
	}

	//额度检查
	if balance.LessThan(betAmount) {
		resp.Error = BngError{
			Code: "FUNDS_EXCEED",
		}
		ctx.Logger().Printf("bng req transaction balance not enough")
		return resp
	}

	//下注同时派奖
	billNo := req.UID
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, billNo, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		ctx.Logger().Printf("bngTransaction.TransactionMapFindOne.err=%v\n", err)
		resp.Error = BngError{
			Code: "OTHER_EXCEED",
		}
		return resp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		//重复
		resp.Balance = BngBalance{
			Value:   balance.Truncate(3).String(),
			Version: time.Now().UnixMilli(),
		}
		resp.Error = nil
		return resp
	}

	if isExec {
		curGame, _ := utils.CacheGameFindOne("bng", req.GameID)
		transArg := utils.TransactionBetAndPayoutArg{
			BillNo:      billNo,
			OperationNo: "",
			PlatformID:  modules.BngSlot,
			BetAmount:   betAmount.Abs(),
			PriceAmount: winAmount.Abs(),
			CreatedAt:   ts.UnixMilli(),
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(curGame),
			Provider:    "bng",
		}
		err = utils.TransactionBetAndPayout(mb, transArg)
		//err = utils.TransactionSlotBetNSettleExecWithMap(mb,
		//	billNo, "", modules.BngSlot, balance, betAmount.Abs(), winAmount.Abs(), ts.UnixMilli(), 1)
		if err != nil {
			if strings.HasPrefix(err.Error(), "Error 1062") {
				//重复
				resp.Balance = BngBalance{
					Value:   balance.Truncate(3).String(),
					Version: time.Now().UnixMilli(),
				}
				resp.Error = nil
				return resp
			}

			resp.Error = BngError{
				Code: "OTHER_EXCEED",
			}
			ctx.Logger().Printf("bng req transaction settle exec err=%s", err.Error())
			return resp
		}
	}

	netAmount := winAmount.Sub(betAmount)
	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		PlatformBillNo: billNo,
		PlatformId:     modules.BngSlot,
		PlatformName:   "bng",
		PlayerName:     req.Args.Player.ID,
		Detail:         "[]",
		GameName:       bngGameName[req.GameID],
		GameCode:       req.GameID,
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
		Node:           utils.GetOrderGameNode("bng", mb.Uid, req.GameID),
	}

	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	//查询最新额度
	balance, _ = utils.MemberBalance(mb.Uid)
	resp.Balance = BngBalance{
		Value:   balance.Truncate(3).String(),
		Version: time.Now().UnixMilli(),
	}
	resp.Error = nil
	return resp
}

/*
	{
	    "name": "rollback",
	    "uid": "",                    // string, [0-9a-zA-Z]{35}, 唯一请求ID
	    "token": "",                  // string, 由营运商生成并用于验证玩家
	    "session": "",                // string, [0-9a-zA-Z]{32}, 游戏session的ID
	    "game_id": "",                // string, 由平台提供关于游戏的数字ID
	    "game_name": "",              // string, 游戏名称，包含游戏名和供应商的缩写, 例如: gods_temple_provider1
	    "provider_id": "",            // string, 游戏供应商ID
	    "provider_name": "",          // string, 游戏供应商名称
	    "c_at": "",                   // string, ISO-8601 datetime ("YYYY-MM-DDThh:mm:ss±hh:mm"), 指令生成时间
	    "sent_at": "",                // string, ISO-8601 datetime ("YYYY-MM-DDThh:mm:ss±hh:mm"), 指令发送时间
	    "args": {
	        "transaction_uid": "",    // string, 需要被回滚的transaction(交易)ID
	        "bet": null,              // decimal string 或 null
	        "win": null,              // decimal string 或 null
	        "round_started": true,    // boolean, 表示当前游戏的动作是否为开始游戏回合
	        "round_finished": true,   // boolean, 表示当前游戏的动作是否为结束游戏回合
	        "round_id": 1,            // biginteger
	        "bonus": null,            // 一直等于null
	        "player": {
	           "id": "",              // string, [-_*@.0-9a-zA-Z]+, 玩家在营运方资料库的ID
	           "currency": "",        // string, ISO-4217的货币代码, 例如: USD, CNY, TWD
	           "mode": "",            // string, "FUN" 或 "REAL", 预设为 "REAL"。玩家的模式。"FUN" 娱乐模式玩家使用虚拟的货币进行游戏, "REAL" 真钱模式玩家使用真实的货币进行游戏
	           "is_test": false,      // boolean, 预设为false, 在此指玩家是否为测试或正式玩家。请注意, 所有 'is_test: false' 的玩家都会纳入正式环境的对帐数据
	           "brand": ""            // string, [-_*@.0-9a-zA-Z]+, 站点名称; 在login响应内容之中接收到的站点名称或 '*' 为预设值
	        },
	        "tag": ""                 // string, [-_*@.0-9a-zA-Z]+ 在login响应内容之中接收到的自定义的session标签
	    }
	}
*/
func bngRollback(ctx *fasthttp.RequestCtx) BngResponse {

	resp := BngResponse{
		Error: BngError{
			Code: "OTHER_EXCEED",
		},
	}
	req := BngRollbackRequest{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("bng req rollback format err=%s", err.Error())
		return resp
	}

	ts := ctx.Time()
	//与第三方一致
	resp.UID = req.UID
	mb, err := bngMemberFindByCb("Transaction", req.Token)
	if err != nil {
		resp.Error = BngError{
			Code: "INVALID_TOKEN",
		}
		ctx.Logger().Printf(err.Error())
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Error = BngError{
			Code: "GAME_NOT_ALLOWED",
		}
		ctx.Logger().Printf("bng req rollback balance find err=%s", err.Error())
		return resp
	}

	var (
		betAmount = decimal.Zero
		winAmount = decimal.Zero
	)
	b, ok := req.Args.Bet.(string)
	if ok {
		betAmount, err = decimal.NewFromString(b)
		if err != nil {
			resp.Error = BngError{
				Code: "GAME_NOT_ALLOWED",
			}
			ctx.Logger().Printf("bng req rollback betAmount err=%s", err.Error())
			return resp
		}

		betAmount = betAmount.Abs()
	}

	w, ok := req.Args.Win.(string)
	if ok {
		winAmount, err = decimal.NewFromString(w)
		if err != nil {
			resp.Error = BngError{
				Code: "GAME_NOT_ALLOWED",
			}
			ctx.Logger().Printf("bng req rollback winAmount err=%s", err.Error())
			return resp
		}

		winAmount = winAmount.Abs()
	}

	billNo := req.Args.Uid
	amount := betAmount.Sub(winAmount)
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, billNo, "", "", 1)
	if err != nil {
		resp.Balance = BngBalance{
			Value:   balance.Truncate(3).String(),
			Version: time.Now().UnixMilli(),
		}
		resp.Error = nil
		return resp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionSettledBetCancel, mb.Uid, billNo, "", "", 1)
	if err == nil {
		//重复
		resp.Balance = BngBalance{
			Value:   balance.Truncate(3).String(),
			Version: time.Now().UnixMilli(),
		}
		resp.Error = nil
		return resp
	}

	curGame, _ := utils.CacheGameFindOne("bng", req.GameID)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  modules.BngSlot,
		Amount:      amount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "bng",
		CashType:    modules.TransactionSettledBetCancel,
	}
	err = utils.TransactionSettleCancel(mb, transArg)
	//err = utils.TransactionSlotBetNSettleCancelExecWithMap(mb, billNo, "", modules.BngSlot, modules.TransactionSettledBetCancel, balance, amount, ts.UnixMilli(), 1)
	if err != nil {
		ctx.Logger().Printf("bngRollback.TransactionSlotBetNSettleCancelExec.err=%v\n", err)
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Balance = BngBalance{
				Value:   balance.Truncate(3).String(),
				Version: time.Now().UnixMilli(),
			}
			resp.Error = nil
			return resp
		}
		return resp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(billNo, 0),
		"bill_no":          billNo,
		"state":            2,
		"bet_amount":       betAmount.String(),
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"rebate_amount":    "0",
		"updated_at":       ts.UnixMilli(),
	}
	bytes, _ := helper.JsonMarshal(record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}
	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Error = BngError{
			Code: "GAME_NOT_ALLOWED",
		}
		ctx.Logger().Printf("bng req rollback balance find 2 err=%s", err.Error())
		return resp
	}
	resp.Balance = BngBalance{
		Value:   balance.Truncate(3).String(),
		Version: time.Now().UnixMilli(),
	}
	resp.Error = nil
	return resp
}

func bngMemberFindByCb(action, token string) (modules.Member, error) {

	var (
		phone string
		mb    modules.Member
	)

	//"fat_9271231234"
	//"fat2_9271231234"
	//"uat_uid_398671309692724881"
	//"uat2_uid_398671309692724881"
	curToken := token
	if strings.Contains(token, "uid") {
		curToken = strings.ReplaceAll(token, "_uid_", "_")
		uname := utils.ParsePlayerId(curToken)
		return utils.MemberFindOne(uname)
	}

	uname := utils.ParsePlayerId(curToken)
	fmt.Printf("bng req:%s token:%s tokenParsed:%s uname:%s", action, token, curToken, uname)
	payload, err := hex.DecodeString(uname)
	if err != nil {
		return mb, fmt.Errorf("bng req:%s decodeString error: %s", action, err.Error())
	}

	dst, err := openssl.DesECBDecrypt(payload, []byte(utils.SubPlatConfig.BNG.AptToken[:8]), openssl.PKCS7_PADDING)
	if err != nil {
		fmt.Printf("bng req:%s token:%s subplat decrypt error: %s \n", action, token, err.Error())
	} else {
		phone = string(dst)
		mb, err = utils.MemberFindOne(phone)
		if err != nil {
			fmt.Printf("bng req:%s phone:%s subplat member find error: %s \n", action, phone, err.Error())
		}
		if mb.Uid != "" {
			return mb, nil
		}
	}

	//再次校验主线路
	dst, err = openssl.DesECBDecrypt(payload, []byte(utils.PlatConfig.BNG.AptToken[:8]), openssl.PKCS7_PADDING)
	if err != nil {
		return mb, fmt.Errorf("bng req:%s token:%s plat decrypt error: %s", action, token, err.Error())
	}

	phone = string(dst)
	mb, _ = utils.MemberFindOne(phone)
	if mb.Uid != "" {
		return mb, nil
	}

	return mb, nil
}
