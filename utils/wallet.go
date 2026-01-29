package utils

import (
	"database/sql"
	"errors"
	"game/modules"
	b "github.com/levi380/contrib/borm"
	"github.com/valyala/fasthttp"
)

func BetTransactionFindOne(billNo, operationNo string) (modules.MemberTransaction, error) {

	trans := modules.MemberTransaction{}
	conds := []interface{}{}
	if billNo != "" {
		conds = append(conds, b.Eq("bill_no", billNo))
	}
	if operationNo != "" {
		conds = append(conds, b.Eq("operation_no", operationNo))
	}
	if len(conds) == 0 {
		return trans, errors.New("param error")
	}
	conds = append(conds, b.Eq("cash_type", modules.TransactionBet))
	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err := t.Where(conds...).Limit(1).MasterSelect(&trans)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}

	return trans, nil
}

func BetTransactionExists(billNo, operationNo string) error {

	var id string
	conds := []interface{}{}
	if billNo != "" {
		conds = append(conds, b.Eq("bill_no", billNo))
	}
	if operationNo != "" {
		conds = append(conds, b.Eq("operation_no", operationNo))
	}
	if len(conds) == 0 {
		return errors.New("param error")
	}
	conds = append(conds, b.Eq("cash_type", modules.TransactionBet))
	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err := t.Fields("id").Where(conds...).Limit(1).MasterSelect(&id)
	if err != nil {
		return err
	}

	if n == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func TipTransactionFindOne(billNo, operationNo string) (modules.MemberTransaction, error) {

	trans := modules.MemberTransaction{}
	conds := []interface{}{}
	if billNo != "" {
		conds = append(conds, b.Eq("bill_no", billNo))
	}
	if operationNo != "" {
		conds = append(conds, b.Eq("operation_no", operationNo))
	}
	if len(conds) == 0 {
		return trans, errors.New("param error")
	}
	conds = append(conds, b.Eq("cash_type", modules.TransactionTip))
	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err := t.Where(conds...).Limit(1).MasterSelect(&trans)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}

	return trans, nil
}

func BetNSettleTransactions(ctx *fasthttp.RequestCtx, billNo, operationNo string) ([]modules.MemberTransaction, error) {

	var (
		conds []any
		trans []modules.MemberTransaction
	)

	if billNo != "" {
		conds = append(conds, b.Eq("bill_no", billNo))
	}

	if operationNo != "" {
		conds = append(conds, b.Eq("operation_no", operationNo))
	}

	if len(conds) == 0 {
		return trans, errors.New("param error")
	}

	//获取时间区间
	begin, end := getTransTimeRange(ctx)
	conds = append(conds, b.Between("created_at", begin, end))
	//增加cash_type
	conds = append(conds, b.In("cash_type", []int{
		modules.TransactionBet,
		modules.TransactionPayout,
	}))

	ctx.Logger().Printf("BetNSettleTransactions.TimeRange %s %s %d %d", billNo, operationNo, begin, end)
	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err := t.Where(conds...).MasterSelect(&trans)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}

	return trans, nil
}

func PayoutTransactionFindOne(billNo, operationNo string) (modules.MemberTransaction, error) {

	trans := modules.MemberTransaction{}
	conds := []interface{}{}
	if billNo != "" {
		conds = append(conds, b.Eq("bill_no", billNo))
	}
	if operationNo != "" {
		conds = append(conds, b.Eq("operation_no", operationNo))
	}
	if len(conds) == 0 {
		return trans, errors.New("param error")
	}
	conds = append(conds, b.Eq("cash_type", modules.TransactionPayout))
	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err := t.Where(conds...).Limit(1).MasterSelect(&trans)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}

	return trans, nil
}

func PayoutTransactionExists(billNo, operationNo string) error {

	var id string
	conds := []interface{}{}
	if billNo != "" {
		conds = append(conds, b.Eq("bill_no", billNo))
	}
	if operationNo != "" {
		conds = append(conds, b.Eq("operation_no", operationNo))
	}
	if len(conds) == 0 {
		return errors.New("param error")
	}

	conds = append(conds, b.Eq("cash_type", modules.TransactionPayout))
	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err := t.Fields("id").Where(conds...).Limit(1).MasterSelect(&id)
	if err != nil {
		return err
	}

	if n == 0 {
		return sql.ErrNoRows
	}

	return nil
}
