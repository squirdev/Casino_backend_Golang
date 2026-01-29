package platform

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/levi380/contrib/helper"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

type single_op_t struct{}

// 试玩游戏启动
func (that single_op_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	return "", errors.New("trial unsupport")
}

// 场馆注册
func (that single_op_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

// 游戏启动
func (that single_op_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {

	config, curNode := utils.GetPlatConfig(args["uid"], "op", args["gamecode"])
	username := utils.GenSpecialVenuePlayerId(curNode, "A", args["phone"])

	ts := strconv.FormatInt(ctx.Time().UnixMilli(), 10)
	params := map[string]string{
		"action": "27",
		"ts":     ts,
		"parent": "fbtsphpag",
		"uid":    username,
		"gType":  "1",
		"mType":  args["gamecode"],
		"lang":   "tl",
	}

	if curNode == modules.GameNodeB {
		params["parent"] = config.OP.AgentID
	}

	requestBody, err := helper.JsonMarshal(params)
	if err != nil {
		return "", err
	}

	encryptedByte, err := AesEncrypt(requestBody, checkAesKey(config.OP.AgentKey), config.OP.Iv)
	if err != nil {
		return "", err
	}

	encodedString := base64.RawURLEncoding.EncodeToString(encryptedByte)
	formData := "dc=" + utils.PlatConfig.OP.AgentID + "&x=" + encodedString
	formBody := []byte(formData)

	headers := map[string]string{
		"content-type":  "application/x-www-form-urlencoded",
		"cache-control": "no-cache",
	}

	statusCode, body, err := utils.HttpPostWithPushLog(formBody, args["username"], "OP", config.OP.API, headers)
	ctx.Logger().Printf("op.Launch.curNode=%d,launchAPI=%v,formBody=%v,body=%v,statusCode=%v,res=%v,err=%v\n",
		curNode, config.OP.API, formData, string(requestBody), statusCode, string(body), err)
	if err != nil {
		return "", err
	}
	if statusCode != fasthttp.StatusOK {
		return "", fmt.Errorf("op.Launch.statusCode=%v", statusCode)
	}

	resp := OPLaunchResp{}
	err = helper.JsonUnmarshal(body, &resp)
	if err != nil {
		return "", err
	}

	if resp.Status != "0000" || resp.Path == "" {
		return "", fmt.Errorf("op.Launch.Failed %s %s", resp.Status, resp.Path)
	}

	return resp.Path, nil
}

func Action(ctx *fasthttp.RequestCtx) OPCommonResp {

	decryptByte, action, node, err := opParseReqByCb(ctx)
	if err != nil {
		ctx.Logger().Printf("Op.Action.Parse.ERR", err)
		// 返回结构
		return OPCommonResp{
			Status:  "9999",
			ErrText: "data parse error",
		}
	}

	switch action {
	case 1:
		return OPBet(decryptByte, node)
	case 2:
		return OPRollback(decryptByte)
	case 3:
		return OPBalance(decryptByte)
	case 4:
		return OPGameSettle(decryptByte, node)
	case 11:
		return OPCashBonus(decryptByte)
	default:
		resp := OPCommonResp{
			Status:  "9999",
			ErrText: "action unsupported",
		}
		fmt.Println("op action unsupported", action)
		return resp
	}
}

// 下注
func OPBet(decryptByte []byte, node int) OPCommonResp {

	// 返回结构
	resp := OPCommonResp{
		Status: "0000",
	}

	config := utils.GetPlatConfigByNode(node)
	if config.OP.Test == "test_bet" {
		resp.Status = "6001"
		resp.ErrText = "test"
		return resp
	}

	var req OPBetReq
	if err := helper.JsonUnmarshal(decryptByte, &req); err != nil {
		resp.Status = "9999"
		resp.ErrText = "helper.JsonUnmarshal format"
		fmt.Println("helper.JsonUnmarshal error:", err)
		return resp
	}

	playerId := utils.ParseSpecialPlayerId(req.UID, "A")
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberFindOne error"
		fmt.Println("utils.MemberFindOne error ", err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberBalance error"
		fmt.Println("utils.MemberBalance error ", err)
		return resp
	}

	betAmount := decimal.NewFromFloat(req.Bet).Abs()
	if balance.LessThan(betAmount) {
		resp.Status = "9999"
		resp.ErrText = "balance.LessThan error"
		fmt.Println("balance.LessThan error:", balance, betAmount)
		return resp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	gameCode := fmt.Sprintf("%d", req.MType)
	billNo := fmt.Sprintf("%d", req.TransferID)
	curGame, _ := utils.CacheGameFindOne("op", gameCode)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  modules.OPSlot,
		Amount:      betAmount,
		CreatedAt:   req.Ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "op",
		CashType:    modules.TransactionBet,
	}
	_, err = utils.TransactionSub(mb, transArg)
	//_, err = utils.TransactionBetExecWithMap(mb, billNo, "", "", modules.OPSlot, balance, betAmount, req.Ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			fmt.Println("1062ERR op", billNo, err)
			resp.Balance, _ = balance.Truncate(2).Float64()
			return resp
		}

		resp.Status = "9999"
		resp.ErrText = "utils.TransactionBetExec error"
		fmt.Println("OPBet.TransactionBet.ERR", billNo, err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberBalance error"
		return resp
	}

	utils.SetBetGameCodeCache("op", billNo, gameCode, time.Hour)
	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

// 取消下注
func OPRollback(decryptByte []byte) OPCommonResp {

	// 返回结构
	resp := OPCommonResp{
		Status: "0000",
	}

	var req OPRollbackReq
	if err := helper.JsonUnmarshal(decryptByte, &req); err != nil {
		resp.Status = "9999"
		resp.ErrText = "helper.JsonUnmarshal format"
		fmt.Println("helper.JsonUnmarshal error:", err)
		return resp
	}

	playerId := utils.ParseSpecialPlayerId(req.UID, "A")
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberFindOne error"
		fmt.Println("utils.MemberFindOne error:", err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberBalance error"
		fmt.Println("utils.MemberBalance error:", err)
		return resp
	}

	billNo := fmt.Sprintf("%v", req.TransferID)
	trx, err := utils.TransactionFindOneByMap(modules.TransactionBet, mb.Uid, billNo, "", modules.OPSlot, 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = "9999"
		resp.ErrText = "system error"
		fmt.Println("OPRollback.BetTransactionFind.ERR", billNo, err)
		return resp
	}

	if errors.Is(err, sql.ErrNoRows) {
		resp.Balance, _ = balance.Truncate(2).Float64()
		fmt.Println("OPRollback.BetNotFound", billNo)
		return resp
	}

	amount, err := decimal.NewFromString(trx.Amount)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "invalid amount"
		fmt.Println("decimal.NewFromString error:", err)
		return resp
	}

	curGame := utils.GetGameByBillNo("op", billNo)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  modules.OPSlot,
		Amount:      amount.Abs(),
		CreatedAt:   req.Ts,
		GenType:     1,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "op",
		CashType:    modules.TransactionBetCancel,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.TransactionCancelExecWithMap(mb, strconv.FormatInt(req.TransferID, 10), "", modules.OPSlot, balance, amount.Abs(), req.Ts, 1)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Balance, _ = balance.Truncate(2).Float64()
			fmt.Println("1062ERR op", billNo, err)
			return resp
		}

		resp.Status = "9999"
		resp.ErrText = "utils.TransactionCancelExec error"
		fmt.Println("utils.TransactionCancelExec error:", err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberBalance error"
		fmt.Println("utils.MemberBalance error:", err)
		return resp
	}

	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

// 获取余额
func OPBalance(decryptByte []byte) OPCommonResp {

	// 返回结构
	resp := OPCommonResp{
		Status: "0000",
	}

	var req OPBalanceReq
	if err := helper.JsonUnmarshal(decryptByte, &req); err != nil {
		resp.Status = "9999"
		resp.ErrText = "helper.JsonUnmarshal format"
		fmt.Println("helper.JsonUnmarshal error:", err)
		return resp
	}

	fmt.Printf("OPBalance:%+v \n", req)
	playerId := utils.ParseSpecialPlayerId(req.UID, "A")
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberFindOne error"
		fmt.Println("utils.MemberFindOne error ", err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberBalance error"
		fmt.Println("utils.MemberBalance error ", err)
		return resp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	uuBalance, _ := balance.Truncate(2).Float64()
	resp.Balance = uuBalance

	return resp
}

// OPGameSettle 游戏结算
func OPGameSettle(decryptByte []byte, node int) OPCommonResp {

	// 返回结构
	resp := OPCommonResp{
		Status: "0000",
	}

	config := utils.GetPlatConfigByNode(node)
	if config.OP.Test == "test_bet" {
		resp.Status = "6001"
		resp.ErrText = "test"
		return resp
	}

	var req OPGameResultReq
	if err := helper.JsonUnmarshal(decryptByte, &req); err != nil {
		resp.Status = "9999"
		resp.ErrText = "request parse error"
		fmt.Println("OPGameSettle.JsonUnmarshal.ERR", err)
		return resp
	}

	playerId := utils.ParseSpecialPlayerId(req.UID, "A")
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = "9999"
		resp.ErrText = "player parse error"
		fmt.Println("OPGameSettle.MemberFindOne.ERR", req.UID, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "player get balance error"
		fmt.Println("OPGameSettle.MemberBalance.ERR", req.UID, err)
		return resp
	}

	transferId := fmt.Sprintf("%d", req.TransferID)
	//err = utils.PayoutTransactionExists(transferId, "")
	_, err = utils.TransactionMapFindOne(modules.TransactionPayout, mb.Uid, transferId, "", "", 1)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = "9999"
		resp.ErrText = "ck transaction error"
		fmt.Println("OPGameSettle.PayoutTransaction.ERR", transferId, err)
		return resp
	}

	if err == nil { // 已存在派彩
		return resp
	}

	if decimal.Zero.GreaterThan(balance) {
		balance = decimal.Zero
	}

	betAmount := decimal.NewFromFloat(req.Bet).Abs()
	var (
		platformName   = "op"
		ts             = req.Ts
		winLose        = decimal.NewFromFloat(req.NetWin)
		validBetAmount = decimal.NewFromFloat(req.Bet).Abs()
		payout         = decimal.NewFromFloat(req.Win)
		RoundId        = strconv.FormatInt(req.GameSeqNo, 10)
	)
	mType := fmt.Sprintf("%v", req.MType)
	g, err := utils.CacheGameFindOne("op", mType)
	if err != nil {
		fmt.Println("op err:", err)
		return resp
	}

	if payout.GreaterThan(decimal.Zero) {
		transArg := utils.TransactionArg{
			BillNo:      transferId,
			OperationNo: "",
			PlatformID:  g.PlatformId,
			Amount:      payout.Abs(),
			CreatedAt:   ts,
			GenType:     1,
			IsCmpl:      utils.GameIsCompliance(g),
			Provider:    "op",
			CashType:    modules.TransactionPayout,
		}
		_, err = utils.TransactionAdd(mb, transArg)
		//_, err = utils.TransactionSettleExecWithMap(mb, transferId, "", "", g.PlatformId, balance, payout.Abs(), ts, 1)
		if err != nil {
			resp.Status = "9999"
			resp.ErrText = "payout failed"
			fmt.Println("OPGameSettle.TransactionPayout.ERR", transferId, err)
			return resp
		}
	}

	domain, _ := utils.GetLoginDomain(mb.Uid)
	gm := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(transferId, 0),
		BillNo:         transferId,
		PlatformBillNo: transferId,
		PlatformId:     g.PlatformId,
		PlatformName:   platformName,
		PlayerName:     req.UID,
		Detail:         "[]",
		GameName:       g.EnName,
		GameCode:       strconv.Itoa(req.MType),
		ParentName:     mb.ParentName,
		ParentUid:      mb.ParentUid,
		Uid:            mb.Uid,
		Username:       mb.Username,
		Phone:          mb.Phone,
		Prefix:         utils.Prefix,
		CreatedAt:      ts,
		UpdatedAt:      ts,
		GameClass:      g.GameType,
		BetAmount:      betAmount.String(),
		ValidBetAmount: validBetAmount.String(),
		NetAmount:      winLose.String(),
		Tester:         mb.Tester,
		State:          1,
		BetTime:        ts,
		SettleTime:     ts,
		Domain:         domain,
		ShopId:         uint64(mb.Sid),
		RoundId:        RoundId,
		Node:           utils.GetOrderGameNode(platformName, mb.Uid, strconv.Itoa(req.MType)),
	}
	// 写入到数据库中
	gamBytes, _ := helper.JsonMarshal(gm)
	_, err = utils.StreamXAdd("game_record", gamBytes)
	if err != nil {
		fmt.Println("OPGameSettle.Publish.ERR", transferId, err)
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberBalance error"
		fmt.Println("OPGameSettle.MemberBalance.ERR2", transferId, err)
		return resp
	}

	resp.Balance, _ = balance.Truncate(2).Float64()
	return resp
}

// 派彩活动
func OPCashBonus(decryptByte []byte) OPCommonResp {

	// 返回结构
	resp := OPCommonResp{
		Status: "0000",
	}

	var req OPCashBonusReq
	if err := helper.JsonUnmarshal(decryptByte, &req); err != nil {
		resp.Status = "9999"
		resp.ErrText = "format error"
		fmt.Println("OPCashBonus.JsonUnmarshal.ERR", err)
		return resp
	}

	fmt.Printf("OPCashBonusReq %+v \n", req)
	playerId := utils.ParseSpecialPlayerId(req.UID, "A")
	mb, err := utils.MemberFindOne(playerId)
	if err != nil || mb.State != 0 {
		resp.Status = "9999"
		resp.ErrText = "player error"
		fmt.Println("OPCashBonus.MemberFindOne.ERR", req.TransferID, req.UID, err)
		return resp
	}

	balance, err := utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "balance error"
		fmt.Println("OPCashBonus.MemberBalance.ERR", req.TransferID, req.UID, err)
		return resp
	}

	billNo := fmt.Sprintf("%d", req.TransferID)
	payout := decimal.NewFromFloat(req.AwardAmount)
	trx, err := utils.TransactionFindOneByMap(modules.TransactionPromoPayout, mb.Uid, billNo, "", "", 1)
	//trx, err := utils.UUBonusWinTransactionFindOne(billNo, "")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		resp.Status = "9999"
		resp.ErrText = "system error"
		fmt.Println("OPCashBonus.TransactionFindOneByMap.ER", billNo, err)
		return resp
	}

	if err == nil {
		afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
		resp.Balance, _ = afterAmount.Truncate(2).Float64()
		return resp
	}

	curGame := utils.GetGameByBillNo("op", billNo)
	transArg := utils.TransactionArg{
		BillNo:      billNo,
		OperationNo: "",
		PlatformID:  modules.OPSlot,
		Amount:      payout.Abs(),
		CreatedAt:   req.Ts,
		GenType:     2,
		IsCmpl:      utils.GameIsCompliance(curGame),
		Provider:    "op",
		CashType:    modules.TransactionPromoPayout,
	}
	_, err = utils.TransactionAdd(mb, transArg)
	//_, err = utils.UUTransactionBonusWinExec(mb, billNo, "", modules.OPSlot, balance, payout.Abs(), req.Ts)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			afterAmount, _ := decimal.NewFromString(trx.AfterAmount)
			resp.Balance, _ = afterAmount.Truncate(2).Float64()
			fmt.Println("1062ERR op", billNo, err)
			return resp
		}

		resp.Status = "9999"
		resp.ErrText = "system error"
		fmt.Println("OPCashBonus.TransactionAdd.ERR", req.TransferID, req.UID, err)
		return resp
	}

	balance, err = utils.MemberBalance(mb.Uid)
	if err != nil {
		resp.Status = "9999"
		resp.ErrText = "utils.MemberBalance error"
		fmt.Println("utils.MemberBalance error:", err)
		return resp
	}

	resp.Balance, _ = balance.Truncate(2).Float64()

	return resp
}

func AesEncrypt(plaintext []byte, key []byte, aesIvDefValue string) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		fmt.Println("err=", err)
		return nil, errors.New("invalid decrypt key")
	}

	blockSize := block.BlockSize()
	plaintext = zeroPadding(plaintext, blockSize)
	iv := []byte(aesIvDefValue)
	blockMode := cipher.NewCBCEncrypter(block, iv)
	ciphertext := make([]byte, len(plaintext))
	blockMode.CryptBlocks(ciphertext, plaintext)
	return ciphertext, nil
}

func AesDecrypt(ciphertext []byte, key []byte, aesIvDefValue string) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("invalid decrypt key")
	}

	blockSize := block.BlockSize()
	if len(ciphertext) < blockSize {
		return nil, errors.New("ciphertext too short")
	}

	iv := []byte(aesIvDefValue)
	if len(ciphertext)%blockSize != 0 {
		return nil, errors.New("ciphertext is not a multiple of the block size")
	}

	blockMode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	blockMode.CryptBlocks(plaintext, ciphertext)
	plaintext = zeroUnpadding(plaintext)
	return plaintext, nil
}

func checkAesKey(strKey string) []byte {
	keyLen := len(strKey)
	arrKey := []byte(strKey)

	if keyLen >= 32 {
		return arrKey[:32]
	} else if keyLen >= 24 {
		return arrKey[:24]
	} else if keyLen >= 16 {
		return arrKey[:16]
	}

	tmp := make([]byte, 16)
	for i := 0; i < 16; i++ {
		if i < keyLen {
			tmp[i] = arrKey[i]
		} else {
			tmp[i] = '0'
		}
	}
	return tmp
}

func zeroPadding(sc []byte, blockSize int) []byte {
	padding := blockSize - len(sc)%blockSize
	padtext := bytes.Repeat([]byte{0}, padding)
	return append(sc, padtext...)
}

func zeroUnpadding(sc []byte) []byte {
	return bytes.TrimFunc(sc, func(r rune) bool {
		return r == rune(0)
	})
}

func opParseReqByCb(ctx *fasthttp.RequestCtx) ([]byte, int, int, error) {

	var (
		req   OPCommonReq
		xData = ctx.PostArgs().Peek("x")
		node  = modules.GameNodeB
	)

	// decrypt data
	decodedByte, _ := base64.RawURLEncoding.DecodeString(string(xData))
	decryptByte, _ := AesDecrypt(decodedByte, checkAesKey(utils.SubPlatConfig.OP.AgentKey), utils.SubPlatConfig.OP.Iv)
	err := helper.JsonUnmarshal(decryptByte, &req)
	if err == nil && req.Action != 0 {
		return decryptByte, req.Action, node, nil
	} else {
		ctx.Logger().Printf("Hit.opParseReqByCb.SubPlat.ERR %v %v", req.Action, err)
	}

	decryptByte, err = AesDecrypt(decodedByte, checkAesKey(utils.PlatConfig.OP.AgentKey), utils.PlatConfig.OP.Iv)
	if err != nil {
		ctx.Logger().Printf("Hit.opParseReqByCb.Plat.ERR %v", err)
		return decryptByte, req.Action, node, err
	}

	err = helper.JsonUnmarshal(decryptByte, &req)
	if err != nil {
		ctx.Logger().Printf("Hit.opParseReqByCb.Plat.Unmarshal.ERR %v", err)
		return decryptByte, req.Action, node, err
	}

	node = modules.GameNodeA
	ctx.Logger().Printf("op.decryptByte=%v", string(decryptByte))
	return decryptByte, req.Action, node, nil
}
