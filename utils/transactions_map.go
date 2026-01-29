package utils

import (
	"bytes"
	"database/sql"
	"fmt"
	"game/modules"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/goment"
	"github.com/valyala/fasthttp"
	"time"
)

func TransactionFindOneByMap(cashType int,
	uid, billNo, operationNo, platformID string, genType int) (modules.MemberTransaction, error) {

	var trans modules.MemberTransaction
	transMap, err := TransactionMapFindOne(cashType, uid, billNo, operationNo, platformID, genType)
	if err != nil {
		return trans, err
	}

	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err := t.Where(b.Eq("id", transMap.TransactionId)).Limit(1).MasterSelect(&trans)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}

	return trans, nil
}

func TransactionMapFindOne(cashType int,
	uid, billNo, operationNo, platformID string, genType int) (modules.TransactionMap, error) {

	var transMap modules.TransactionMap

	id := genTransMapId(cashType, uid, billNo, operationNo, platformID, genType)
	t := b.Table(MerchantDB, "fb_bet_transaction_map").Debug()
	n, err := t.Where(b.Eq("id", id)).Limit(1).MasterSelect(&transMap)
	if err != nil {
		return transMap, err
	}

	if n == 0 {
		return transMap, sql.ErrNoRows
	}

	return transMap, nil
}

func TransactionsFindByBillNo(cashType int,
	uid, billNo, operationNo, platformID string, genType int) ([]modules.MemberTransaction, error) {

	var (
		trans []modules.MemberTransaction
	)

	conds := []interface{}{
		b.Eq("uid", uid),
		b.Eq("bill_no", billNo),
		b.Eq("cash_type", cashType),
	}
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

func BetNSettleTransactionsByMap(cashTypes []int,
	uid, billNo, operationNo, platformID string, genType int) ([]modules.MemberTransaction, error) {

	var (
		ids      []string
		transIs  []string
		transMap []modules.TransactionMap
		trans    []modules.MemberTransaction
	)

	for _, cashType := range cashTypes {
		ids = append(ids, genTransMapId(cashType, uid, billNo, operationNo, platformID, genType))
	}

	tm := b.Table(MerchantDB, "fb_bet_transaction_map").Debug()
	n, err := tm.Fields("transaction_id").Where(b.In("id", ids)).MasterSelect(&transMap)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}

	for _, v := range transMap {
		transIs = append(transIs, v.TransactionId)
	}

	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err = t.Where(b.In("id", transIs)).MasterSelect(&trans)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}

	return trans, nil
}

func TransactionsByMap(cashType int,
	uid, operationNo string, genType int, billNos ...string) ([]modules.MemberTransaction, error) {

	var (
		ids      []string
		transIs  []string
		transMap []modules.TransactionMap
		trans    []modules.MemberTransaction
	)

	for _, billNo := range billNos {
		ids = append(ids, genTransMapId(cashType, uid, billNo, operationNo, "", genType))
	}

	tm := b.Table(MerchantDB, "fb_bet_transaction_map").Debug()
	n, err := tm.Fields("transaction_id").Where(b.In("id", ids)).MasterSelect(&transMap)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}
	for _, v := range transMap {
		transIs = append(transIs, v.TransactionId)
	}

	t := b.Table(MerchantDB, "fb_balance_transaction").Debug()
	n, err = t.Where(b.In("id", transIs)).MasterSelect(&trans)
	if err != nil {
		return trans, err
	}

	if n == 0 {
		return trans, sql.ErrNoRows
	}

	return trans, nil
}

// genTransMapId 1 默认全部 2 billNo 3 bilNo+operationNo
func genTransMapId(cashType int, uid, billNo, operationNo, platformID string, genType int) string {

	whites := make(map[string]bool, 0)

	var buf bytes.Buffer

	buf.WriteString(uid)
	buf.WriteString(fmt.Sprintf("%d", cashType))

	switch genType {
	case 2:
		buf.WriteString(billNo)
	case 3:
		buf.WriteString(billNo)
		buf.WriteString(operationNo)
	default:
		buf.WriteString(billNo)
		buf.WriteString(operationNo)
		if platformID != "" {
			if _, ok := whites[platformID]; ok {
				buf.WriteString(platformID)
			}
		}
	}

	return buf.String()
}

func getTransTimeRange(ctx *fasthttp.RequestCtx) (int64, int64) {

	now := ctx.Time()
	//今天开始和结束时间
	st, et := goment.Day(now, now.Location(), 0)
	begin, end := int64(0), int64(0)
	hour := now.Hour()
	if hour >= 23 {
		//开始结束取今天和明天
		y, m, d := now.Add(24 * time.Hour).Date()
		tomorrow := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
		begin = st.UnixMilli()
		end = tomorrow.Add(time.Second * 86399).UnixMilli()

	} else if hour < 2 {
		//开始结束取昨天和今天
		y, m, d := now.Add(-24 * time.Hour).Date()
		yesterday := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
		begin = yesterday.UnixMilli()
		end = et.UnixMilli()
	} else {
		//开始结束取今天
		begin = st.UnixMilli()
		end = et.UnixMilli()
	}

	return begin, end
}
