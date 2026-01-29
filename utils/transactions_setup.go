package utils

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	b "github.com/levi380/contrib/borm"
	"github.com/shopspring/decimal"
	"strconv"
	"strings"
	"time"
)

type TransSetupParam struct {
	BillNo      string
	OperationNo string
	PlatformID  string
	Amount      decimal.Decimal
	Price       decimal.Decimal
	CreatedAt   int64
	GenType     int
	CashType    int
	Remark      string
}

type IdGenDb struct {
	ID    int64  `json:"id" borm:"id"`
	SN    string `json:"sn" borm:"sn"`
	Ty    int    `json:"ty" borm:"ty"`
	Ctime int64  `json:"ctime" borm:"ctime"`
}

// setupCmplSub 组装合规游戏扣款
func setupCmplTransSub(mb modules.Member, wallet modules.MemberWallet, param TransSetupParam) (
	[]modules.TransactionSavePayload, []modules.TransactionMap, modules.DepositDb, decimal.Decimal) {

	var (
		payloads      []modules.TransactionSavePayload
		transMap      []modules.TransactionMap
		dep           modules.DepositDb
		depositAmount decimal.Decimal
	)

	//总钱包投注账变
	totalPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, param.CashType, 0)
	//append
	payloads = appendTransPayload(payloads, totalPayload)
	//投注账变map
	transMap = append(transMap, setupTransMap(mb, param, totalPayload.ID, param.CashType))
	//合规钱包账变开始
	diff := wallet.Balance.Sub(param.Amount)
	if diff.IsNegative() {
		depositAmount = wallet.PriBalance
		//合规钱包余额不足,此时需要隐私钱包余额全部转入合规钱包
		depParams := param
		depParams.Amount = depositAmount
		//隐私钱包转出
		payloads = appendTransPayload(payloads, setupGameTransPayload(wallet, depParams,
			modules.PrivacyWallet, modules.TransactionWalletTransferOut, 0))
		//合规钱包充值
		payloads = appendTransPayload(payloads, setupGameTransPayload(wallet, depParams,
			modules.CompliantWallet, modules.TransactionDeposit, 0))
		//补充充值记录
		depCreatedAt := param.CreatedAt - 2*60*1000
		dep = modules.SetupCompletedDeposit(MerchantRedis, mb, depositAmount, depCreatedAt, param.CreatedAt)
	}

	//合规钱包投注账变
	cmplWallet := wallet
	cmplWallet.Balance = cmplWallet.Balance.Add(depositAmount)
	payloads = appendTransPayload(payloads, setupGameTransPayload(cmplWallet, param, modules.CompliantWallet, param.CashType, 1))

	if param.CashType == modules.TransactionVenueTransferIn {
		//场馆转入特殊处理 todo 待优化
		transferParam := param
		transferParam.BillNo = ""
		transMap = append(transMap, setupTransMap(mb, transferParam, totalPayload.ID, param.CashType))
	}

	return payloads, transMap, dep, depositAmount
}

// setupPriTransSub 组装不合规游戏扣款
func setupPriTransSub(mb modules.Member, wallet modules.MemberWallet, param TransSetupParam) (
	[]modules.TransactionSavePayload, []modules.TransactionMap, modules.WithdrawDb, decimal.Decimal) {

	var (
		payloads       []modules.TransactionSavePayload
		transMap       []modules.TransactionMap
		withdrawData   modules.WithdrawDb
		withdrawAmount decimal.Decimal
	)

	//总钱包投注账变
	totalPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, param.CashType, 0)
	payloads = appendTransPayload(payloads, totalPayload)
	//投注账变map
	transMap = append(transMap, setupTransMap(mb, param, totalPayload.ID, param.CashType))
	//隐私钱包账变开始
	diff := wallet.PriBalance.Sub(param.Amount)
	if diff.IsNegative() {
		withdrawAmount = wallet.Balance
		//合规钱包余额不足,此时需要隐私钱包转入
		withdrawParams := param
		withdrawParams.Amount = withdrawAmount
		//转入隐私钱包
		payloads = appendTransPayload(payloads, setupGameTransPayload(wallet, withdrawParams,
			modules.PrivacyWallet, modules.TransactionWalletTransferIn, 0))
		//合规钱包提现
		payloads = appendTransPayload(payloads, setupGameTransPayload(wallet, withdrawParams,
			modules.CompliantWallet, modules.TransactionWithdraw, 0))
		//补充提现记录
		wca := param.CreatedAt - 10*1000
		withdrawData = modules.SetupCompletedWithdraw(MerchantDB, MerchantRedis, mb, withdrawAmount, wca, param.CreatedAt)
	}

	//隐私钱包投注账变
	betWallet := wallet
	betWallet.PriBalance = betWallet.PriBalance.Add(withdrawAmount)
	payloads = appendTransPayload(payloads, setupGameTransPayload(betWallet, param, modules.PrivacyWallet, param.CashType, 1))

	return payloads, transMap, withdrawData, withdrawAmount
}

// setupCmplTransAdd 组装合规游戏加钱
func setupCmplTransAdd(mb modules.Member, wallet modules.MemberWallet, param TransSetupParam) (
	[]modules.TransactionSavePayload, []modules.TransactionMap) {

	var (
		transMap []modules.TransactionMap
		payloads []modules.TransactionSavePayload
	)

	//总钱包投注账变
	totalPayoutPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, param.CashType, 0)
	cmplPayoutPayload := setupGameTransPayload(wallet, param, modules.CompliantWallet, param.CashType, 0)
	//append
	payloads = appendTransPayload(payloads, totalPayoutPayload, cmplPayoutPayload)
	//投注账变map
	transMap = append(transMap, setupTransMap(mb, param, totalPayoutPayload.ID, param.CashType))

	return payloads, transMap
}

// setupPriTransAdd 组装不合规游戏加钱
func setupPriTransAdd(mb modules.Member, wallet modules.MemberWallet, param TransSetupParam) (
	[]modules.TransactionSavePayload, []modules.TransactionMap) {

	var (
		transMap []modules.TransactionMap
		payloads []modules.TransactionSavePayload
	)

	//总钱包投注账变
	totalPayoutPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, param.CashType, 0)
	payoutPayload := setupGameTransPayload(wallet, param, modules.PrivacyWallet, param.CashType, 0)
	//append
	payloads = appendTransPayload(payloads, totalPayoutPayload, payoutPayload)
	//投注账变map
	transMap = append(transMap, setupTransMap(mb, param, totalPayoutPayload.ID, param.CashType))

	return payloads, transMap
}

// setupCmplBetAndSettle 组装合规游戏投注和结算
func setupCmplBetAndSettle(mb modules.Member, wallet modules.MemberWallet, param TransSetupParam) (
	[]modules.TransactionSavePayload, []modules.TransactionMap, modules.DepositDb, decimal.Decimal) {

	var (
		payloads      []modules.TransactionSavePayload
		transMap      []modules.TransactionMap
		dep           modules.DepositDb
		depositAmount decimal.Decimal
	)

	//总钱包投注账变
	totalBetPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, modules.TransactionBet, 0)
	//append
	payloads = appendTransPayload(payloads, totalBetPayload)
	//投注账变map
	transMap = append(transMap, setupTransMap(mb, param, totalBetPayload.ID, totalBetPayload.CashType))
	//合规钱包账变开始
	diff := wallet.Balance.Sub(param.Amount)
	if diff.IsNegative() {
		depositAmount = wallet.PriBalance
		//合规钱包余额不足,此时需要隐私钱包余额全部转入合规钱包
		depositParams := param
		depositParams.Amount = depositAmount
		//隐私钱包转出
		payloads = appendTransPayload(payloads, setupGameTransPayload(wallet, depositParams,
			modules.PrivacyWallet, modules.TransactionWalletTransferOut, 0))
		//合规钱包充值
		payloads = appendTransPayload(payloads, setupGameTransPayload(wallet, depositParams,
			modules.CompliantWallet, modules.TransactionDeposit, 0))
		//补充充值记录
		depCreatedAt := param.CreatedAt - 2*60*1000
		dep = modules.SetupCompletedDeposit(MerchantRedis, mb, depositAmount, depCreatedAt, param.CreatedAt)
	}

	//合规钱包投注账变
	cmplWallet := wallet
	cmplWallet.Balance = cmplWallet.Balance.Add(depositAmount)
	payloads = appendTransPayload(payloads, setupGameTransPayload(cmplWallet, param, modules.CompliantWallet, modules.TransactionBet, 1))
	if param.Price.Cmp(decimal.Zero) > 0 {
		//总钱包派彩账变
		wallet.TotalBalance = wallet.TotalBalance.Sub(param.Amount)
		totalPayoutPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, modules.TransactionPayout, 1)
		//合规钱包投注账变
		cmplWallet.Balance = cmplWallet.Balance.Sub(param.Amount)
		cmplPayoutPayload := setupGameTransPayload(cmplWallet, param, modules.CompliantWallet, modules.TransactionPayout, 2)
		payloads = appendTransPayload(payloads, totalPayoutPayload, cmplPayoutPayload)
		//派彩账变map
		transMap = append(transMap, setupTransMap(mb, param, totalPayoutPayload.ID, totalPayoutPayload.CashType))
	}

	return payloads, transMap, dep, depositAmount
}

// setupPriBetAndSettle 组装不合规游戏投注和结算
func setupPriBetAndSettle(mb modules.Member, wallet modules.MemberWallet, param TransSetupParam) (
	[]modules.TransactionSavePayload, []modules.TransactionMap, modules.WithdrawDb, decimal.Decimal) {

	var (
		payloads       []modules.TransactionSavePayload
		transMap       []modules.TransactionMap
		withdrawData   modules.WithdrawDb
		withdrawAmount decimal.Decimal
	)

	//总钱包投注账变
	totalBetPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, modules.TransactionBet, 0)
	payloads = appendTransPayload(payloads, totalBetPayload)
	//投注账变map
	transMap = append(transMap, setupTransMap(mb, param, totalBetPayload.ID, totalBetPayload.CashType))
	//隐私钱包账变开始
	diff := wallet.PriBalance.Sub(param.Amount)
	if diff.IsNegative() {
		withdrawAmount = wallet.Balance
		//合规钱包余额不足,此时需要隐私钱包转入
		cmplParams := param
		cmplParams.Amount = withdrawAmount
		//转入隐私钱包
		payloads = appendTransPayload(payloads, setupGameTransPayload(wallet, cmplParams, modules.PrivacyWallet, modules.TransactionWalletTransferIn, 0))
		//合规钱包提现
		payloads = appendTransPayload(payloads, setupGameTransPayload(wallet, cmplParams, modules.CompliantWallet, modules.TransactionWithdraw, 0))
		//补充提现记录
		wca := param.CreatedAt - 10*1000
		withdrawData = modules.SetupCompletedWithdraw(MerchantDB, MerchantRedis, mb, withdrawAmount, wca, param.CreatedAt)
	}

	//合规钱包投注账变
	betWallet := wallet
	betWallet.PriBalance = betWallet.PriBalance.Add(withdrawAmount)
	payloads = appendTransPayload(payloads, setupGameTransPayload(betWallet, param, modules.PrivacyWallet, modules.TransactionBet, 1))
	if param.Price.Cmp(decimal.Zero) > 0 {
		//总钱包派彩账变
		wallet.TotalBalance = wallet.TotalBalance.Sub(param.Amount)
		totalPayoutPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, modules.TransactionPayout, 1)
		//隐私钱包派彩账变
		betWallet.PriBalance = betWallet.PriBalance.Sub(param.Amount)
		priPayoutPayload := setupGameTransPayload(betWallet, param, modules.PrivacyWallet, modules.TransactionPayout, 2)
		payloads = appendTransPayload(payloads, totalPayoutPayload, priPayoutPayload)
		//派彩账变map
		transMap = append(transMap, setupTransMap(mb, param, totalPayoutPayload.ID, totalPayoutPayload.CashType))
	}
	return payloads, transMap, withdrawData, withdrawAmount
}

// setupCmplAdvanceCancel 组装合规游戏提前取消
func setupCmplAdvanceCancel(mb modules.Member, wallet modules.MemberWallet, param TransSetupParam) (
	[]modules.TransactionSavePayload, []modules.TransactionMap) {

	var payloads []modules.TransactionSavePayload

	//总钱包投注账变
	totalBetPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, modules.TransactionBet, 0)
	wallet.TotalBalance = wallet.TotalBalance.Sub(param.Amount)
	totalCancelPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, modules.TransactionBetCancel, 1)
	//append
	payloads = appendTransPayload(payloads, totalBetPayload, totalCancelPayload)
	//投注账变map
	transMap := []modules.TransactionMap{
		setupTransMap(mb, param, totalBetPayload.ID, totalBetPayload.CashType),
		setupTransMap(mb, param, totalCancelPayload.ID, totalCancelPayload.CashType),
	}

	//合规钱包投注账变
	betPayload := setupGameTransPayload(wallet, param, modules.CompliantWallet, modules.TransactionBet, 0)
	wallet.Balance = wallet.Balance.Sub(param.Amount)
	payloads = appendTransPayload(payloads, betPayload, setupGameTransPayload(wallet, param, modules.CompliantWallet, modules.TransactionBetCancel, 1))

	return payloads, transMap
}

// setupPriAdvanceCancel 组装不合规游戏提前取消
func setupPriAdvanceCancel(mb modules.Member, wallet modules.MemberWallet, param TransSetupParam) (
	[]modules.TransactionSavePayload, []modules.TransactionMap) {

	var payloads []modules.TransactionSavePayload

	//总钱包投注账变
	totalBetPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, modules.TransactionBet, 0)
	wallet.TotalBalance = wallet.TotalBalance.Sub(param.Amount)
	totalCancelPayload := setupGameTransPayload(wallet, param, modules.TotalWallet, modules.TransactionBetCancel, 1)
	//append
	payloads = appendTransPayload(payloads, totalBetPayload, totalCancelPayload)
	//投注账变map
	transMap := []modules.TransactionMap{
		setupTransMap(mb, param, totalBetPayload.ID, totalBetPayload.CashType),
		setupTransMap(mb, param, totalCancelPayload.ID, totalCancelPayload.CashType),
	}

	//合规钱包投注账变
	betPayload := setupGameTransPayload(wallet, param, modules.PrivacyWallet, modules.TransactionBet, 0)
	wallet.PriBalance = wallet.PriBalance.Sub(param.Amount)
	payloads = appendTransPayload(payloads, betPayload, setupGameTransPayload(wallet, param, modules.PrivacyWallet, modules.TransactionBetCancel, 1))

	return payloads, transMap
}

// setupGameTransPayload 游戏账变结算组装
func setupGameTransPayload(wallet modules.MemberWallet, param TransSetupParam,
	walletTy, cashType, ctimeFactor int) modules.TransactionSavePayload {

	var (
		before decimal.Decimal
		after  decimal.Decimal
		amount = param.Amount
	)

	//获取结算余额
	switch walletTy {
	case modules.CompliantWallet:
		before = wallet.Balance
	case modules.PrivacyWallet:
		before = wallet.PriBalance
	default:
		before = wallet.TotalBalance
	}

	//计算结算前后金额
	switch cashType {
	case modules.TransactionBet,
		modules.TransactionVenueTransferIn,
		modules.TransactionAdjustDiv,
		modules.TransactionResettleDeduction,
		modules.TransactionCancelPayout,
		modules.TransactionWithdraw,
		modules.TransactionWalletTransferOut:
		after = before.Sub(param.Amount)
	case modules.TransactionBetCancel,
		modules.TransactionCQ9Payoff,
		modules.TransactionBonusWin,
		modules.TransactionJackPotWin,
		modules.TransactionAdjustPlus,
		modules.TransactionResettlePlus,
		modules.TransactionEVOPrize,
		modules.TransactionDeposit,
		modules.TransactionWalletTransferIn,
		modules.TransactionPromoPayout,
		modules.TransactionVenueTransferOut,
		modules.TransactionPromoWin:
		after = before.Add(param.Amount)
	case modules.TransactionSettledBetCancel:
		after = before.Add(param.Amount)
	case modules.TransactionPayout:
		after = before.Add(param.Price)
		amount = param.Price
	default:
		fmt.Println("setupGameTransPayload.UnknownSettleType", param.BillNo, walletTy, cashType)
		return modules.TransactionSavePayload{}
	}

	tab, err := modules.GetTransTabByTy(walletTy)
	if err != nil {
		fmt.Println("setupGameTransPayload.GetTransTabByTy.ERR", param.BillNo, walletTy, walletTy)
		return modules.TransactionSavePayload{}
	}

	id, err := modules.GenId(tab)
	if err != nil {
		fmt.Println("setupGameTransPayload.GenId.ERR", param.BillNo, walletTy, err)
		return modules.TransactionSavePayload{}
	}

	bizType, _ := modules.GenBizTypeByCashType(cashType)
	return modules.TransactionSavePayload{
		//ID:           helper.GenId(),
		ID:           id,
		Amount:       amount,
		BeforeAmount: before,
		AfterAmount:  after,
		SaveAt:       param.CreatedAt + int64(ctimeFactor),
		CashType:     cashType,
		BizType:      bizType,
		Ty:           walletTy,
		BillNo:       param.BillNo,
		PlatformId:   param.PlatformID,
		OperationNo:  param.OperationNo,
		Remark:       param.Remark,
	}
}

// setupTransMap 账变映射表数据组装
func setupTransMap(mb modules.Member, param TransSetupParam, transId string, cashType int) modules.TransactionMap {

	id := genTransMapId(cashType, mb.Uid, param.BillNo, param.OperationNo, param.PlatformID, param.GenType)
	data := modules.TransactionMap{
		Id:            id,
		TransactionId: transId,
		BillNo:        param.BillNo,
		Uid:           mb.Uid,
		PlatformId:    param.PlatformID,
		OperationNo:   param.OperationNo,
		CashType:      cashType,
		CreatedAt:     param.CreatedAt / 1000,
	}

	if param.PlatformID == "" {
		data.PlatformId = "0"
	}

	return data
}

// transSave 账变保存
func transSave(mb modules.Member, transPayload []modules.TransactionSavePayload, transMap []modules.TransactionMap,
	deposit modules.DepositDb, withdraw modules.WithdrawDb, record b.V) error {

	var err error

	err = b.Transaction(MerchantDB, func(tx *sql.Tx) error {
		if err = modules.BatchSaveTransaction(tx, mb, transPayload...); err != nil {
			fmt.Printf("transSave.BatchSaveTransaction.ERR %s %v \n", mb.Uid, err)
			if !strings.HasPrefix(err.Error(), "Error 1062") {
				return err
			}
		}

		if _, err = b.Table(tx, "fb_bet_transaction_map").Insert(&transMap); err != nil {
			fmt.Printf("transSave.SaveMap.ERR %s %s %+v\n", mb.Uid, err.Error(), transMap)
			return err
		}

		if deposit.Id != "" {
			if _, err = b.Table(tx, "fb_deposits").Insert(&deposit); err != nil {
				fmt.Printf("transSave.SaveDeposit.ERR %s %s %+v\n", mb.Uid, err.Error(), deposit)
				return err
			}
		}

		if withdraw.Id != "" {
			if _, err = b.Table(tx, "fb_withdraws").Insert(&withdraw); err != nil {
				fmt.Printf("transSave.SaveWithdraw.ERR %s %s %+v\n", mb.Uid, err.Error(), withdraw)
				return err
			}
		}

		if len(record) > 0 {
			uid, _ := strconv.ParseUint(mb.Uid, 10, 64)
			_, err = b.Table(tx, "fb_members_balance").Debug().Where(b.Eq("uid", uid)).Update(record)
			if err != nil {
				fmt.Printf("transSave.UpdateBalance.ERR %s %s %+v\n", mb.Uid, err.Error(), record)
				return err
			}
		}

		//err = saveIds(tx, transPayload)
		//if err != nil {
		//	fmt.Println(err)
		//}

		return nil
	})

	return err
}

func appendTransPayload(totalPayload []modules.TransactionSavePayload,
	payloads ...modules.TransactionSavePayload) []modules.TransactionSavePayload {

	if len(payloads) == 0 {
		return totalPayload
	}

	for _, payload := range payloads {
		if payload.ID == "" {
			continue
		}
		totalPayload = append(totalPayload, payload)
	}

	return totalPayload
}

func saveIds(tx *sql.Tx, payloads []modules.TransactionSavePayload) error {

	var saveDatas []IdGenDb

	if len(payloads) == 0 {
		return nil
	}

	if tx == nil {
		return errors.New("save ids err=tx is nil")
	}

	for _, payload := range payloads {

		if payload.ID == "" {
			continue
		}

		tag, err := modules.GetTransTabByTy(payload.Ty)
		if err != nil {
			fmt.Println("saveIds.Ty.ERR", err)
			continue
		}

		id, err := modules.GenId(tag)
		if err != nil {
			fmt.Println("saveIds.GenBizId.ERR", err)
			continue
		}

		saveDatas = append(saveDatas, IdGenDb{
			SN:    id,
			Ty:    payload.Ty,
			Ctime: time.Now().UnixMilli(),
		})
	}

	if len(saveDatas) == 0 {
		return nil
	}

	_, err := b.Table(tx, "fb_idgen").Debug().Insert(&saveDatas)
	if err != nil {
		fmt.Printf("saveIds.SaveERR %s %+v\n", err.Error(), saveDatas)
		return err
	}

	return nil
}
