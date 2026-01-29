package utils

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/shopspring/decimal"
	"strconv"
	"time"
)

func TransactionBetExecWithMap(mb modules.Member, billNo, operationNo, remark, platformID string,
	balance, betAmount decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		if platformID == modules.EVO {
			time.Sleep(2 * time.Second)
		} else {
			return "", errors.New("lock")
		}
	}

	defer lock.Release(Ctx)

	if !checkoutBetAmount(Prefix, mb.Phone, betAmount) {
		return "", errors.New("bet limit")
	}

	curPlatformId := platformID
	if platformID == "" {
		curPlatformId = "0"
	}
	id := helper.GenId()
	betAfterAmount := balance.Sub(betAmount)
	trans := modules.MemberTransaction{
		Id:           id,
		Device:       "0",
		Uid:          mb.Uid,
		PlatformId:   platformID,
		Username:     mb.Username,
		BillNo:       billNo,
		CashType:     modules.TransactionBet,
		BusinessType: modules.TransactionGameClass,
		Amount:       betAmount.String(),
		BeforeAmount: balance.String(),
		AfterAmount:  betAfterAmount.String(),
		OperationNo:  operationNo,
		OperatorUid:  "0",
		CreatedAt:    createdAt,
		State:        OrderStateSettled,
		Tester:       mb.Tester,
		Remark:       remark,
		NickName:     mb.NickName,
		Vip:          mb.Vip,
		Phone:        mb.Phone,
	}

	transMap := modules.TransactionMap{
		Id:            genTransMapId(modules.TransactionBet, mb.Uid, billNo, operationNo, platformID, genType),
		BillNo:        billNo,
		TransactionId: trans.Id,
		Uid:           mb.Uid,
		PlatformId:    curPlatformId,
		OperationNo:   operationNo,
		CashType:      modules.TransactionBet,
		CreatedAt:     createdAt / 1000,
	}

	record := b.V{}
	if betAmount.GreaterThan(decimal.Zero) {
		record["balance"] = b.U(fmt.Sprintf("balance-%s", betAmount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
		if err != nil {
			fmt.Println(err)
			return err
		}

		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
			fmt.Println("TransactionBetSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}

		if len(record) > 0 {
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				fmt.Println(err)
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

func TransactionJiliSessionBetExecWithMap(mb modules.Member, billNo, operationNo, remark, platformID string,
	balance, betAmount decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		if platformID == modules.EVO {
			time.Sleep(2 * time.Second)
		} else {
			return "", errors.New("lock")
		}
	}

	defer lock.Release(Ctx)

	if !checkoutBetAmount(Prefix, mb.Phone, betAmount) {
		return "", errors.New("bet limit")
	}

	curPlatformId := platformID
	if platformID == "" {
		curPlatformId = "0"
	}
	id := helper.GenId()
	betAfterAmount := balance.Sub(betAmount)
	trans := modules.MemberTransaction{
		Id:           id,
		Device:       "0",
		Uid:          mb.Uid,
		PlatformId:   platformID,
		Username:     mb.Username,
		BillNo:       billNo,
		CashType:     modules.TransactionBet,
		BusinessType: modules.TransactionGameClass,
		Amount:       betAmount.String(),
		BeforeAmount: balance.String(),
		AfterAmount:  betAfterAmount.String(),
		OperationNo:  operationNo,
		OperatorUid:  "0",
		CreatedAt:    createdAt,
		State:        OrderStateSettled,
		Tester:       mb.Tester,
		Remark:       remark,
		NickName:     mb.NickName,
		Vip:          mb.Vip,
		Phone:        mb.Phone,
	}

	transMap := modules.TransactionMap{
		Id:            genTransMapId(modules.TransactionBet, mb.Uid, billNo, operationNo, platformID, genType),
		BillNo:        billNo,
		TransactionId: trans.Id,
		Uid:           mb.Uid,
		PlatformId:    curPlatformId,
		OperationNo:   operationNo,
		CashType:      modules.TransactionBet,
		CreatedAt:     createdAt / 1000,
	}

	orderTrans := modules.TransactionMap{
		Id:            genTransMapId(modules.TransactionBet, mb.Uid, billNo, "", platformID, genType),
		BillNo:        billNo,
		TransactionId: trans.Id,
		Uid:           mb.Uid,
		PlatformId:    curPlatformId,
		OperationNo:   operationNo,
		CashType:      modules.TransactionBet,
		CreatedAt:     createdAt / 1000,
	}

	record := b.V{}
	if betAmount.GreaterThan(decimal.Zero) {
		record["balance"] = b.U(fmt.Sprintf("balance-%s", betAmount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
		if err != nil {
			fmt.Println(err)
			return err
		}

		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
			fmt.Println("TransactionBetSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}
		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&orderTrans, b.OnDuplicateKeyUpdate(b.V{
			"created_at": createdAt,
		})); err != nil {
			fmt.Println("TransactionBetSaveMap.orderTrans.ERR", mb.Uid, billNo, "", platformID, err)
			return err
		}

		if len(record) > 0 {
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				fmt.Println(err)
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

func TransactionSettleExecWithMap(mb modules.Member, billNo, operationNo, remark, platformID string,
	balance, settleAmount decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("settle:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		if platformID == modules.EVO {
			time.Sleep(2 * time.Second)
		} else {
			return "", errors.New("lock")
		}
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	//updateRecord := b.V{
	//	"state": OrderStateSettled,
	//}
	//ex := []interface{}{}
	//if billNo != "" {
	//	ex = append(ex, b.Eq("bill_no", billNo))
	//}
	//// PP/MG场馆结算仅以billNo做依据
	//if operationNo != "" &&
	//	platformID != modules.PP &&
	//	platformID != modules.PPSlot {
	//	ex = append(ex, b.Eq("operation_no", operationNo))
	//}
	//if len(ex) == 0 {
	//	return id, errors.New("param error")
	//}
	//
	//ex = append(ex, b.Eq("cash_type", modules.TransactionBet))

	trans := modules.MemberTransaction{}
	transMap := modules.TransactionMap{}
	record := b.V{}
	if settleAmount.GreaterThan(decimal.Zero) {
		betAfterAmount := balance.Add(settleAmount)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionPayout,
			BusinessType: modules.TransactionGameClass,
			Amount:       settleAmount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  betAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			Remark:       remark,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap = modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionPayout, mb.Uid, billNo, operationNo, platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionPayout,
			CreatedAt:     createdAt / 1000,
		}

		if platformID == "" {
			transMap.PlatformId = "0"
		}

		if settleAmount.GreaterThan(decimal.Zero) {
			record["balance"] = b.U(fmt.Sprintf("balance+%s", settleAmount.Abs().String()))
		}
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		//_, err := b.Table(tx, "fb_balance_transaction").Debug().Where(ex...).Update(updateRecord)
		//if err != nil {
		//	fmt.Println(err)
		//	return err
		//}
		if len(record) > 0 {
			_, err := b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				fmt.Println(err)
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionBetSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				fmt.Println(err)
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

func TransactionSlotBetNSettleCancelExecWithMap(mb modules.Member, billNo, operationNo, platformID string,
	cashType int, balance, amount decimal.Decimal, createdAt int64, genType int) error {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	//updateRecord := b.V{
	//	"state": OrderStateCancelled,
	//}
	//ex := []interface{}{
	//	b.Eq("bill_no", billNo),
	//}
	//if operationNo != "" {
	//	ex = append(ex, b.Eq("operation_no", operationNo))
	//}

	trans := modules.MemberTransaction{}
	transMap := modules.TransactionMap{}
	record := b.V{}
	if !amount.IsZero() {
		afterAmount := balance.Add(amount)
		oper := "+"
		if amount.IsNegative() {
			oper = "-"
		}
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     cashType,
			BusinessType: modules.TransactionGameClass,
			Amount:       amount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  afterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateCancelled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap = modules.TransactionMap{
			Id:            genTransMapId(cashType, mb.Uid, billNo, operationNo, platformID, genType),
			TransactionId: trans.Id,
			BillNo:        billNo,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      cashType,
			CreatedAt:     createdAt / 1000,
		}

		if platformID == "" {
			transMap.PlatformId = "0"
		}

		record["balance"] = b.U(fmt.Sprintf("balance%s%s", oper, amount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		//_, err := b.Table(tx, "fb_balance_transaction").Debug().Where(ex...).Update(updateRecord)
		//if err != nil {
		//	fmt.Println(err)
		//	return err
		//}
		if len(record) > 0 {
			_, err := b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				fmt.Println(err)
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionSlotBetNSettleCancelSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				fmt.Println(err)
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")
	return nil
}

func TransactionsCancelExecWithMap(mb modules.Member, operationNo, platformID string,
	billNos []string, balance, betAmount decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	//updateRecord := b.V{
	//	"state": OrderStateCancelled,
	//}
	//ex := []interface{}{}
	//if len(billNos) != 0 {
	//	ex = append(ex, b.In("bill_no", billNos))
	//}
	//if operationNo != "" {
	//	ex = append(ex, b.Eq("operation_no", operationNo))
	//}
	//if len(ex) == 0 {
	//	return id, errors.New("param error")
	//}

	trans := modules.MemberTransaction{}
	transMap := modules.TransactionMap{}
	record := b.V{}
	if betAmount.GreaterThan(decimal.Zero) {
		afterAmount := balance.Add(betAmount)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       operationNo,
			CashType:     modules.TransactionBetCancel,
			BusinessType: modules.TransactionGameClass,
			Amount:       betAmount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  afterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateCancelled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap = modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionBetCancel, mb.Uid, "", operationNo, platformID, genType),
			BillNo:        "",
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionBetCancel,
			CreatedAt:     createdAt / 1000,
		}

		record["balance"] = b.U(fmt.Sprintf("balance+%s", betAmount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		if len(record) > 0 {
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				fmt.Println(err)
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionsCancelSaveMapERR", mb.Uid, operationNo, platformID, err)
				return err
			}

			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				fmt.Println(err)
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

func TransactionCancelExecWithMap(mb modules.Member, billNo, operationNo, platformID string,
	balance, betAmount decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("cancel:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		if platformID == modules.EVO {
			time.Sleep(2 * time.Second)
		} else {
			return "", errors.New("lock")
		}
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	//updateRecord := b.V{
	//	"state": OrderStateCancelled,
	//}
	//ex := []interface{}{}
	//if billNo != "" {
	//	ex = append(ex, b.Eq("bill_no", billNo))
	//}
	//if operationNo != "" {
	//	ex = append(ex, b.Eq("operation_no", operationNo))
	//}
	//if len(ex) == 0 {
	//	return id, errors.New("param error")
	//}

	transMap := modules.TransactionMap{}
	trans := modules.MemberTransaction{}
	record := b.V{}
	if betAmount.GreaterThan(decimal.Zero) {
		afterAmount := balance.Add(betAmount)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionBetCancel,
			BusinessType: modules.TransactionGameClass,
			Amount:       betAmount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  afterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateCancelled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap = modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionBetCancel, mb.Uid, billNo, operationNo, platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionBetCancel,
			CreatedAt:     createdAt / 1000,
		}

		if platformID == "" {
			transMap.PlatformId = "0"
		}

		record["balance"] = b.U(fmt.Sprintf("balance+%s", betAmount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		//_, err := b.Table(tx, "fb_balance_transaction").Debug().Where(ex...).Update(updateRecord)
		//if err != nil {
		//	fmt.Println(err)
		//	return err
		//}
		if len(record) > 0 {
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionCancelSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionCancelExecERR", mb.Uid, billNo, operationNo, platformID, err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

func TransactionsIndependentSettleExecWithMap(mb modules.Member, platformID string, bets []BatchOrder,
	balance, settleAmount decimal.Decimal, createdAt int64, genType int) error {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	var (
		trans    []modules.MemberTransaction
		transMap []modules.TransactionMap
		betIds   []string
	)

	transPlatformId := platformID
	beforeAmount := balance
	if transPlatformId == "" {
		transPlatformId = "0"
	}

	for _, v := range bets {
		curTransId := helper.GenId()
		betIds = append(betIds, v.BillNo)
		if v.Amount.IsZero() {
			continue
		}
		afterAmount := beforeAmount.Add(v.Amount)
		trans = append(trans, modules.MemberTransaction{
			Id:           curTransId,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       v.BillNo,
			CashType:     modules.TransactionPayout,
			BusinessType: modules.TransactionGameClass,
			Amount:       v.Amount.String(),
			BeforeAmount: beforeAmount.String(),
			AfterAmount:  afterAmount.String(),
			OperationNo:  v.OperationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		})

		transMap = append(transMap, modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionPayout, mb.Uid, v.BillNo, v.OperationNo, platformID, genType),
			BillNo:        v.BillNo,
			TransactionId: curTransId,
			OperationNo:   v.OperationNo,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			CashType:      modules.TransactionPayout,
			CreatedAt:     createdAt / 1000,
		})

		beforeAmount = afterAmount
	}
	if len(betIds) == 0 {
		return errors.New("param error")
	}

	//ex := []interface{}{
	//	b.Eq("platform_id", platformID),
	//	b.In("bill_no", betIds),
	//	b.Eq("cash_type", modules.TransactionBet),
	//}
	//if len(ex) == 0 {
	//	return errors.New("param error")
	//}

	record := b.V{}
	if !settleAmount.IsZero() {
		op := "+"
		if settleAmount.IsNegative() {
			op = "-"
		}
		record["balance"] = b.U(fmt.Sprintf("balance%s%s", op, settleAmount.Abs().String()))
	}

	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		//_, err := b.Table(tx, "fb_balance_transaction").Debug().Where(ex...).Update(b.V{
		//	"state": OrderStateSettled,
		//})
		//if err != nil {
		//	fmt.Println(err)
		//	return err
		//}

		if len(trans) > 0 {
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionsIndependentSettleSaveMapERR", mb.Uid, platformID, err)
				return err
			}
		}

		if len(record) > 0 {
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionsIndependentSettleERR", mb.Uid, platformID, err)
		return err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return nil
}

func TransactionPromoWinExecWithMap(mb modules.Member, billNo, operationNo, platformID string, balance,
	promoWin decimal.Decimal, createdAt int64, genType int, cashTypes ...int) (string, error) {

	cashType := modules.TransactionPromoWin
	if len(cashTypes) > 0 {
		cashType = cashTypes[0]
	}
	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	trans := modules.MemberTransaction{}
	transMap := modules.TransactionMap{}
	record := b.V{}
	if promoWin.GreaterThan(decimal.Zero) {
		betAfterAmount := balance.Add(promoWin)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     cashType,
			BusinessType: modules.TransactionGameClass,
			Amount:       promoWin.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  betAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap = modules.TransactionMap{
			Id:            genTransMapId(cashType, mb.Uid, billNo, operationNo, platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      cashType,
			CreatedAt:     createdAt / 1000,
		}

		if platformID == "" {
			transMap.PlatformId = "0"
		}

		record["balance"] = b.U(fmt.Sprintf("balance+%s", promoWin.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		if len(record) > 0 {
			fmt.Printf("TransactionPromoWinExecWithMap.fb_balance_transaction.trans=%+v\n", trans)
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionPromoWinSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			if len(record) > 0 {
				uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
				_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionPromoWinERR", mb.Uid, billNo, operationNo, platformID, err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

// TransactionVenueTransferInExecWithMap 主钱包转入场馆
func TransactionVenueTransferInExecWithMap(mb modules.Member, billNo, operationNo, remark, platformID string,
	balance, betAmount decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	betAfterAmount := balance.Sub(betAmount)
	trans := modules.MemberTransaction{
		Id:           id,
		Device:       "0",
		Uid:          mb.Uid,
		PlatformId:   platformID,
		Username:     mb.Username,
		BillNo:       billNo,
		CashType:     modules.TransactionVenueTransferIn,
		BusinessType: modules.TransactionGameClass,
		Amount:       betAmount.String(),
		BeforeAmount: balance.String(),
		AfterAmount:  betAfterAmount.String(),
		OperationNo:  operationNo,
		OperatorUid:  "0",
		CreatedAt:    createdAt,
		State:        OrderStateSettled,
		Tester:       mb.Tester,
		Remark:       remark,
		NickName:     mb.NickName,
		Vip:          mb.Vip,
		Phone:        mb.Phone,
	}
	curPlatformId := platformID
	if curPlatformId == "" {
		curPlatformId = "0"
	}
	//为了方便查询插入两条mapping记录
	transMap := []modules.TransactionMap{
		{
			Id:            genTransMapId(modules.TransactionVenueTransferIn, mb.Uid, billNo, "", platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    curPlatformId,
			//OperationNo:   operationNo,
			CashType:  modules.TransactionVenueTransferIn,
			CreatedAt: createdAt / 1000,
		},
		{
			Id: genTransMapId(modules.TransactionVenueTransferIn, mb.Uid, "", operationNo, platformID, genType),
			//BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    curPlatformId,
			OperationNo:   operationNo,
			CashType:      modules.TransactionVenueTransferIn,
			CreatedAt:     createdAt / 1000,
		},
	}

	record := b.V{}
	if betAmount.GreaterThan(decimal.Zero) {
		record["balance"] = b.U(fmt.Sprintf("balance-%s", betAmount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
		if err != nil {
			return err
		}

		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
			fmt.Println("TransactionTransferInSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}

		if len(record) > 0 {
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionTransferInERR", mb.Uid, billNo, operationNo, platformID, err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

// TransactionVenueTransferOutExecWithMap 场馆转入主钱包
func TransactionVenueTransferOutExecWithMap(mb modules.Member, billNo, operationNo, remark, platformID string,
	balance, settleAmount decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	trans := modules.MemberTransaction{}
	transMap := modules.TransactionMap{}
	record := b.V{}
	if settleAmount.GreaterThan(decimal.Zero) {
		betAfterAmount := balance.Add(settleAmount)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionVenueTransferOut,
			BusinessType: modules.TransactionGameClass,
			Amount:       settleAmount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  betAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			Remark:       remark,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap = modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionVenueTransferOut, mb.Uid, billNo, operationNo, platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionVenueTransferOut,
			CreatedAt:     createdAt / 1000,
		}

		if platformID == "" {
			transMap.PlatformId = "0"
		}

		err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionTransferOutSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			record["balance"] = b.U(fmt.Sprintf("balance+%s", settleAmount.Abs().String()))
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				return err
			}

			return nil
		})
		if err != nil {
			fmt.Println("TransactionTransferOutERR", mb.Uid, billNo, operationNo, platformID, err)
			return id, err
		}

		MemberUpdateCache(mb.Uid, createdAt)
		topic := "balance/" + mb.Uid
		MqttPublish(topic, "balance")
	}

	return id, nil
}

func TransactionResettleExecWithMap(mb modules.Member, billNo, operationNo, platformID string, balance,
	amount decimal.Decimal, cashType int, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	//ex := []interface{}{}
	//if billNo != "" {
	//	ex = append(ex, b.Eq("bill_no", billNo))
	//}
	//if operationNo != "" {
	//	ex = append(ex, b.Eq("operation_no", operationNo))
	//}
	//if len(ex) == 0 {
	//	return id, errors.New("param error")
	//}

	// 结算为输的注单，只修改状态，不产生帐变，场馆业务代码自行控制
	afterAmount := balance.Add(amount)
	if cashType == modules.TransactionResettleDeduction {
		afterAmount = balance.Sub(amount)
	}

	trans := modules.MemberTransaction{
		Id:           id,
		Device:       "0",
		Uid:          mb.Uid,
		PlatformId:   platformID,
		Username:     mb.Username,
		BillNo:       operationNo,
		CashType:     cashType,
		BusinessType: modules.TransactionGameClass,
		Amount:       amount.String(),
		BeforeAmount: balance.String(),
		AfterAmount:  afterAmount.String(),
		OperationNo:  operationNo,
		OperatorUid:  "0",
		CreatedAt:    createdAt,
		State:        OrderStateResettled,
		Tester:       mb.Tester,
		NickName:     mb.NickName,
		Vip:          mb.Vip,
		Phone:        mb.Phone,
	}

	transMap := modules.TransactionMap{
		Id:            genTransMapId(cashType, mb.Uid, billNo, operationNo, platformID, genType),
		BillNo:        billNo,
		TransactionId: trans.Id,
		Uid:           mb.Uid,
		PlatformId:    platformID,
		OperationNo:   operationNo,
		CashType:      cashType,
		CreatedAt:     createdAt / 1000,
	}
	if platformID == "" {
		transMap.PlatformId = "0"
	}

	record := b.V{}
	operate := "+"
	if cashType == modules.TransactionResettleDeduction {
		operate = "-"
	}

	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		//_, err := b.Table(tx, "fb_balance_transaction").Debug().Where(ex...).Update(b.V{
		//	"state": OrderStateResettled,
		//})
		//if err != nil {
		//	fmt.Println(err)
		//	return err
		//}

		_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
		if err != nil {
			return err
		}

		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
			fmt.Println("TransactionResettleSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}

		record["balance"] = b.U(fmt.Sprintf("balance%s%s", operate, amount.Abs().String()))
		uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
		_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionResettleERR", mb.Uid, billNo, operationNo, platformID, err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")
	return id, nil
}

// TransactionAdvanceCancelExecWithMap 提前收到的取消投注请求（在投注请求之前）
func TransactionAdvanceCancelExecWithMap(mb modules.Member, billNo, operationNo, platformID string,
	balance, amount decimal.Decimal, createdAt int64, genType int) error {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	existMap, err := TransactionMapFindOne(modules.TransactionBetCancel, mb.Uid, billNo, "", "", genType)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if existMap.Id != "" {
		return nil
	}

	trans := []modules.MemberTransaction{
		{
			Id:           helper.GenId(),
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionBet,
			BusinessType: modules.TransactionGameClass,
			Amount:       amount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  balance.String(),
			OperationNo:  operationNo,
			CreatedAt:    createdAt,
			OperatorUid:  "0",
			State:        OrderStateCancelled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		},
		{
			Id:           helper.GenId(),
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionBetCancel,
			BusinessType: modules.TransactionGameClass,
			Amount:       amount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  balance.String(),
			OperationNo:  operationNo,
			CreatedAt:    createdAt,
			OperatorUid:  "0",
			State:        OrderStateCancelled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		},
	}

	transMap := []modules.TransactionMap{
		{
			Id:            genTransMapId(modules.TransactionBet, mb.Uid, billNo, "", "", genType),
			BillNo:        billNo,
			TransactionId: trans[0].Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionBet,
			CreatedAt:     createdAt / 1000,
		},
		{
			Id:            genTransMapId(modules.TransactionBetCancel, mb.Uid, billNo, "", "", genType),
			BillNo:        billNo,
			TransactionId: trans[1].Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionBetCancel,
			CreatedAt:     createdAt / 1000,
		},
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
		if err != nil {
			fmt.Println("TransactionAdvanceCancelERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}
		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
			fmt.Println("TransactionAdvanceCancelSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}
		return nil
	})

	return err
}

func TransactionsIndependentSettleExeWithMap(mb modules.Member, platformID string, bets []BatchOrder,
	balance, settleAmount decimal.Decimal, createdAt int64, genType int) error {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	var (
		trans    []modules.MemberTransaction
		transMap []modules.TransactionMap
		betIds   []string
	)

	transPlatformId := platformID
	beforeAmount := balance
	if transPlatformId == "" {
		transPlatformId = "0"
	}

	for _, v := range bets {
		curTransId := helper.GenId()
		betIds = append(betIds, v.BillNo)
		if v.Amount.IsZero() {
			continue
		}
		afterAmount := beforeAmount.Add(v.Amount)
		trans = append(trans, modules.MemberTransaction{
			Id:           curTransId,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       v.BillNo,
			CashType:     modules.TransactionPayout,
			BusinessType: modules.TransactionGameClass,
			Amount:       v.Amount.String(),
			BeforeAmount: beforeAmount.String(),
			AfterAmount:  afterAmount.String(),
			OperationNo:  v.OperationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		})

		transMap = append(transMap, modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionPayout, mb.Uid, v.BillNo, "", platformID, genType),
			BillNo:        v.BillNo,
			TransactionId: curTransId,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			CashType:      modules.TransactionPayout,
			CreatedAt:     createdAt / 1000,
		})

		beforeAmount = afterAmount
	}
	if len(betIds) == 0 {
		return errors.New("param error")
	}

	//ex := []interface{}{
	//	b.Eq("platform_id", platformID),
	//	b.In("bill_no", betIds),
	//	b.Eq("cash_type", modules.TransactionBet),
	//}
	//if len(ex) == 0 {
	//	return errors.New("param error")
	//}

	record := b.V{}
	if !settleAmount.IsZero() {
		op := "+"
		if settleAmount.IsNegative() {
			op = "-"
		}
		record["balance"] = b.U(fmt.Sprintf("balance%s%s", op, settleAmount.Abs().String()))
	}

	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		//_, err := b.Table(tx, "fb_balance_transaction").Debug().Where(ex...).Update(b.V{
		//	"state": OrderStateSettled,
		//})
		//if err != nil {
		//	fmt.Println(err)
		//	return err
		//}

		if len(trans) > 0 {
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				fmt.Println(err)
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionsIndependentSettleExeWithMapSaveMapERR", mb.Uid, platformID, err)
				return err
			}
		}

		if len(record) > 0 {
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				fmt.Println(err)
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return nil
}

func TransactionCQ9PayoffExecWithMap(mb modules.Member, billNo, operationNo, platformID string, balance,
	amount decimal.Decimal, createdAt int64, genType int) error {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	if amount.GreaterThan(decimal.Zero) {
		afterAmount := balance.Add(amount)
		trans := modules.MemberTransaction{
			Id:           helper.GenId(),
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionCQ9Payoff,
			BusinessType: modules.TransactionGameClass,
			Amount:       amount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  afterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap := modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionCQ9Payoff, mb.Uid, billNo, operationNo, platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionCQ9Payoff,
			CreatedAt:     createdAt / 1000,
		}
		if platformID == "" {
			transMap.PlatformId = "0"
		}

		record := b.V{}
		err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionCQ9PayoffSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			record["balance"] = b.U(fmt.Sprintf("balance+%s", amount.Abs().String()))
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				return err
			}

			return nil
		})
		if err != nil {
			fmt.Println("TransactionCQ9PayoffERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}

		MemberUpdateCache(mb.Uid, createdAt)
		topic := "balance/" + mb.Uid
		MqttPublish(topic, "balance")
	}

	return nil
}

func TransactionEVOPrizeExecWithMap(mb modules.Member,
	billNo, operationNo, platformID string, balance, amount decimal.Decimal, createdAt int64, genType int) error {

	lockKey := fmt.Sprintf("evo:prize:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	if amount.GreaterThan(decimal.Zero) {
		afterAmount := balance.Add(amount)
		trans := modules.MemberTransaction{
			Id:           helper.GenId(),
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionEVOPrize,
			BusinessType: modules.TransactionGameClass,
			Amount:       amount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  afterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap := modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionEVOPrize, mb.Uid, billNo, operationNo, platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionEVOPrize,
			CreatedAt:     createdAt / 1000,
		}

		record := b.V{}
		err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionEVOPrizeSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			record["balance"] = b.U(fmt.Sprintf("balance+%s", amount.Abs().String()))
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				return err
			}

			return nil
		})
		if err != nil {
			fmt.Println("TransactionEVOPrizeERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}

		MemberUpdateCache(mb.Uid, createdAt)
		topic := "balance/" + mb.Uid
		MqttPublish(topic, "balance")
	}

	return nil
}

func TransactionSlotBetNSettleExecWithMap(mb modules.Member, billNo, operationNo, platformID string,
	balance, betAmount, settleAmount decimal.Decimal, createdAt int64, genType int) error {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	if !checkoutBetAmount(Prefix, mb.Phone, betAmount) {
		return errors.New("bet limit")
	}

	var (
		trans    []modules.MemberTransaction
		transMap []modules.TransactionMap
	)

	transMapPlatformId := platformID
	if transMapPlatformId == "" {
		transMapPlatformId = "0"
	}

	betAfterAmount := balance.Sub(betAmount)
	winAmount := settleAmount.Sub(betAmount)
	betTransId := helper.GenId()
	trans = append(trans, modules.MemberTransaction{
		Id:           betTransId,
		Device:       "0",
		Uid:          mb.Uid,
		PlatformId:   platformID,
		Username:     mb.Username,
		BillNo:       billNo,
		CashType:     modules.TransactionBet,
		BusinessType: modules.TransactionGameClass,
		Amount:       betAmount.String(),
		BeforeAmount: balance.String(),
		AfterAmount:  betAfterAmount.String(),
		OperationNo:  operationNo,
		OperatorUid:  "0",
		CreatedAt:    createdAt,
		State:        OrderStateSettled,
		Tester:       mb.Tester,
		NickName:     mb.NickName,
		Vip:          mb.Vip,
		Phone:        mb.Phone,
	})

	transMap = append(transMap, modules.TransactionMap{
		Id:            genTransMapId(modules.TransactionBet, mb.Uid, billNo, operationNo, platformID, genType),
		TransactionId: betTransId,
		BillNo:        billNo,
		Uid:           mb.Uid,
		PlatformId:    transMapPlatformId,
		OperationNo:   operationNo,
		CashType:      modules.TransactionBet,
		CreatedAt:     createdAt / 1000,
	})

	if settleAmount.Cmp(decimal.Zero) > 0 {
		settleTransId := helper.GenId()
		settleAfterAmount := betAfterAmount.Add(settleAmount)
		trans = append(trans, modules.MemberTransaction{
			Id:           settleTransId,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionPayout,
			BusinessType: modules.TransactionGameClass,
			Amount:       settleAmount.String(),
			BeforeAmount: betAfterAmount.String(),
			AfterAmount:  settleAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt + 1,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		})

		transMap = append(transMap, modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionPayout, mb.Uid, billNo, operationNo, platformID, genType),
			TransactionId: settleTransId,
			BillNo:        billNo,
			Uid:           mb.Uid,
			PlatformId:    transMapPlatformId,
			OperationNo:   operationNo,
			CashType:      modules.TransactionPayout,
			CreatedAt:     createdAt / 1000,
		})
	}

	record := b.V{}
	cmp := winAmount.Cmp(decimal.Zero)
	if cmp != 0 {
		operate := "-"
		if cmp == 1 {
			operate = "+"
		}
		record["balance"] = b.U(fmt.Sprintf("balance%s%s", operate, winAmount.Abs().String()))
	}

	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		_, err := b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
		if err != nil {
			fmt.Println(err)
			return err
		}

		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
			fmt.Println("TransactionSlotBetNSettleSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}

		if len(record) > 0 {
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				fmt.Println(err)
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")
	return nil
}

func TransactionAdjustExecWithMap(mb modules.Member, billNo, operationNo, platformID, remark string,
	balance, amount decimal.Decimal, cashType int, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	// 结算为输的注单，只修改状态，不产生帐变，场馆业务代码自行控制
	afterAmount := balance.Add(amount)
	if cashType == modules.TransactionAdjustDiv {
		afterAmount = balance.Sub(amount)
	}

	trans := modules.MemberTransaction{
		Id:           id,
		Device:       "0",
		Uid:          mb.Uid,
		PlatformId:   platformID,
		Username:     mb.Username,
		BillNo:       billNo,
		CashType:     cashType,
		BusinessType: modules.TransactionGameClass,
		Amount:       amount.String(),
		BeforeAmount: balance.String(),
		AfterAmount:  afterAmount.String(),
		OperationNo:  operationNo,
		OperatorUid:  "0",
		CreatedAt:    createdAt,
		State:        OrderStateSettled,
		Remark:       remark,
		Tester:       mb.Tester,
		NickName:     mb.NickName,
		Vip:          mb.Vip,
		Phone:        mb.Phone,
	}

	transMap := modules.TransactionMap{
		Id:            genTransMapId(cashType, mb.Uid, billNo, operationNo, platformID, genType),
		BillNo:        billNo,
		TransactionId: trans.Id,
		Uid:           mb.Uid,
		PlatformId:    platformID,
		OperationNo:   operationNo,
		CashType:      cashType,
		CreatedAt:     createdAt / 1000,
	}

	record := b.V{}
	operate := "+"
	if cashType == modules.TransactionAdjustDiv {
		operate = "-"
	}

	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
		if err != nil {
			return err
		}

		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
			fmt.Println("TransactionAdjustSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}

		record["balance"] = b.U(fmt.Sprintf("balance%s%s", operate, amount.Abs().String()))
		uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
		_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionAdjustERR", mb.Uid, billNo, operationNo, platformID, err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")
	return id, nil
}

func TransactionPGSlotBetNSettleExecWithMap(mb modules.Member, billNo, operationNo, platformID string,
	balance, betAmount, winAmount decimal.Decimal, createdAt int64, genType int) error {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	if !checkoutBetAmount(Prefix, mb.Phone, betAmount) {
		return errors.New("bet limit")
	}

	var (
		trans    []modules.MemberTransaction
		transMap []modules.TransactionMap
	)
	betAfterAmount := balance.Sub(betAmount)
	settleAmount := betAmount.Add(winAmount)
	betTransId := helper.GenId()

	curPlatformId := platformID
	if curPlatformId == "" {
		curPlatformId = "0"
	}

	trans = append(trans, modules.MemberTransaction{
		Id:           betTransId,
		Device:       "0",
		Uid:          mb.Uid,
		PlatformId:   platformID,
		Username:     mb.Username,
		BillNo:       billNo,
		CashType:     modules.TransactionBet,
		BusinessType: modules.TransactionGameClass,
		Amount:       betAmount.String(),
		BeforeAmount: balance.String(),
		AfterAmount:  betAfterAmount.String(),
		OperationNo:  operationNo,
		OperatorUid:  "0",
		CreatedAt:    createdAt,
		State:        OrderStateSettled,
		Tester:       mb.Tester,
		NickName:     mb.NickName,
		Vip:          mb.Vip,
		Phone:        mb.Phone,
	})

	transMap = append(transMap, modules.TransactionMap{
		Id:            genTransMapId(modules.TransactionBet, mb.Uid, billNo, "", platformID, genType),
		BillNo:        billNo,
		TransactionId: betTransId,
		Uid:           mb.Uid,
		PlatformId:    curPlatformId,
		CashType:      modules.TransactionBet,
		CreatedAt:     createdAt / 1000,
	})

	if settleAmount.Cmp(decimal.Zero) > 0 {
		settleAfterAmount := betAfterAmount.Add(settleAmount)
		settleTransId := helper.GenId()
		trans = append(trans, modules.MemberTransaction{
			Id:           settleTransId,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionPayout,
			BusinessType: modules.TransactionGameClass,
			Amount:       settleAmount.String(),
			BeforeAmount: betAfterAmount.String(),
			AfterAmount:  settleAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt + 1,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		})

		transMap = append(transMap, modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionPayout, mb.Uid, billNo, "", platformID, genType),
			BillNo:        billNo,
			TransactionId: settleTransId,
			Uid:           mb.Uid,
			PlatformId:    curPlatformId,
			CashType:      modules.TransactionPayout,
			CreatedAt:     createdAt / 1000,
		})
	}

	record := b.V{}
	cmp := winAmount.Cmp(decimal.Zero)
	if cmp != 0 {
		operate := "-"
		if cmp == 1 {
			operate = "+"
		}
		record["balance"] = b.U(fmt.Sprintf("balance%s%s", operate, winAmount.Abs().String()))
	}

	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
		if err != nil {
			return err
		}

		if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
			fmt.Println("TransactionPGSlotBetNSettleSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
			return err
		}

		if len(record) > 0 {
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionPGSlotBetNSettleERR", mb.Uid, billNo, operationNo, platformID, err)
		return err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")
	return nil
}

func TransactionBonusWinExecWithMap(mb modules.Member, billNo, operationNo, platformID string,
	balance, bonusAmount decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	trans := modules.MemberTransaction{}
	transMap := modules.TransactionMap{}
	record := b.V{}
	if bonusAmount.GreaterThan(decimal.Zero) {
		betAfterAmount := balance.Add(bonusAmount)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionBonusWin,
			BusinessType: modules.TransactionGameClass,
			Amount:       bonusAmount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  betAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap = modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionBonusWin, mb.Uid, billNo, operationNo, platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionBonusWin,
			CreatedAt:     createdAt / 1000,
		}

		if platformID == "" {
			transMap.PlatformId = "0"
		}

		record["balance"] = b.U(fmt.Sprintf("balance+%s", bonusAmount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		if len(record) > 0 {
			_, err := b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionBonusWinExecSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			if len(record) > 0 {
				uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
				_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionBonusWinExecERR", mb.Uid, billNo, operationNo, platformID, err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

// TransactionJackPotWinExecWithMap 累积奖金赢奖(PP)
func TransactionJackPotWinExecWithMap(mb modules.Member, billNo, operationNo, platformID string,
	balance, jackPotWin decimal.Decimal, createdAt int64, genType int) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	trans := modules.MemberTransaction{}
	transMap := modules.TransactionMap{}
	record := b.V{}
	if jackPotWin.GreaterThan(decimal.Zero) {
		betAfterAmount := balance.Add(jackPotWin)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionJackPotWin,
			BusinessType: modules.TransactionGameClass,
			Amount:       jackPotWin.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  betAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		transMap = modules.TransactionMap{
			Id:            genTransMapId(modules.TransactionJackPotWin, mb.Uid, billNo, operationNo, platformID, genType),
			BillNo:        billNo,
			TransactionId: trans.Id,
			Uid:           mb.Uid,
			PlatformId:    platformID,
			OperationNo:   operationNo,
			CashType:      modules.TransactionJackPotWin,
			CreatedAt:     createdAt / 1000,
		}

		if platformID == "" {
			transMap.PlatformId = "0"
		}

		record["balance"] = b.U(fmt.Sprintf("balance+%s", jackPotWin.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		if len(record) > 0 {
			_, err = b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				return err
			}

			if _, err = b.Table(tx, "fb_bet_transaction_map").Debug().Insert(&transMap); err != nil {
				fmt.Println("TransactionJackPotWinSaveMapERR", mb.Uid, billNo, operationNo, platformID, err)
				return err
			}

			if len(record) > 0 {
				uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
				_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println("TransactionJackPotWinERR", mb.Uid, billNo, operationNo, platformID, err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

// GalaxsysPromoWinTransactionFindOne 查找促销获胜交易
func GalaxsysPromoWinTransactionFindOne(billNo, operationNo string) (modules.MemberTransaction, error) {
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
	conds = append(conds, b.Eq("cash_type", modules.TransactionPromoDeduct))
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

// GalaxsysTransactionPromoWinExec 执行促销获胜交易
func GalaxsysTransactionPromoWinExec(mb modules.Member,
	billNo, operationNo, platformID string, balance, promoAmount decimal.Decimal, createdAt int64) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	trans := modules.MemberTransaction{}
	record := b.V{}
	if promoAmount.GreaterThan(decimal.Zero) {
		betAfterAmount := balance.Add(promoAmount)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionPromoDeduct,
			BusinessType: modules.TransactionGameClass,
			Amount:       promoAmount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  betAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}
		record["balance"] = b.U(fmt.Sprintf("balance+%s", promoAmount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		if len(record) > 0 {
			_, err := b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				fmt.Println(err)
				return err
			}

			if len(record) > 0 {
				uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
				_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
				if err != nil {
					fmt.Println(err)
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

// 活动赢奖
func UUBonusWinTransactionFindOne(billNo, operationNo string) (modules.MemberTransaction, error) {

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
	conds = append(conds, b.Eq("cash_type", modules.TransactionPromoDeduct))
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

// 活动赢奖
func UUTransactionBonusWinExec(mb modules.Member,
	billNo, operationNo, platformID string, balance, bonusAmount decimal.Decimal, createdAt int64) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	trans := modules.MemberTransaction{}
	record := b.V{}
	if bonusAmount.GreaterThan(decimal.Zero) {
		betAfterAmount := balance.Add(bonusAmount)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionPromoPayout,
			BusinessType: modules.TransactionGameClass,
			Amount:       bonusAmount.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  betAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}
		record["balance"] = b.U(fmt.Sprintf("balance+%s", bonusAmount.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		if len(record) > 0 {
			_, err := b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				fmt.Println(err)
				return err
			}

			if len(record) > 0 {
				uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
				_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
				if err != nil {
					fmt.Println(err)
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}

// 累积奖金赢奖
func UUJackPotWinTransactionFindOne(billNo, operationNo string) (modules.MemberTransaction, error) {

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
	conds = append(conds, b.Eq("cash_type", modules.TransactionJackPotWin))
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

// 累积奖金赢奖
func UUTransactionJackPotWinExec(mb modules.Member,
	billNo, operationNo, platformID string, balance, jackPotWin decimal.Decimal, createdAt int64) (string, error) {

	lockKey := fmt.Sprintf("bet:%s", mb.Username)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return "", errors.New("lock")
	}

	defer lock.Release(Ctx)

	id := helper.GenId()
	trans := modules.MemberTransaction{}
	record := b.V{}
	if jackPotWin.GreaterThan(decimal.Zero) {
		betAfterAmount := balance.Add(jackPotWin)
		trans = modules.MemberTransaction{
			Id:           id,
			Device:       "0",
			Uid:          mb.Uid,
			PlatformId:   platformID,
			Username:     mb.Username,
			BillNo:       billNo,
			CashType:     modules.TransactionJackPotWin,
			BusinessType: modules.TransactionGameClass,
			Amount:       jackPotWin.String(),
			BeforeAmount: balance.String(),
			AfterAmount:  betAfterAmount.String(),
			OperationNo:  operationNo,
			OperatorUid:  "0",
			CreatedAt:    createdAt,
			State:        OrderStateSettled,
			Tester:       mb.Tester,
			NickName:     mb.NickName,
			Vip:          mb.Vip,
			Phone:        mb.Phone,
		}

		record["balance"] = b.U(fmt.Sprintf("balance+%s", jackPotWin.Abs().String()))
	}
	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		if len(record) > 0 {
			_, err := b.Table(tx, "fb_balance_transaction").Debug().Insert(&trans)
			if err != nil {
				fmt.Println(err)
				return err
			}

			if len(record) > 0 {
				uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
				_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
				if err != nil {
					fmt.Println(err)
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
		return id, err
	}

	MemberUpdateCache(mb.Uid, createdAt)
	topic := "balance/" + mb.Uid
	MqttPublish(topic, "balance")

	return id, nil
}
