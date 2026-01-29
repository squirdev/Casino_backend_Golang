package platform

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"game/modules"
	"game/utils"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

// GalaxsysAuth 用户认证处理
func GalaxsysAuth(ctx *fasthttp.RequestCtx) interface{} {
	fmt.Printf("GalaxsysAuth.start: received request from %s\n", ctx.RemoteAddr())
	fmt.Printf("GalaxsysAuth.request_body: %s\n", string(ctx.PostBody()))

	var req GalaxsysAuthenticateRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		fmt.Printf("GalaxsysAuth.json_unmarshal_error: %v\n", err)
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	fmt.Printf("GalaxsysAuth.parsed_request: TKN=%s, PRID=%d\n", req.TKN, req.PRID)

	// 验证token格式
	prefix := utils.Prefix + "_"
	fmt.Printf("GalaxsysAuth.token_validation: expected_prefix=%s, actual_token=%s\n", prefix, req.TKN)

	if !strings.HasPrefix(req.TKN, prefix) {
		fmt.Printf("GalaxsysAuth.token_format_error: token does not start with expected prefix\n")
		return GalaxsysErrorResponse{
			Err: 2, // Session Not Found or Expired
			Msg: "Invalid token format",
		}
	}

	// 提取手机号
	phone := req.TKN[len(prefix):]
	fmt.Printf("GalaxsysAuth.extracted_phone: %s\n", phone)

	if phone == "" {
		fmt.Printf("GalaxsysAuth.empty_phone_error: extracted phone is empty\n")
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 验证用户是否存在
	fmt.Printf("GalaxsysAuth.member_lookup: looking up member with phone=%s\n", phone)
	member, err := utils.MemberFindOne(phone)
	if err != nil {
		fmt.Printf("GalaxsysAuth.member_not_found: phone=%s, error=%v\n", phone, err)
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	fmt.Printf("GalaxsysAuth.member_found: phone=%s, member_uid=%s\n", phone, member.Uid)

	// 获取用户余额
	fmt.Printf("GalaxsysAuth.getting_balance: phone=%s, uid=%s\n", phone, member.Uid)
	balance, err := utils.MemberBalance(member.Uid)
	if err != nil {
		fmt.Printf("GalaxsysAuth.balance_error: phone=%s, uid=%s, error=%v\n", phone, member.Uid, err)
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Failed to get balance",
		}
	}

	// 统一余额精度处理
	balanceFloat, _ := balance.Truncate(2).Float64()
	fmt.Printf("GalaxsysAuth.balance_retrieved: phone=%s, balance=%f\n", phone, balanceFloat)

	response := GalaxsysAuthenticateResponse{
		Err: 1,
		Msg: "Success",
		TKN: req.TKN,
		PID: member.Uid, // 使用用户的唯一标识符作为玩家ID
		CID: "PHP",      // 货币标识符，根据您的系统配置调整
		BLN: balanceFloat,
		ISR: false, // 根据您的业务逻辑设置
	}

	fmt.Printf("GalaxsysAuth.success: returning response=%+v\n", response)
	return response
}

// GalaxsysBalance 获取余额处理
func GalaxsysBalance(ctx *fasthttp.RequestCtx) interface{} {
	ctx.Logger().Printf("GalaxsysBalance.start: received request from %s\n", ctx.RemoteAddr())
	ctx.Logger().Printf("GalaxsysBalance.request_body: %s\n", string(ctx.PostBody()))

	var req GalaxsysGetBalanceRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		ctx.Logger().Printf("GalaxsysBalance.json_unmarshal_error: %v\n", err)
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	ctx.Logger().Printf("GalaxsysBalance.parsed_request: TKN=%s\n", req.TKN)

	// 验证token格式
	prefix := utils.Prefix + "_"
	if !strings.HasPrefix(req.TKN, prefix) {
		return GalaxsysErrorResponse{
			Err: 2, // Session Not Found or Expired
			Msg: "Invalid token format",
		}
	}

	// 提取手机号
	phone := req.TKN[len(prefix):]
	if phone == "" {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 验证用户是否存在
	_, err := utils.MemberFindOne(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 获取用户余额
	ctx.Logger().Printf("GalaxsysBalance.getting_balance: phone=%s\n", phone)
	balance, err := utils.MemberBalance(phone)
	if err != nil {
		ctx.Logger().Printf("GalaxsysBalance.balance_error: phone=%s, error=%v\n", phone, err)
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 统一余额精度处理
	balanceFloat, _ := balance.Truncate(2).Float64()
	ctx.Logger().Printf("GalaxsysBalance.balance_retrieved: phone=%s, balance=%f\n", phone, balanceFloat)

	response := GalaxsysGetBalanceResponse{
		Code:    1,
		Msg:     "Success",
		Balance: balanceFloat,
	}

	ctx.Logger().Printf("GalaxsysBalance.success: returning response=%+v\n", response)
	return response
}

// GalaxsysBet 投注处理
func GalaxsysBet(ctx *fasthttp.RequestCtx) interface{} {
	ctx.Logger().Printf("GalaxsysBet.start: received request from %s\n", ctx.RemoteAddr())
	ctx.Logger().Printf("GalaxsysBet.request_body: %s\n", string(ctx.PostBody()))

	var req GalaxsysBetRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		ctx.Logger().Printf("GalaxsysBet.json_unmarshal_error: %v\n", err)
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	ctx.Logger().Printf("GalaxsysBet.parsed_request: TKN=%s, Round=%s, GameID=%s, Amount=%f\n",
		req.TKN, req.Round, req.GameID, req.Amount)

	// 验证token格式
	prefix := utils.Prefix + "_"
	if !strings.HasPrefix(req.TKN, prefix) {
		return GalaxsysErrorResponse{
			Err: 2, // Session Not Found or Expired
			Msg: "Invalid token format",
		}
	}

	// 提取手机号
	phone := req.TKN[len(prefix):]
	if phone == "" {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 验证用户是否存在
	mb, err := utils.MemberFindOne(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 获取当前余额
	balance, err := utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 执行投注交易
	amount := decimal.NewFromFloat(req.Amount)
	ts := time.Now().UnixMilli()
	ctx.Logger().Printf("GalaxsysBet.executing_bet: phone=%s, round=%s, game_id=%s, amount=%f, platform=%s\n",
		phone, req.Round, req.GameID, req.Amount, GalaxsysSlot)

	curGame, _ := utils.CacheGameFindOne("galaxsys", req.GameID)
	transArg := utils.TransactionArg{
		BillNo:      req.Round,
		OperationNo: "",
		PlatformID:  GalaxsysSlot,
		Amount:      amount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "galaxsys",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, req.Round, req.GameID, "", GalaxsysSlot, balance, amount, ts, 1)
	if err != nil {
		ctx.Logger().Printf("GalaxsysBet.transaction_failed: phone=%s, error=%v\n", phone, err)
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	ctx.Logger().Printf("GalaxsysBet.transaction_success: phone=%s, round=%s\n", phone, req.Round)

	// 获取更新后的余额
	balance, err = utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 统一余额精度处理
	balanceFloat, _ := balance.Truncate(2).Float64()

	// 创建游戏记录
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		Phone:          phone,
		PlatformId:     GalaxsysSlot,
		GameCode:       req.GameID,
		RoundId:        req.Round,
		BetAmount:      fmt.Sprintf("%.2f", req.Amount),
		NetAmount:      "0.00",
		ValidBetAmount: fmt.Sprintf("%.2f", req.Amount),
		BetTime:        time.Now().UnixMilli(),
		State:          1,
		SettleTime:     time.Now().UnixMilli(),
		CreatedAt:      time.Now().UnixMilli(),
		UpdatedAt:      time.Now().UnixMilli(),
	}

	// 发布游戏记录到Redis Stream
	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	return GalaxsysBetResponse{
		Code:    1,
		Msg:     "Success",
		Balance: balanceFloat,
	}
}

// GalaxsysResult 结果处理
func GalaxsysResult(ctx *fasthttp.RequestCtx) interface{} {
	var req GalaxsysResultRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 验证token格式
	prefix := utils.Prefix + "_"
	if !strings.HasPrefix(req.TKN, prefix) {
		return GalaxsysErrorResponse{
			Err: 2, // Session Not Found or Expired
			Msg: "Invalid token format",
		}
	}

	// 提取手机号
	phone := req.TKN[len(prefix):]
	if phone == "" {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 验证用户是否存在
	mb, err := utils.MemberFindOne(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 获取当前余额
	balance, err := utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 执行结算交易
	ts := time.Now().UnixMilli()
	amount := decimal.NewFromFloat(req.Amount)
	curGame, _ := utils.CacheGameFindOne("galaxsys", req.GameID)
	transArg := utils.TransactionArg{
		BillNo:      req.Round,
		OperationNo: "",
		PlatformID:  modules.GalaxsysSlot,
		Amount:      amount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "galaxsys",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, req.Round, req.GameID, "", GalaxsysSlot, balance, amount, ts, 1)
	if err != nil {
		ctx.Logger().Printf("GalaxsysResult.TransactionPayout.ERR %s %v", req.Round, err)
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 获取更新后的余额
	balance, err = utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 统一余额精度处理
	balanceFloat, _ := balance.Truncate(2).Float64()

	// 创建游戏记录
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		Phone:          phone,
		PlatformId:     modules.GalaxsysSlot,
		GameCode:       req.GameID,
		RoundId:        req.Round,
		BetAmount:      "0.00",
		NetAmount:      fmt.Sprintf("%.2f", req.Amount),
		ValidBetAmount: "0.00",
		BetTime:        time.Now().UnixMilli(),
		State:          1,
		SettleTime:     time.Now().UnixMilli(),
		CreatedAt:      time.Now().UnixMilli(),
		UpdatedAt:      time.Now().UnixMilli(),
	}

	// 发布游戏记录到Redis Stream
	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	return GalaxsysResultResponse{
		Code:    1,
		Msg:     "Success",
		Balance: balanceFloat,
	}
}

// GalaxsysBetAndResult 投注和结果处理
func GalaxsysBetAndResult(ctx *fasthttp.RequestCtx) interface{} {
	var req GalaxsysBetAndResultRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 验证token格式
	prefix := utils.Prefix + "_"
	if !strings.HasPrefix(req.TKN, prefix) {
		return GalaxsysErrorResponse{
			Err: 2, // Session Not Found or Expired
			Msg: "Invalid token format",
		}
	}

	// 提取手机号
	phone := req.TKN[len(prefix):]
	if phone == "" {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 验证用户是否存在
	mb, err := utils.MemberFindOne(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 获取当前余额
	balance, err := utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 执行投注交易
	betAmount := decimal.NewFromFloat(req.BetAmount)
	ts := time.Now().UnixMilli()
	curGame, _ := utils.CacheGameFindOne("galaxsys", req.GameID)
	transArg := utils.TransactionArg{
		BillNo:      req.Round,
		OperationNo: "",
		PlatformID:  modules.GalaxsysSlot,
		Amount:      betAmount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "galaxsys",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, req.Round, req.GameID, "", GalaxsysSlot, balance, betAmount, ts, 1)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 执行结算交易
	winAmount := decimal.NewFromFloat(req.WinAmount)
	payoutArg := utils.TransactionArg{
		BillNo:      req.Round,
		OperationNo: "",
		PlatformID:  modules.GalaxsysSlot,
		Amount:      winAmount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "galaxsys",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, payoutArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, req.Round, req.GameID, "", "321", balance, winAmount, ts, 1)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 获取更新后的余额
	balance, err = utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 统一余额精度处理
	balanceFloat, _ := balance.Truncate(2).Float64()

	// 创建游戏记录
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		Phone:          phone,
		PlatformId:     GalaxsysSlot,
		GameCode:       req.GameID,
		RoundId:        req.Round,
		BetAmount:      fmt.Sprintf("%.2f", req.BetAmount),
		NetAmount:      fmt.Sprintf("%.2f", req.WinAmount),
		ValidBetAmount: fmt.Sprintf("%.2f", req.BetAmount),
		BetTime:        time.Now().UnixMilli(),
		State:          1,
		SettleTime:     time.Now().UnixMilli(),
		CreatedAt:      time.Now().UnixMilli(),
		UpdatedAt:      time.Now().UnixMilli(),
	}

	// 发布游戏记录到Redis Stream
	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	return GalaxsysBetAndResultResponse{
		Code:    1,
		Msg:     "Success",
		Balance: balanceFloat,
	}
}

// GalaxsysCancel 取消处理
func GalaxsysCancel(ctx *fasthttp.RequestCtx) interface{} {
	var req GalaxsysCancelRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 验证token格式
	prefix := utils.Prefix + "_"
	if !strings.HasPrefix(req.TKN, prefix) {
		return GalaxsysErrorResponse{
			Err: 2, // Session Not Found or Expired
			Msg: "Invalid token format",
		}
	}

	// 提取手机号
	phone := req.TKN[len(prefix):]
	if phone == "" {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 验证用户是否存在
	mb, err := utils.MemberFindOne(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 获取当前余额
	balance, err := utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 执行取消交易（退还金额）
	ts := time.Now().UnixMilli()
	amount := decimal.NewFromFloat(req.Amount)
	curGame, _ := utils.CacheGameFindOne("galaxsys", req.GameID)
	transArg := utils.TransactionArg{
		BillNo:      req.Round,
		OperationNo: "",
		PlatformID:  modules.GalaxsysSlot,
		Amount:      amount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "galaxsys",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, req.Round, req.GameID, "", GalaxsysSlot, balance, amount, ts, 1)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 获取更新后的余额
	balance, err = utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 统一余额精度处理
	balanceFloat, _ := balance.Truncate(2).Float64()

	return GalaxsysCancelResponse{
		Code:    1,
		Msg:     "Success",
		Balance: balanceFloat,
	}
}

// GalaxsysPromoWin 促销获胜处理
func GalaxsysPromoWin(ctx *fasthttp.RequestCtx) interface{} {
	var req GalaxsysPromoWinRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 验证token格式
	prefix := utils.Prefix + "_"
	if !strings.HasPrefix(req.TKN, prefix) {
		return GalaxsysErrorResponse{
			Err: 2, // Session Not Found or Expired
			Msg: "Invalid token format",
		}
	}

	// 提取手机号
	phone := req.TKN[len(prefix):]
	if phone == "" {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 验证用户是否存在
	mb, err := utils.MemberFindOne(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 4, // Wrong Player Id
			Msg: "User not found",
		}
	}

	// 获取当前余额
	balance, err := utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 执行促销获胜交易
	ts := time.Now().UnixMilli()
	amount := decimal.NewFromFloat(req.Amount)
	curGame, _ := utils.CacheGameFindOne("galaxsys", req.GameID)
	transArg := utils.TransactionArg{
		BillNo:      req.Round,
		OperationNo: "",
		PlatformID:  modules.GalaxsysSlot,
		Amount:      amount,
		CreatedAt:   ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "galaxsys",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, req.Round, req.GameID, "", GalaxsysSlot, balance, amount, ts, 1)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 获取更新后的余额
	balance, err = utils.MemberBalance(phone)
	if err != nil {
		return GalaxsysErrorResponse{
			Err: 999, // General Error
			Msg: "Invalid request format",
		}
	}

	// 统一余额精度处理
	balanceFloat, _ := balance.Truncate(2).Float64()

	// 创建游戏记录
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		Phone:          phone,
		PlatformId:     GalaxsysSlot,
		GameCode:       req.GameID,
		RoundId:        req.Round,
		BetAmount:      "0.00",
		NetAmount:      fmt.Sprintf("%.2f", req.Amount),
		ValidBetAmount: "0.00",
		BetTime:        time.Now().UnixMilli(),
		State:          1,
		SettleTime:     time.Now().UnixMilli(),
		CreatedAt:      time.Now().UnixMilli(),
		UpdatedAt:      time.Now().UnixMilli(),
	}

	// 发布游戏记录到Redis Stream
	bytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	return GalaxsysPromoWinResponse{
		Code:    1,
		Msg:     "Success",
		Balance: balanceFloat,
	}
}
