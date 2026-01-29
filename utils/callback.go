package utils

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"github.com/shopspring/decimal"
	"strings"
	"time"
)

const (
	Success             = "success"
	InternalError       = "internal error"
	PlayerNotFound      = "player not found"
	PlayerFrozen        = "player is frozen"
	InsufficientBalance = "insufficient balance"
	GameNotFound        = "game not found"
	RecordNotFound      = "record not found"
	RecordAlreadyExists = "record already exists"
	InvalidRemark       = "invalid remark"
	InvalidParameter    = "invalid parameter"
)

const (
	betGenType   = 2
	genType      = 3
	billNoFormat = "%v_%v"
)

type BalanceFd struct {
	Phone string `json:"phone"`
	Uid   string `json:"uid"`
}

type BalanceResult struct {
	Code    string          `json:"code"`
	Balance decimal.Decimal `json:"balance"`
	Member  modules.Member  `json:"member"`
}

func Balance(in BalanceFd) (BalanceResult, error) {

	var (
		err error
		mb  modules.Member
	)

	resp := BalanceResult{
		Code: InternalError,
	}

	if in.Uid != "" {
		mb, err = MemberFindOneByUID(in.Uid)
		if err != nil {
			resp.Code = PlayerNotFound
			return resp, err
		}
	}

	if in.Phone != "" {
		mb, err = MemberFindOne(in.Phone)
		if err != nil {
			resp.Code = PlayerNotFound
			return resp, err
		}
	}

	if mb.Uid == "" {
		resp.Code = PlayerNotFound
		return resp, fmt.Errorf("uid not found=%v", in.Uid)
	}

	if mb.State != 0 {
		resp.Code = PlayerFrozen
		return resp, nil
	}

	resp.Code = Success
	resp.Member = mb
	balance, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}

	resp.Balance = balance
	return resp, nil
}

type BetFd struct {
	Phone       string          `json:"phone"`
	Amount      decimal.Decimal `json:"amount"`
	Provider    string          `json:"provider"`
	GameId      string          `json:"game_id"`
	BillNo      string          `json:"bill_no"`
	OperationNo string          `json:"operation_no"`
	Time        time.Time       `json:"time"`
}

type BetResult struct {
	Code    string          `json:"code"`
	Balance decimal.Decimal `json:"balance"`
	Member  modules.Member  `json:"member"`
	Game    modules.Game    `json:"game"`
}

func Bet(in BetFd) (BetResult, error) {

	resp := BetResult{
		Code: InternalError,
	}

	if in.Phone == "" || in.Amount.IsZero() || in.Provider == "" || in.BillNo == "" ||
		in.OperationNo == "" || in.GameId == "" || in.Time.IsZero() {
		resp.Code = InvalidParameter
		return resp, nil
	}

	in.BillNo = fmt.Sprintf(billNoFormat, in.Provider, in.BillNo)
	mb, err := MemberFindOne(in.Phone)
	if err != nil {
		resp.Code = PlayerNotFound
		return resp, err
	}

	if mb.State != 0 {
		resp.Code = PlayerFrozen
		return resp, nil
	}

	resp.Member = mb
	balance, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}

	// 投注金额
	betAmount := in.Amount.Abs()
	if betAmount.GreaterThan(balance) {
		resp.Code = InsufficientBalance
		return resp, nil
	}

	g, err := CacheGameFindOne(in.Provider, in.GameId)
	if err != nil {
		resp.Code = GameNotFound
		return resp, err
	}

	resp.Game = g
	trans, err := TransactionFindOneByMap(modules.TransactionBet, mb.Uid, in.BillNo, in.OperationNo, g.PlatformId, betGenType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return resp, err
	} else if err == nil { //此处说明已经有该注单下注帐变了
		afterBalance, err := decimal.NewFromString(trans.AfterAmount)
		if err != nil {
			return resp, err
		}
		resp.Code = RecordAlreadyExists
		resp.Balance = afterBalance
		return resp, nil
	}

	transArg := TransactionArg{
		BillNo:      in.BillNo,
		OperationNo: in.OperationNo,
		Remark:      fmt.Sprintf("%v|%v", in.Provider, in.GameId),
		PlatformID:  g.PlatformId,
		Amount:      betAmount,
		CreatedAt:   in.Time.UnixMilli(),
		GenType:     betGenType,
		IsCmpl:      GameIsCompliance(g),
		Provider:    in.Provider,
		CashType:    modules.TransactionBet,
	}
	_, err = TransactionSub(mb, transArg)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Code = RecordAlreadyExists
			return resp, err
		}
		return resp, err
	}

	resp.Code = Success
	b, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}
	resp.Balance = b
	return resp, nil
}

type CancelFd struct {
	Phone       string          `json:"phone"`
	Amount      decimal.Decimal `json:"amount"`
	Provider    string          `json:"provider"`
	BillNo      string          `json:"bill_no"`
	OperationNo string          `json:"operation_no"`
	Time        time.Time       `json:"time"`
}

type CancelResult struct {
	Code    string          `json:"code"`
	Balance decimal.Decimal `json:"balance"`
	Member  modules.Member  `json:"member"`
	Game    modules.Game    `json:"game"`
}

func Cancel(in CancelFd) (CancelResult, error) {

	resp := CancelResult{
		Code: InternalError,
	}
	{
		if in.Phone == "" || in.Amount.IsZero() || in.Provider == "" || in.BillNo == "" || in.OperationNo == "" || in.Time.IsZero() {
			resp.Code = InvalidParameter
			return resp, nil
		}
	}
	in.BillNo = fmt.Sprintf(billNoFormat, in.Provider, in.BillNo)
	mb, err := MemberFindOne(in.Phone)
	if err != nil {
		resp.Code = PlayerNotFound
		return resp, err
	}
	if mb.State != 0 {
		resp.Code = PlayerFrozen
		return resp, nil
	}
	resp.Member = mb
	balance, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}
	resp.Balance = balance

	trans, err := TransactionFindOneByMap(modules.TransactionBet, mb.Uid, in.BillNo, in.OperationNo, "0", betGenType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return resp, err
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		resp.Code = RecordNotFound
		return resp, err
	}
	arr := strings.Split(trans.Remark, "|")
	if len(arr) != 2 {
		resp.Code = InvalidRemark
		return resp, nil
	}
	provider := arr[0]
	gameId := arr[1]
	g, err := CacheGameFindOne(provider, gameId)
	if err != nil {
		resp.Code = RecordNotFound
		return resp, err
	}
	resp.Game = g
	_, err = TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, in.BillNo, in.OperationNo, trans.PlatformId, genType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return resp, err
	}
	if err == nil {
		resp.Code = RecordAlreadyExists
		return resp, nil
	}

	transArg := TransactionArg{
		BillNo:      in.BillNo,
		OperationNo: in.OperationNo,
		PlatformID:  g.PlatformId,
		Amount:      in.Amount.Abs(),
		CreatedAt:   in.Time.UnixMilli(),
		GenType:     genType,
		IsCmpl:      GameIsCompliance(g),
		Provider:    in.Provider,
		CashType:    modules.TransactionBetCancel,
	}
	_, err = TransactionAdd(mb, transArg)
	//_, err = TransactionCancelExecWithMap(mb, in.BillNo, in.OperationNo, trans.PlatformId, balance, in.Amount.Abs(), in.Time.UnixMilli(), genType)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Code = RecordAlreadyExists
			return resp, err
		}
		return resp, err
	}

	resp.Code = Success
	b, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}

	resp.Balance = b
	return resp, nil
}

type SettleFd struct {
	Phone       string          `json:"phone"`
	Amount      decimal.Decimal `json:"amount"`
	Provider    string          `json:"provider"`
	BillNo      string          `json:"bill_no"`
	OperationNo string          `json:"operation_no"`
	Time        time.Time       `json:"time"`
}

type SettleResult struct {
	Code      string          `json:"code"`
	Balance   decimal.Decimal `json:"balance"`
	Member    modules.Member  `json:"member"`
	Game      modules.Game    `json:"game"`
	BetAmount decimal.Decimal `json:"bet_amount"`
}

func Settle(in SettleFd) (SettleResult, error) {

	var err error
	resp := SettleResult{
		Code: InternalError,
	}
	defer func() {
		fmt.Printf("callback.Settle=%+v,%v\n", resp, err)
	}()
	{
		if in.Phone == "" || in.Provider == "" || in.BillNo == "" || in.OperationNo == "" || in.Time.IsZero() {
			resp.Code = InvalidParameter
			return resp, nil
		}
	}
	in.BillNo = fmt.Sprintf(billNoFormat, in.Provider, in.BillNo)
	mb, err := MemberFindOne(in.Phone)
	if err != nil {
		resp.Code = PlayerNotFound
		return resp, err
	}
	if mb.State != 0 {
		resp.Code = PlayerFrozen
		return resp, nil
	}
	resp.Code = Success
	resp.Member = mb
	balance, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}
	resp.Balance = balance

	trans, err := TransactionFindOneByMap(modules.TransactionBet, mb.Uid, in.BillNo, in.OperationNo, "0", betGenType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return resp, err
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		resp.Code = RecordNotFound
		return resp, err
	}
	arr := strings.Split(trans.Remark, "|")
	if len(arr) != 2 {
		resp.Code = InvalidRemark
		return resp, nil
	}
	resp.BetAmount, err = decimal.NewFromString(trans.Amount)
	if err != nil {
		return resp, err
	}
	provider := arr[0]
	gameId := arr[1]
	g, err := CacheGameFindOne(provider, gameId)
	if err != nil {
		resp.Code = RecordNotFound
		return resp, err
	}
	resp.Game = g
	_, err = TransactionMapFindOne(modules.TransactionPayout, mb.Uid, in.BillNo, in.OperationNo, trans.PlatformId, genType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return resp, err
	}
	if err == nil {
		resp.Code = RecordAlreadyExists
		return resp, nil
	}

	transArg := TransactionArg{
		BillNo:      in.BillNo,
		OperationNo: in.OperationNo,
		PlatformID:  g.PlatformId,
		Amount:      in.Amount,
		CreatedAt:   in.Time.UnixMilli(),
		GenType:     genType,
		IsCmpl:      GameIsCompliance(g),
		Provider:    in.Provider,
		CashType:    modules.TransactionPayout,
	}
	_, err = TransactionAdd(mb, transArg)
	//_, err = TransactionSettleExecWithMap(mb, in.BillNo, in.OperationNo, trans.Remark, g.PlatformId, balance, in.Amount, in.Time.UnixMilli(), genType)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Code = RecordAlreadyExists
			return resp, err
		}
		return resp, err
	}
	resp.Code = Success
	b, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}
	resp.Balance = b
	return resp, nil
}

type JackpotFd struct {
	Phone       string          `json:"phone"`
	Amount      decimal.Decimal `json:"amount"`
	Provider    string          `json:"provider"`
	GameId      string          `json:"game_id"`
	BillNo      string          `json:"bill_no"`
	OperationNo string          `json:"operation_no"`
	Time        time.Time       `json:"time"`
}

type JackpotResult struct {
	Code    string          `json:"code"`
	Balance decimal.Decimal `json:"balance"`
	Member  modules.Member  `json:"member"`
	Game    modules.Game    `json:"game"`
}

func Jackpot(in JackpotFd) (JackpotResult, error) {

	resp := JackpotResult{
		Code: InternalError,
	}
	{
		if in.Phone == "" || in.Provider == "" || in.BillNo == "" || in.OperationNo == "" || in.GameId == "" || in.Time.IsZero() {
			resp.Code = InvalidParameter
			return resp, nil
		}
	}
	in.BillNo = fmt.Sprintf(billNoFormat, in.Provider, in.BillNo)
	mb, err := MemberFindOne(in.Phone)
	if err != nil {
		resp.Code = PlayerNotFound
		return resp, err
	}
	if mb.State != 0 {
		resp.Code = PlayerFrozen
		return resp, nil
	}
	resp.Member = mb
	//balance, err := MemberBalance(mb.Uid)
	//if err != nil {
	//	return resp, err
	//}
	g, err := CacheGameFindOne(in.Provider, in.GameId)
	if err != nil {
		resp.Code = GameNotFound
		return resp, err
	}
	resp.Game = g

	_, err = TransactionMapFindOne(modules.TransactionPromoWin, mb.Uid, in.BillNo, in.OperationNo, g.PlatformId, genType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return resp, err
	} else if err == nil { //此处说明已经有该注单下注帐变了
		resp.Code = RecordAlreadyExists
		return resp, nil
	}

	transArg := TransactionArg{
		BillNo:      in.BillNo,
		OperationNo: in.OperationNo,
		PlatformID:  g.PlatformId,
		Amount:      in.Amount,
		CreatedAt:   in.Time.UnixMilli(),
		GenType:     genType,
		IsCmpl:      GameIsCompliance(g),
		Provider:    in.Provider,
		CashType:    modules.TransactionPromoWin,
	}
	_, err = TransactionAdd(mb, transArg)
	//_, err = TransactionPromoWinExecWithMap(mb, in.BillNo, in.OperationNo, g.PlatformId, balance, in.Amount, in.Time.UnixMilli(), genType)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Code = RecordAlreadyExists
			return resp, err
		}
		return resp, err
	}

	resp.Code = Success
	b, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}
	resp.Balance = b
	return resp, nil
}

type ReSettleFd struct {
	Phone       string          `json:"phone"`
	Amount      decimal.Decimal `json:"amount"`
	Provider    string          `json:"provider"`
	BillNo      string          `json:"bill_no"`
	OperationNo string          `json:"operation_no"`
	Time        time.Time       `json:"time"`
}

type ReSettleResult struct {
	Code    string          `json:"code"`
	Balance decimal.Decimal `json:"balance"`
	Member  modules.Member  `json:"member"`
	Game    modules.Game    `json:"game"`
}

func ReSettle(in ReSettleFd) (ReSettleResult, error) {

	resp := ReSettleResult{
		Code: InternalError,
	}
	{
		if in.Phone == "" || in.Provider == "" || in.BillNo == "" || in.OperationNo == "" || in.Time.IsZero() {
			resp.Code = InvalidParameter
			return resp, nil
		}
	}
	in.BillNo = fmt.Sprintf(billNoFormat, in.Provider, in.BillNo)
	mb, err := MemberFindOne(in.Phone)
	if err != nil {
		resp.Code = PlayerNotFound
		return resp, err
	}
	if mb.State != 0 {
		resp.Code = PlayerFrozen
		return resp, nil
	}
	resp.Member = mb
	//balance, err := MemberBalance(mb.Uid)
	//if err != nil {
	//	return resp, err
	//}

	trans, err := TransactionFindOneByMap(modules.TransactionBet, mb.Uid, in.BillNo, in.OperationNo, "0", betGenType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return resp, err
	} else if errors.Is(err, sql.ErrNoRows) { //未找到下注账变
		resp.Code = RecordNotFound
		return resp, err
	}
	arr := strings.Split(trans.Remark, "|")
	if len(arr) != 2 {
		resp.Code = InvalidRemark
		return resp, nil
	}
	provider := arr[0]
	gameId := arr[1]
	g, err := CacheGameFindOne(provider, gameId)
	if err != nil {
		resp.Code = RecordNotFound
		return resp, err
	}
	resp.Game = g

	cashType := modules.TransactionResettlePlus
	if in.Amount.IsNegative() {
		cashType = modules.TransactionResettleDeduction
	}
	_, err = TransactionFindOneByMap(cashType, mb.Uid, in.BillNo, in.OperationNo, g.PlatformId, genType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return resp, err
	}
	if err == nil {
		resp.Code = RecordAlreadyExists
		return resp, nil
	}

	transArg := TransactionArg{
		BillNo:      in.BillNo,
		OperationNo: in.OperationNo,
		PlatformID:  g.PlatformId,
		Amount:      in.Amount.Abs(),
		CreatedAt:   in.Time.UnixMilli(),
		GenType:     genType,
		IsCmpl:      GameIsCompliance(g),
		Provider:    in.Provider,
		CashType:    modules.TransactionResettleDeduction,
	}

	if in.Amount.IsNegative() {
		_, err = TransactionSub(mb, transArg)
	} else {
		transArg.CashType = modules.TransactionResettlePlus
		_, err = TransactionAdd(mb, transArg)
	}
	//_, err = TransactionResettleExecWithMap(mb, in.BillNo, in.OperationNo, g.PlatformId, balance, in.Amount, cashType, in.Time.UnixMilli(), genType)
	if err != nil {
		if strings.HasPrefix(err.Error(), "Error 1062") {
			resp.Code = RecordAlreadyExists
			return resp, err
		}
		return resp, err
	}

	resp.Code = Success
	b, err := MemberBalance(mb.Uid)
	if err != nil {
		return resp, err
	}
	resp.Balance = b
	return resp, nil
}
