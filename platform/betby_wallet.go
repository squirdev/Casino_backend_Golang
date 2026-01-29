package platform

import (
	"crypto/ecdsa"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/golang-jwt/jwt/v5"
	"log"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	BetbyLanguage = map[string]string{
		"zh_CN": "zh", //简体中文
		"en_US": "en", //英语
		"vi_VN": "vi", //越南语
		"pt_BR": "pt", //葡萄牙语
		"th_TH": "th", //泰语
		"ko_KR": "ko", //韩语
		"hi_IN": "",   //印地语
		"in_ID": "",   //印尼语
	}

	betbyLoc = time.FixedZone("GMT", -4*3600)
)

// GenerateBetbyJWT 生成Betby平台的JWT令牌
func GenerateBetbyJWT(privateKey *ecdsa.PrivateKey, claims *BetbyClaims) (string, error) {
	if privateKey == nil {
		return "", fmt.Errorf("私钥不能为空")
	}

	if claims == nil {
		return "", fmt.Errorf("声明不能为空")
	}

	// 创建令牌 with ES256算法
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)

	// 添加必要的头部信息
	token.Header["typ"] = "JWT"

	// 签名令牌
	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("签名令牌失败: %w", err)
	}

	return tokenString, nil
}

// ParseAndVerifyBetbyJWT 解析和验证Betby平台的JWT令牌
func ParseAndVerifyBetbyJWT(tokenString string, publicKey *ecdsa.PublicKey) (*BetbyClaims, error) {
	if tokenString == "" {
		return nil, fmt.Errorf("令牌字符串不能为空")
	}

	if publicKey == nil {
		return nil, fmt.Errorf("公钥不能为空")
	}

	// 解析令牌
	token, err := jwt.ParseWithClaims(tokenString, &BetbyClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法
		if _, ok := token.Method.(*jwt.SigningMethodECDSA); !ok {
			return nil, fmt.Errorf("非预期的签名算法: %v", token.Header["alg"])
		}

		// 验证算法是否为ES256
		if token.Header["alg"] != "ES256" {
			return nil, fmt.Errorf("非预期的签名算法: %v", token.Header["alg"])
		}

		return publicKey, nil
	},
		jwt.WithLeeway(15*time.Second), // 设置15秒的时间容差
	)

	if err != nil {
		return nil, fmt.Errorf("解析令牌失败: %w", err)
	}

	// 验证令牌有效性
	if !token.Valid {
		return nil, fmt.Errorf("无效的令牌")
	}

	// 提取声明
	if claims, ok := token.Claims.(*BetbyClaims); ok {
		return claims, nil
	}

	return nil, fmt.Errorf("无效的声明格式")
}

type single_betby_t struct{}

func (single_betby_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

func (single_betby_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

func (single_betby_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	phone := args["phone"]
	playerID := utils.Prefix + "_" + phone
	lang := weLanguage[args["lang"]]
	key := helper.RandomKey(6) + base64.StdEncoding.EncodeToString([]byte(phone)) + helper.RandomKey(6)
	token := utils.Prefix + "_" + base64.StdEncoding.EncodeToString([]byte(key))
	username := args["username"]

	// 3. 从字符串转换回密钥对象（模拟从配置或存储中读取）
	privateKeyFromStr, err := utils.StringToPrivateKey(utils.PlatConfig.BETBY.PrivateKey)
	if err != nil {
		log.Printf("从字符串解析私钥失败: %v", err)
		return "", err
	}

	// 2. 创建声明
	claims := NewBetbyClaims(
		utils.PlatConfig.BETBY.BrandId, // 品牌ID
		playerID,                       // 玩家唯一ID
		username,                       // 显示用户名
		token,                          // JWT唯一ID
		lang,                           // 语言代码
		"PHP",                          // 货币代码
	)

	// 设置可选参数
	claims.SetOddsFormat("decimal")
	claims.SetFeatureFlags(true, true)

	ts := time.Now().In(betbyLoc)
	tsex := time.Now().In(betbyLoc)
	// 设置自定义时间（可选）
	claims.RegisteredClaims.IssuedAt = jwt.NewNumericDate(ts)
	claims.RegisteredClaims.ExpiresAt = jwt.NewNumericDate(tsex.Add(24 * time.Hour))
	claims.RegisteredClaims.NotBefore = jwt.NewNumericDate(ts)

	// 3. 生成JWT令牌
	// 5. 生成JWT令牌
	tokenString, err := GenerateBetbyJWT(privateKeyFromStr, claims)
	if err != nil {
		log.Printf("生成JWT失败: %v", err)
		return "", err
	}

	fmt.Printf("生成的JWT令牌: %s\n", tokenString)

	return tokenString, nil
}

func betbyUnpack(ctx *fasthttp.RequestCtx, tokenString string) (*BetbyClaims, error) {

	publicKeyFromStr, err := utils.StringToPublicKey(utils.PlatConfig.BETBY.PublicKey)
	if err != nil {
		log.Printf("从字符串解析公钥失败: %v", err)
		return nil, err
	}

	// 7. 解析和验证JWT令牌
	parsedClaims, err := ParseAndVerifyBetbyJWT(tokenString, publicKeyFromStr)
	if err != nil {
		log.Printf("解析JWT失败: %v", err)
		return nil, err
	}

	fmt.Printf("解析成功的声明:\n")
	fmt.Printf("  发行者: %s\n", parsedClaims.Issuer)
	fmt.Printf("  用户ID: %s\n", parsedClaims.Subject)
	fmt.Printf("  用户名: %s\n", parsedClaims.Name)
	fmt.Printf("  语言: %s\n", parsedClaims.Language)
	fmt.Printf("  货币: %s\n", parsedClaims.Currency)
	fmt.Printf("  赔率格式: %s\n", parsedClaims.OddsFormat)
	if parsedClaims.FF != nil {
		fmt.Printf("  现金兑现可用: %t\n", parsedClaims.FF.IsCashoutAvailable)
		fmt.Printf("  比赛追踪器可用: %t\n", parsedClaims.FF.IsMatchTrackerAvailable)
	}
	fmt.Printf("  过期时间: %v\n", parsedClaims.ExpiresAt.Time)

	return parsedClaims, nil
}

// ping
func BetbyPing(ctx *fasthttp.RequestCtx) interface{} {
	ts := time.Now().In(betbyLoc)

	rsp := BetbyPingRsp{
		TimeStamp: ts.Unix(),
	}

	return rsp
}

// bet/make
func BetbyBetMake(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := BetbyBaseRsp{}

	rsp := BetbyBetMakeRsp{}

	req := BetbyBetMakeReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}

	rsp.Id = req.Transaction.Id
	rsp.ExtTransactionId = req.Transaction.Id
	rsp.UserId = req.PlayerId
	rsp.Operation = req.Transaction.Operation
	rsp.Amount = req.Amount
	rsp.Currency = req.Currency

	mb, err := utils.MemberFindOne(req.PlayerId[4:])
	if err != nil || mb.State != 0 {
		baseRsp.Code = 1006
		baseRsp.Message = "Invalid username."
		return rsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		fmt.Println("BetbyAuth", err)
		return rsp
	}

	// 投注金额
	betAmount := decimal.NewFromInt(req.Amount)
	betAmount = betAmount.Abs().Div(utils.Hundred)
	if betAmount.GreaterThan(balance) {
		baseRsp.Code = 2001
		baseRsp.Message = "Your Cash Balance not enough."
		return rsp
	}

	billNo := fmt.Sprintf("%s", req.Transaction.Id)
	_, err = utils.TransactionMapFindOne(modules.TransactionBet, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		fmt.Println("betbyBet", err)
		return rsp
	} else if err == nil { //此处说明已经有该注单下注帐变了
		baseRsp.Code = 2004
		baseRsp.Message = "Already accepted"
		fmt.Println("betbyBet.Already accepted", err)
		return rsp
	}

	//gameId := req.BetSlip.Type
	//gameIdType := ProcessBetbyStringType(gameId)
	gameId := BetbyGameId
	gameIdType := gameId
	pid, ok := betbyGameIds[gameIdType]
	if !ok {
		pid = BetbySlot
	}
	gameType, ok := betbyGameTypes[gameIdType]
	if !ok {
		gameType = BetbyType
	}
	gameName, ok := betbyGameNames[gameIdType]
	if !ok {
		gameName = BetbyGameName
	}

	// 解析时间
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("betby", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      betAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "betby",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, billNo, gameId, "",
	//	pid, balance, betAmount, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
			return rsp
		}

		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		fmt.Println("betbyBet", err)
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: billNo,
		PlatformId:     pid,
		PlatformName:   "betby",
		PlayerName:     req.PlayerId,
		Detail:         "[]",
		GameName:       gameName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      gameType,
		BetAmount:      betAmount.Abs().String(),
		ValidBetAmount: betAmount.Abs().String(),
		NetAmount:      "0",
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		SettleTime:     ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		Node:           utils.GetOrderGameNode("betby", mb.Uid, gameId),
	}
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}
	ctx.Logger().Printf("betbyBet.StreamXAdd.round=%v, transactionId=%v\n", billNo, "")

	// 实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                   // 用户ID
	//	BillNo:         billNo,                   // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),           // 投注时间
	//	PlatformId:     pid,                      // 接口平台 如 AG MG
	//	Username:       mb.Username,              // 玩家账号
	//	GameClass:      gameType,                 // 游戏类型
	//	GameCode:       gameId,                   // 第三方游戏名称编码
	//	ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
	//	State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),           // 结算时间
	//	Prefix:         utils.Prefix,             // 前缀
	//}
	//utils.RealtimeRebate(gr)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart() //金額(单位:分)
		return rsp
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart() //金額(单位:分)
	return rsp
}

// bet/commit
func BetbyBetCommit(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := BetbyBaseRsp{}

	rsp := BetbyBetCommitRsp{}

	req := BetbyBetCommitReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}

	return rsp
}

// bet/settlement
func BetbyBetSettlement(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := BetbyBaseRsp{}

	rsp := BetbyBetSettlementRsp{}

	req := BetbyBetSettlementReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}

	return rsp
}

func BetbyBetCancel(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := BetbyBaseRsp{}

	rsp := BetbyBetCancelRsp{}

	req := BetbyBetCancelReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("betbyCancelBet.helper.JsonUnmarshal.err=%v\n", err)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}
	ctx.Logger().Printf("betbyCancelBet.CancelBetReq=%v", string(ctx.PostBody()))

	rsp.Id = req.Transaction.Id
	rsp.ExtTransactionId = req.Transaction.Id
	rsp.ParentTransactionId = req.BetTransactionId
	rsp.UserId = req.Transaction.ExtPlayerId
	rsp.Operation = req.Transaction.Operation
	rsp.Amount = req.Transaction.Amount
	rsp.Currency = req.Transaction.Currency

	mb, err := utils.MemberFindOne(req.Transaction.ExtPlayerId[4:])
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("betbyCancelBet.utils.MemberFindOne.err=%v, mb.State=%v\n", err, "")
		baseRsp.Code = 1006
		baseRsp.Message = "Token expired"
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		return baseRsp
	}

	billNo := fmt.Sprintf("%s", req.BetTransactionId)
	transMap, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		baseRsp.Code = 2003
		baseRsp.Message = "Round not found"
		return baseRsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}
	if err == nil {
		baseRsp.Code = 2004
		baseRsp.Message = "Already canceled"
		return baseRsp
	}

	gameId := transMap.OperationNo
	//gameIdType := ProcessBetbyStringType(gameId)
	gameIdType := gameId
	pid, ok := betbyGameIds[gameIdType]
	if !ok {
		pid = BetbySlot
	}
	gameType, ok := betbyGameTypes[gameIdType]
	if !ok {
		gameType = BetbyType
	}
	gameName, ok := betbyGameNames[gameIdType]
	if !ok {
		gameName = BetbyGameName
	}
	ctx.Logger().Printf("betby.round=%v,%v,%v\n", pid, gameType, gameName)

	ts := ctx.Time()
	betAmount := decimal.NewFromInt(req.Transaction.Amount)
	betAmount = betAmount.Abs().Div(utils.Hundred)
	curGame, _ := utils.CacheGameFindOne("betby", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      betAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "betby",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb,
	//	billNo, gameId, pid, balance, betAmount.Abs(), ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Mul(utils.Hundred).IntPart()
			return rsp
		}

		ctx.Logger().Printf("betbyCancelBet.TransactionBetCancel.round=%v\n", billNo)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}

	record := map[string]interface{}{
		"bill_no_hash":     utils.Xxhash(billNo, 0),
		"bill_no":          billNo,
		"state":            2,
		"valid_bet_amount": "0",
		"net_amount":       "0",
		"updated_at":       ts.UnixMilli(),
	}
	bytes, _ := helper.JsonMarshal(record)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}
	ctx.Logger().Printf("betbyCancelBet.StreamXAdd.round=%v\n", billNo)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart()
		return rsp
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

func BetbyBetWin(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := BetbyBaseRsp{}
	rsp := BetbyBetWinRsp{}
	req := BetbyBetWinReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("betbyCancelBet.helper.JsonUnmarshal.err=%v\n", err)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}
	ctx.Logger().Printf("betbyCancelBet.CancelBetReq=%v", string(ctx.PostBody()))

	rsp.Id = req.Transaction.Id
	rsp.ExtTransactionId = req.Transaction.Id
	rsp.ParentTransactionId = req.BetTransactionId
	rsp.UserId = req.Transaction.ExtPlayerId
	rsp.Operation = req.Transaction.Operation
	rsp.Amount = req.Transaction.Amount
	rsp.Currency = req.Transaction.Currency

	mb, err := utils.MemberFindOne(req.Transaction.ExtPlayerId[4:])
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("betbyCancelBet.utils.MemberFindOne.err=%v, mb.State=%v\n", err, "")
		baseRsp.Code = 1006
		baseRsp.Message = "Token expired"
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		return baseRsp
	}

	billNo := fmt.Sprintf("%s", req.BetTransactionId)
	transMap, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, "", "", 2)
	if err != nil {
		ctx.Logger().Printf("RtgSettlement.TransactionFindOneByMap.err=%v\n", err)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return rsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return rsp
	}
	if err == nil {
		rsp.Balance = balance.Mul(utils.Hundred).IntPart()
		return rsp
	}

	gameId := transMap.OperationNo
	//gameIdType := ProcessBetbyStringType(gameId)
	gameIdType := gameId
	pid, ok := betbyGameIds[gameIdType]
	if !ok {
		pid = BetbySlot
	}
	gameType, ok := betbyGameTypes[gameIdType]
	if !ok {
		gameType = BetbyType
	}
	gameName, ok := betbyGameNames[gameIdType]
	if !ok {
		gameName = BetbyGameName
	}
	ctx.Logger().Printf("betby.round=%v,%v,%v\n", pid, gameType, gameName)

	betAmount, _ := decimal.NewFromString(transMap.Amount)
	winAmount := decimal.NewFromInt(req.Transaction.Amount)
	winAmount = winAmount.Div(utils.Hundred)
	netAmount := winAmount.Sub(betAmount)
	//validBetAmount := decimal.Zero

	//派彩
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("betby", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "betby",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, billNo, gameId, "", pid,
	//	balance, winAmount, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {

			rsp.Balance = balance.Mul(utils.Hundred).IntPart()
			return rsp
		}
		ctx.Logger().Printf("BetbyBetWin.TransactionPayout.ERR %s %v", billNo, err)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: billNo,
		PlatformId:     pid,
		PlatformName:   "betby",
		PlayerName:     req.Transaction.ExtPlayerId,
		Detail:         "[]",
		GameName:       gameName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      gameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		PayoutAmount:   winAmount.String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		SettleTime:     ts.UnixMilli(),
		Node:           utils.GetOrderGameNode("betby", mb.Uid, gameId),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                   // 用户ID
	//	BillNo:         round,                    // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),           // 投注时间
	//	PlatformId:     pid,                      // 接口平台 如 AG MG
	//	Username:       mb.Username,              // 玩家账号
	//	GameClass:      gameType,                 // 游戏类型
	//	GameCode:       gameId,                   // 第三方游戏名称编码
	//	ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
	//	State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),           // 结算时间
	//	Prefix:         utils.Prefix,             // 前缀
	//}
	//utils.RealtimeRebate(gr)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart()
		return rsp
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

func BetbyBetLost(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := BetbyBaseRsp{}

	rsp := BetbyBetLostRsp{}

	req := BetbyBetLostReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("betbyCancelBet.helper.JsonUnmarshal.err=%v\n", err)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}
	ctx.Logger().Printf("betbyCancelBet.CancelBetReq=%v", string(ctx.PostBody()))

	rsp.Id = req.Transaction.Id
	rsp.ExtTransactionId = req.Transaction.Id
	rsp.ParentTransactionId = req.BetTransactionId
	rsp.UserId = req.Transaction.ExtPlayerId
	rsp.Operation = req.Transaction.Operation

	mb, err := utils.MemberFindOne(req.Transaction.ExtPlayerId[4:])
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("betbyCancelBet.utils.MemberFindOne.err=%v, mb.State=%v\n", err, "")
		baseRsp.Code = 1006
		baseRsp.Message = "Token expired"
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		return baseRsp
	}

	billNo := fmt.Sprintf("%s", req.BetTransactionId)
	transMap, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, "", "", 2)
	if err != nil {
		ctx.Logger().Printf("RtgSettlement.TransactionFindOneByMap.err=%v\n", err)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}

	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}
	if err == nil {
		rsp.Balance = balance.Mul(utils.Hundred).IntPart()
		return rsp
	}

	gameId := transMap.OperationNo
	//gameIdType := ProcessBetbyStringType(gameId)
	gameIdType := gameId
	pid, ok := betbyGameIds[gameIdType]
	if !ok {
		pid = BetbySlot
	}
	gameType, ok := betbyGameTypes[gameIdType]
	if !ok {
		gameType = BetbyType
	}
	gameName, ok := betbyGameNames[gameIdType]
	if !ok {
		gameName = BetbyGameName
	}
	ctx.Logger().Printf("betby.round=%v,%v,%v\n", pid, gameType, gameName)

	betAmount, _ := decimal.NewFromString(transMap.Amount)
	winAmount := decimal.NewFromInt(req.Transaction.Amount)
	winAmount = winAmount.Div(utils.Hundred)
	netAmount := winAmount.Sub(betAmount)

	// 派彩
	ts := ctx.Time()
	curGame, _ := utils.CacheGameFindOne("betby", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  pid,
		Amount:      winAmount,
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "betby",
		CashType:    modules.TransactionPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionSettleExecWithMap(mb, billNo, gameId, "", pid,
	//	balance, winAmount, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Mul(utils.Hundred).IntPart()
			return rsp
		}

		ctx.Logger().Printf("BetbyBetLost.TransactionPayout.ERR %s %v", billNo, err)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return rsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: billNo,
		PlatformId:     pid,
		PlatformName:   "betby",
		PlayerName:     req.Transaction.ExtPlayerId,
		Detail:         "[]",
		GameName:       gameName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      gameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		PayoutAmount:   winAmount.String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		SettleTime:     ts.UnixMilli(),
		Node:           utils.GetOrderGameNode("betby", mb.Uid, gameId),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                   // 用户ID
	//	BillNo:         round,                    // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),           // 投注时间
	//	PlatformId:     pid,                      // 接口平台 如 AG MG
	//	Username:       mb.Username,              // 玩家账号
	//	GameClass:      gameType,                 // 游戏类型
	//	GameCode:       gameId,                   // 第三方游戏名称编码
	//	ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
	//	State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),           // 结算时间
	//	Prefix:         utils.Prefix,             // 前缀
	//}
	//utils.RealtimeRebate(gr)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart()
		return rsp
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

// bet/discard
func BetbyBetDiscard(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := BetbyBaseRsp{}

	rsp := BetbyBetDiscardRsp{}

	req := BetbyBetDiscardReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}

	return rsp
}

func BetbyBetRollback(ctx *fasthttp.RequestCtx) interface{} {

	baseRsp := BetbyBaseRsp{}

	rsp := BetbyBetRollbackRsp{}

	req := BetbyBetRollbackReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		ctx.Logger().Printf("betbyCancelBet.helper.JsonUnmarshal.err=%v\n", err)
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}
	ctx.Logger().Printf("betbySessionBet.betbySessionBetReq=%v", string(ctx.PostBody()))

	rsp.Id = req.Transaction.Id
	rsp.ExtTransactionId = req.Transaction.Id
	rsp.ParentTransactionId = req.BetTransactionId
	rsp.UserId = req.Transaction.ExtPlayerId
	rsp.Operation = req.Transaction.Operation
	rsp.Amount = req.Transaction.Amount
	rsp.Currency = req.Transaction.Currency

	mb, err := utils.MemberFindOne(req.Transaction.ExtPlayerId[4:])
	if err != nil || mb.State != 0 {
		ctx.Logger().Printf("betbyCancelBet.utils.MemberFindOne.err=%v, mb.State=%v\n", err, "")
		baseRsp.Code = 1006
		baseRsp.Message = "Token expired"
		return baseRsp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		return baseRsp
	}

	billNo := fmt.Sprintf("%s", req.BetTransactionId)

	cashTypes := []int{
		modules.TransactionResettleDeduction,
		modules.TransactionResettlePlus,
	}
	_, err = utils.BetNSettleTransactionsByMap(cashTypes, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		return baseRsp
	}
	if err == nil {
		rsp.Balance = balance.Mul(utils.Hundred).IntPart()
		return rsp
	}

	transMap, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, "", "", 2)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		return baseRsp
	} else if errors.Is(err, sql.ErrNoRows) {
		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		return baseRsp
	}

	gameId := transMap.OperationNo
	//gameIdType := ProcessBetbyStringType(gameId)
	gameIdType := gameId
	pid, ok := betbyGameIds[gameIdType]
	if !ok {
		pid = BetbySlot
	}
	gameType, ok := betbyGameTypes[gameIdType]
	if !ok {
		gameType = BetbyType
	}
	gameName, ok := betbyGameNames[gameIdType]
	if !ok {
		gameName = BetbyGameName
	}
	ctx.Logger().Printf("betby.round=%v,%v,%v\n", pid, gameType, gameName)

	betAmount, _ := decimal.NewFromString(transMap.Amount)
	winAmount := decimal.NewFromInt(req.Transaction.Amount)
	winAmount = winAmount.Div(utils.Hundred)
	netAmount := winAmount.Sub(betAmount)
	if winAmount.IsNegative() {
		netAmount = betAmount.Neg()
	}

	// 解析时间
	ts := ctx.Time()
	if err != nil {
		fmt.Println("betbyBet.Already accepted", err)
	}

	curGame, _ := utils.CacheGameFindOne("betby", gameId)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  curGame.PlatformId,
		Amount:      winAmount.Abs(),
		CreatedAt:   ts.UnixMilli(),
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "betby",
		CashType:    modules.TransactionResettleDeduction,
	}

	if winAmount.IsNegative() {
		_, err = utils.TransactionSub(mb, transArg)
	} else {
		transArg.CashType = modules.TransactionResettlePlus
		_, err = utils.TransactionAdd(mb, transArg)
	}

	//账变 存储游戏id 到 operationNo
	//_, err = utils.TransactionResettleExecWithMap(mb, billNo, gameId, pid,
	//	balance, winAmount, cashType, ts.UnixMilli(), 2)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			rsp.Balance = balance.Mul(utils.Hundred).IntPart()
			return rsp
		}

		baseRsp.Code = 2002
		baseRsp.Message = "Other error"
		return baseRsp
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: billNo,
		PlatformId:     pid,
		PlatformName:   "betby",
		PlayerName:     req.Transaction.ExtPlayerId,
		Detail:         "[]",
		GameName:       gameName,
		GameCode:       gameId,
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts.UnixMilli(),
		UpdatedAt:      ts.UnixMilli(),
		GameClass:      gameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		PayoutAmount:   winAmount.String(),
		NetAmount:      netAmount.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		SettleTime:     ts.UnixMilli(),
		Node:           utils.GetOrderGameNode("betby", mb.Uid, gameId),
	}
	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gm)
	//err = utils.RocketPublish("game_record", bytes)
	_, err = utils.StreamXAdd("game_record", bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	// 实时返水
	//gr := modules.GameRebate{
	//	Uid:            mb.Uid,                   // 用户ID
	//	BillNo:         round,                    // 平台唯一注单流水号
	//	BetTime:        ts.UnixMilli(),           // 投注时间
	//	PlatformId:     pid,                      // 接口平台 如 AG MG
	//	Username:       mb.Username,              // 玩家账号
	//	GameClass:      gameType,                 // 游戏类型
	//	GameCode:       gameId,                   // 第三方游戏名称编码
	//	ValidBetAmount: betAmount.Abs().String(), // 有效投注额度
	//	State:          1,                        // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	//	SettleTime:     ts.UnixMilli(),           // 结算时间
	//	Prefix:         utils.Prefix,             // 前缀
	//}
	//utils.RealtimeRebate(gr)

	if b, err := utils.MemberBalance(mb.Uid); err == nil {
		rsp.Balance = b.Mul(utils.Hundred).IntPart()
		return rsp
	}

	rsp.Balance = balance.Mul(utils.Hundred).IntPart()
	return rsp
}

// player/segment
func BetbyPlayerSegment(ctx *fasthttp.RequestCtx) interface{} {
	baseRsp := BetbyBaseRsp{}

	rsp := BetbyPlayerSegmentRsp{}

	req := BetbyPlayerSegmentReq{}
	err := helper.JsonUnmarshal(ctx.PostBody(), &req)
	if err != nil {
		baseRsp.Code = 2004
		baseRsp.Message = "Other error"
		return baseRsp
	}

	return rsp
}
