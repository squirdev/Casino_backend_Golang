package utils

import (
	"errors"
	"fmt"
	"game/modules"
	b "github.com/levi380/contrib/borm"
	"github.com/shopspring/decimal"
	"time"
)

type TransactionArg struct {
	BillNo      string
	OperationNo string
	Remark      string
	PlatformID  string
	Amount      decimal.Decimal
	CreatedAt   int64
	GenType     int
	IsCmpl      bool
	Provider    string
	CashType    int
}

type TransactionBetAndPayoutArg struct {
	BillNo      string
	OperationNo string
	Remark      string
	PlatformID  string
	BetAmount   decimal.Decimal
	PriceAmount decimal.Decimal
	CreatedAt   int64
	GenType     int
	IsCmpl      bool
	Provider    string
	CashType    int
}

type BatchTransArg struct {
	GenType    int
	Provider   string
	Remark     string
	CreatedAt  int64
	CashType   int
	CmplAmount decimal.Decimal
	PriAmount  decimal.Decimal
	Bets       []BatchOrder
}

type BatchOrder struct {
	PlatformID  string
	BillNo      string
	OperationNo string
	Amount      decimal.Decimal
	IsCmpl      bool
}

// TransactionSub 余额扣减 投注、派彩取消
func TransactionSub(mb modules.Member, arg TransactionArg) (string, error) {

	var (
		transId      string
		diff         decimal.Decimal
		deposit      modules.DepositDb
		withdraw     modules.WithdrawDb
		transMap     []modules.TransactionMap
		transPayload []modules.TransactionSavePayload
	)

	lockPrefixMap := map[int]string{
		modules.TransactionBet:               "bet",
		modules.TransactionVenueTransferIn:   "bet",
		modules.TransactionAdjustDiv:         "bet",
		modules.TransactionResettleDeduction: "bet",      //重新结算-
		modules.TransactionSettledBetCancel:  "bet",      //结算取消
		modules.TransactionCancelPayout:      "unsettle", //取消派彩
	}

	lockPrefix, ok := lockPrefixMap[arg.CashType]
	if !ok {
		return transId, fmt.Errorf("TransactionSub.CashType.ERR %d", arg.CashType)
	}

	lockKey := fmt.Sprintf("%s:%s", lockPrefix, mb.Uid)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		if arg.PlatformID == modules.EVO {
			time.Sleep(2 * time.Second)
		} else {
			return transId, errors.New("lock")
		}
	}

	defer lock.Release(Ctx)

	if arg.CashType == modules.TransactionBet && !checkoutBetAmount(Prefix, mb.Phone, arg.Amount) {
		return transId, errors.New("bet limit")
	}

	wallet, err := modules.MemberWalletGet(MerchantDB, mb.Uid, false)
	if err != nil {
		return transId, err
	}

	record := b.V{}
	params := TransSetupParam{
		BillNo:      arg.BillNo,
		OperationNo: arg.OperationNo,
		PlatformID:  arg.PlatformID,
		Amount:      arg.Amount,
		CreatedAt:   arg.CreatedAt,
		GenType:     arg.GenType,
		CashType:    arg.CashType,
		Remark:      arg.Remark,
	}

	if arg.IsCmpl {
		transPayload, transMap, deposit, diff = setupCmplTransSub(mb, wallet, params)
		record["balance"] = b.U(fmt.Sprintf("balance+%s-%s", diff.String(), arg.Amount.String()))
		record["pri_balance"] = b.U(fmt.Sprintf("pri_balance-%s", diff.String()))
	} else {
		transPayload, transMap, withdraw, diff = setupPriTransSub(mb, wallet, params)
		record["balance"] = b.U(fmt.Sprintf("balance-%s", diff.String()))
		record["pri_balance"] = b.U(fmt.Sprintf("pri_balance+%s-%s", diff.String(), arg.Amount.String()))
	}

	//执行save
	err = transSave(mb, transPayload, transMap, deposit, withdraw, record)
	if err != nil {
		fmt.Println("TransactionSub.ERR", arg.Provider, arg.BillNo, err)
		return transId, err
	}

	if len(transPayload) > 0 {
		transId = transPayload[0].ID
	}

	//MemberUpdateCache(mb.Uid, param.CreatedAt)
	//topic := "balance/" + mb.Uid
	//MqttPublish(topic, "balance")

	return transId, nil
}

// TransactionAdd 余额增加 派彩，投注取消、厂商活动彩金,免费旋转
func TransactionAdd(mb modules.Member, arg TransactionArg) (string, error) {

	var (
		transId      string
		transMap     []modules.TransactionMap
		transPayload []modules.TransactionSavePayload
	)

	lockPrefixMap := map[int]string{
		modules.TransactionPayout:           "settle",
		modules.TransactionBetCancel:        "bet",
		modules.TransactionCQ9Payoff:        "bet", //cq9活动彩金
		modules.TransactionBonusWin:         "bet", //免费旋转
		modules.TransactionJackPotWin:       "bet", //累积奖金赢奖(PP)
		modules.TransactionAdjustPlus:       "bet",
		modules.TransactionVenueTransferOut: "bet",
		modules.TransactionResettlePlus:     "bet",       //重新结算+
		modules.TransactionSettledBetCancel: "bet",       //结算取消
		modules.TransactionEVOPrize:         "evo:prize", //evo活动彩金
		modules.TransactionPromoPayout:      "bet",
		modules.TransactionPromoWin:         "bet",
	}

	lockPrefix, ok := lockPrefixMap[arg.CashType]
	if !ok {
		return transId, fmt.Errorf("TransactionAdd.CashType.ERR %d", arg.CashType)
	}

	lockKey := fmt.Sprintf("%s:%s", lockPrefix, mb.Uid)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		if arg.PlatformID == modules.EVO {
			time.Sleep(2 * time.Second)
		} else {
			return transId, errors.New("lock")
		}
	}

	defer lock.Release(Ctx)

	if !arg.Amount.GreaterThan(decimal.Zero) {
		return transId, nil
	}

	wallet, err := modules.MemberWalletGet(MerchantDB, mb.Uid, false)
	if err != nil {
		return transId, err
	}

	record := b.V{}
	params := TransSetupParam{
		BillNo:      arg.BillNo,
		OperationNo: arg.OperationNo,
		PlatformID:  arg.PlatformID,
		Amount:      arg.Amount,
		Price:       arg.Amount,
		CreatedAt:   arg.CreatedAt,
		GenType:     arg.GenType,
		CashType:    arg.CashType,
		Remark:      arg.Remark,
	}

	if arg.IsCmpl {
		transPayload, transMap = setupCmplTransAdd(mb, wallet, params)
		record["balance"] = b.U(fmt.Sprintf("balance+%s", arg.Amount.String()))
	} else {
		transPayload, transMap = setupPriTransAdd(mb, wallet, params)
		record["pri_balance"] = b.U(fmt.Sprintf("pri_balance+%s", arg.Amount.String()))
	}

	//执行save
	err = transSave(mb, transPayload, transMap, modules.DepositDb{}, modules.WithdrawDb{}, record)
	if err != nil {
		fmt.Println("TransactionAdd.ERR", arg.Provider, arg.BillNo, err)
		return transId, err
	}

	if len(transPayload) > 0 {
		transId = transPayload[0].ID
	}

	//MemberUpdateCache(mb.Uid, param.CreatedAt)
	//topic := "balance/" + mb.Uid
	//MqttPublish(topic, "balance")

	return transId, nil
}

// TransactionBetAndPayout 投注和派彩一起
func TransactionBetAndPayout(mb modules.Member, arg TransactionBetAndPayoutArg) error {

	var (
		diff         decimal.Decimal
		deposit      modules.DepositDb
		withdraw     modules.WithdrawDb
		transMap     []modules.TransactionMap
		transPayload []modules.TransactionSavePayload
	)

	lockKey := fmt.Sprintf("bet:%s", mb.Uid)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	if !checkoutBetAmount(Prefix, mb.Phone, arg.BetAmount) {
		return errors.New("bet limit")
	}

	wallet, err := modules.MemberWalletGet(MerchantDB, mb.Uid, false)
	if err != nil {
		return err
	}

	record := b.V{}
	winAmount := arg.PriceAmount.Sub(arg.BetAmount)
	params := TransSetupParam{
		BillNo:      arg.BillNo,
		OperationNo: arg.OperationNo,
		PlatformID:  arg.PlatformID,
		Amount:      arg.BetAmount,
		Price:       arg.PriceAmount,
		CreatedAt:   arg.CreatedAt,
		GenType:     arg.GenType,
		Remark:      arg.Remark,
	}

	if arg.IsCmpl {
		transPayload, transMap, deposit, diff = setupCmplBetAndSettle(mb, wallet, params)
		record["balance"] = b.U(fmt.Sprintf("balance+%s+%s", diff.String(), winAmount.String()))
		record["pri_balance"] = b.U(fmt.Sprintf("pri_balance-%s", diff.String()))
	} else {
		transPayload, transMap, withdraw, diff = setupPriBetAndSettle(mb, wallet, params)
		record["balance"] = b.U(fmt.Sprintf("balance-%s", diff.String()))
		record["pri_balance"] = b.U(fmt.Sprintf("pri_balance+%s+%s", diff.String(), winAmount.String()))
	}

	//执行save
	err = transSave(mb, transPayload, transMap, deposit, withdraw, record)
	if err != nil {
		fmt.Println("TransactionSlotBetNSettleExec.ERR", arg.Provider, arg.BillNo, err)
		return err
	}

	//MemberUpdateCache(mb.Uid, createdAt)
	//topic := "balance/" + mb.Uid
	//MqttPublish(topic, "balance")
	return nil
}

// TransactionAdvanceCancel 提前取消
func TransactionAdvanceCancel(mb modules.Member, arg TransactionArg) error {

	var (
		transMap     []modules.TransactionMap
		transPayload []modules.TransactionSavePayload
	)

	lockKey := fmt.Sprintf("bet:%s", mb.Uid)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	if !arg.Amount.GreaterThan(decimal.Zero) {
		return nil
	}

	wallet, err := modules.MemberWalletGet(MerchantDB, mb.Uid, false)
	if err != nil {
		return err
	}

	params := TransSetupParam{
		BillNo:      arg.BillNo,
		OperationNo: arg.OperationNo,
		PlatformID:  arg.PlatformID,
		Price:       arg.Amount,
		CreatedAt:   arg.CreatedAt,
		GenType:     arg.GenType,
		Remark:      arg.Remark,
	}

	if arg.IsCmpl {
		transPayload, transMap = setupCmplAdvanceCancel(mb, wallet, params)
	} else {
		transPayload, transMap = setupPriAdvanceCancel(mb, wallet, params)
	}

	//执行save
	err = transSave(mb, transPayload, transMap, modules.DepositDb{}, modules.WithdrawDb{}, b.V{})
	if err != nil {
		fmt.Println("TransactionAdvanceCancel.ERR", arg.Provider, arg.BillNo, err)
		return err
	}

	//MemberUpdateCache(mb.Uid, param.CreatedAt)
	//topic := "balance/" + mb.Uid
	//MqttPublish(topic, "balance")

	return nil
}

// TransactionBatchAdd 余额批量增加
func TransactionBatchAdd(mb modules.Member, arg BatchTransArg) error {

	var (
		betIds       []string
		transMap     []modules.TransactionMap
		transPayload []modules.TransactionSavePayload
	)

	lockPrefixMap := map[int]string{
		modules.TransactionPayout: "bet",
	}

	lockPrefix, ok := lockPrefixMap[arg.CashType]
	if !ok {
		return fmt.Errorf("TransactionBatchAdd.CashType.ERR %d", arg.CashType)
	}

	lockKey := fmt.Sprintf("%s:%s", lockPrefix, mb.Uid)
	lock, err := Locker.Obtain(Ctx, lockKey, 15*time.Second, nil)
	if err != nil {
		return errors.New("lock")
	}

	defer lock.Release(Ctx)

	if len(arg.Bets) == 0 {
		return nil
	}

	if !arg.CmplAmount.GreaterThan(decimal.Zero) && !arg.PriAmount.GreaterThan(decimal.Zero) {
		return nil
	}

	wallet, err := modules.MemberWalletGet(MerchantDB, mb.Uid, false)
	if err != nil {
		return err
	}

	for _, v := range arg.Bets {

		var (
			curTransMap     []modules.TransactionMap
			curTotalPayload []modules.TransactionSavePayload
		)

		if v.Amount.IsZero() {
			continue
		}

		params := TransSetupParam{
			BillNo:      v.BillNo,
			OperationNo: v.OperationNo,
			PlatformID:  v.PlatformID,
			Price:       v.Amount,
			CreatedAt:   arg.CreatedAt,
			GenType:     arg.GenType,
			CashType:    arg.CashType,
			Remark:      arg.Remark,
		}

		if v.IsCmpl {
			curTotalPayload, curTransMap = setupCmplTransAdd(mb, wallet, params)
			wallet.Balance = wallet.Balance.Add(v.Amount)
		} else {
			curTotalPayload, curTransMap = setupPriTransAdd(mb, wallet, params)
			wallet.PriBalance = wallet.PriBalance.Add(v.Amount)
		}

		wallet.TotalBalance = wallet.TotalBalance.Add(v.Amount)
		betIds = append(betIds, v.BillNo)
		transPayload = append(transPayload, curTotalPayload...)
		transMap = append(transMap, curTransMap...)
	}

	if len(betIds) == 0 {
		return nil
	}

	record := b.V{}
	if !arg.CmplAmount.IsZero() {
		record["balance"] = b.U(fmt.Sprintf("balance+%s", arg.CmplAmount.String()))
	}

	if !arg.PriAmount.IsZero() {
		record["pri_balance"] = b.U(fmt.Sprintf("pri_balance+%s", arg.PriAmount.String()))
	}

	//执行save
	err = transSave(mb, transPayload, transMap, modules.DepositDb{}, modules.WithdrawDb{}, record)
	if err != nil {
		fmt.Printf("TransactionBatchAdd.ERR %s %+v %s \n", arg.Provider, betIds, err)
		return err
	}

	//MemberUpdateCache(mb.Uid, param.CreatedAt)
	//topic := "balance/" + mb.Uid
	//MqttPublish(topic, "balance")

	return nil
}

// TransactionSettleCancel 结合现在逻辑可能存在余额增和余额扣减
func TransactionSettleCancel(mb modules.Member, arg TransactionArg) error {

	var err error

	if arg.Amount.IsZero() {
		return nil
	}

	if arg.Amount.IsNegative() {
		arg.Amount = arg.Amount.Neg()
		_, err = TransactionSub(mb, arg)
	} else {
		_, err = TransactionAdd(mb, arg)
	}

	return err
}
