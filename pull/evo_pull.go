package pull

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"strconv"
	"time"

	"github.com/levi380/contrib/helper"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

type pull_evo_t struct{}

// 拉单
func (that pull_evo_t) PullOrder(args []string) error {

	node := modules.GameNodeB
	if len(args) >= 2 {
		argNode, _ := strconv.Atoi(args[1])
		if argNode == modules.GameNodeB || argNode == modules.GameNodeA {
			node = argNode
		}
	}

	tm := time.Now().In(utils.LocUTC)
	switch args[0] {
	case "min", "min_row": // 每60s，执行例行拉单
		flag := "asia"
		if args[0] == "min_row" {
			flag = "row"
		}
		startTime := tm.Add(-5 * time.Minute).In(utils.LocUTC).Format(utils.EVOTimeFormat)
		endTime := tm.Add(0 * time.Minute).In(utils.LocUTC).Format(utils.EVOTimeFormat)
		return evoGameHistoryCasino(startTime, endTime, flag, node)
	case "hour", "hour_row": //例行获取前一小时所有注单，校验注单
		flag := "asia"
		if args[0] == "hour_row" {
			flag = "row"
		}
		oneDayAgo := tm.Add(-time.Hour)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), oneDayAgo.Hour(), 0, 0, 0, utils.LocUTC)
		// 5分钟拉取一次
		for i := 0; i < 12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			_ = evoGameHistoryCasino(startTime.Format(utils.EVOTimeFormat), endTime.Format(utils.EVOTimeFormat), flag, node)
			time.Sleep(3 * time.Second)
			startTime = endTime
		}
		return nil
	case "day", "day_row": // 例行获取昨天的所有注单，校验注单
		flag := "asia"
		if args[0] == "day_row" {
			flag = "row"
		}
		oneDayAgo := tm.AddDate(0, 0, -1)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), 0, 0, 0, 0, utils.LocUTC)
		for i := 0; i < 24*12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			_ = evoGameHistoryCasino(startTime.Format(utils.EVOTimeFormat), endTime.Format(utils.EVOTimeFormat), flag, node)
			time.Sleep(3 * time.Second)
			startTime = endTime
		}
		return nil
	case "by_hour", "by_hour_row": //精确时间补单（到小时UTC时区时间）如 2023112010
		if len(args) != 3 {
			return errors.New("parameter error")
		}

		date, err := time.Parse("2006010215", args[2])
		if err != nil {
			fmt.Println("日期解析错误:", err)
			return err
		}

		flag := "asia"
		if args[0] == "by_hour_row" {
			flag = "row"
		}
		// 5分钟拉取一次
		startTime := time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), 0, 0, 0, utils.LocUTC)
		for i := 0; i < 12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			_ = evoGameHistoryCasino(startTime.Format(utils.EVOTimeFormat), endTime.Format(utils.EVOTimeFormat), flag, node)
			time.Sleep(3 * time.Second)
			startTime = endTime
		}
		return nil
	case "by_day", "by_day_row": //精确时间补单（某一天UTC时区时间） 如 20231120
		if len(args) != 3 {
			return errors.New("parameter error")
		}

		date, err := time.Parse("20060102", args[2])
		if err != nil {
			fmt.Println("日期解析错误:", err)
			return err
		}

		flag := "asia"
		if args[0] == "by_day_row" {
			flag = "row"
		}
		oneDayAgo := date.AddDate(0, 0, 0)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), 0, 0, 0, 0, utils.LocUTC)
		for i := 0; i < 24*12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			_ = evoGameHistoryCasino(startTime.Format(utils.EVOTimeFormat), endTime.Format(utils.EVOTimeFormat), flag, node)
			time.Sleep(3 * time.Second)
			startTime = endTime
		}
		return nil
	}

	return nil
}

func evoGameHistoryCasino(startTime, endTime, flag string, node int) error {

	config := utils.GetPlatConfigByNode(node)
	// 真人
	casinoKey := config.EVO.CasinoKey
	gameHistoryApiToken := config.EVO.GameHistoryApiToken
	apiPull := config.EVO.APIPull

	credentials := fmt.Sprintf("%s:%s", casinoKey, gameHistoryApiToken)
	headers := map[string]string{
		"Content-Type":  "application/x-www-form-urlencoded",
		"Authorization": fmt.Sprintf("Basic %s", base64.StdEncoding.EncodeToString([]byte(credentials))),
	}
	requestURI := fmt.Sprintf("%s/api/gamehistory/v1/casino/games/stream?startDate=%s&endDate=%s", apiPull, startTime, endTime)
	statusCode, body, err := utils.HttpGetHeaderWithPushLog("pull", "EVO", requestURI, headers)
	fmt.Println("evoGameHistoryCasino.requestURI", requestURI)
	fmt.Println("evoGameHistoryCasino.headers", headers)
	fmt.Println("evoGameHistoryCasino.statusCode", statusCode)
	fmt.Println("evoGameHistoryCasino.response", string(body))
	if err != nil {
		fmt.Println("evoGameHistoryCasino.Req.ERR", err)
		return err
	}

	if statusCode != fasthttp.StatusOK {
		return fmt.Errorf("statusCode error : %d", statusCode)
	}

	lines := bytes.Split(body, []byte("\n"))
	for _, line := range lines {
		if len(line) <= 0 {
			break
		}

		rsp := evoGameJsonData{}
		err = helper.JsonUnmarshal(line, &rsp)
		if err != nil {
			fmt.Println("evoGameHistoryCasino.JsonUnmarshal.ERR", err)
			return err
		}

		evoGameRecord(rsp, node)
	}

	return nil
}

func evoGameRecord(gms evoGameJsonData, node int) {

	var (
		betTime    int64
		settleTime int64
		state      int
		err        error
	)

	betParse, err := time.Parse(time.RFC3339Nano, gms.StartedAt)
	if err != nil {
		fmt.Println("evoGameRecord.StartedAt.Parse.ERR", err)
	}

	betTime = betParse.In(utils.LocUTC).UnixMilli()
	if gms.SettledAt != "" {
		settleTimeParse, err := time.Parse(time.RFC3339Nano, gms.SettledAt)
		if err != nil {
			fmt.Println("evoGameRecord.SettledAt.Parse.ERR", err)
		}
		settleTime = settleTimeParse.In(utils.LocUTC).UnixMilli()
	}

	if gms.Status == "Resolved" {
		state = 1
	} else if gms.Status == "Cancelled" {
		state = 2
	}

	switch gms.GameProvider {
	case "evolution":
		gms.GameProvider = "evo"
	case "btg", "netent", "nlc":
	case "redtiger":
		if gms.GameSubProvider == "maxwin" {
			gms.GameProvider = "maxwin"
		}
	default:
		fmt.Println("evoGameRecord.Provider.ERR", gms.GameProvider, gms.GameSubProvider)
		return
	}

	fmt.Println("evo.GameProvider", gms.Table.ID, gms.GameProvider, gms.GameSubProvider)
	for _, v := range gms.Participants { // 同局

		isDispatch, prefix, err := getOrderPrefix(v.PlayerId)
		if err != nil {
			fmt.Println("evoGameRecord.GetPrefix.ERR", v.SessionId, v.PlayerId, err)
			continue
		}

		if isDispatch {

			v.DispatchBetTime = betTime
			v.DispatchSettleTime = settleTime
			v.DispatchState = state
			v.DispatchGameCode = gms.Table.ID
			v.DispatchGameName = gms.Table.Name
			v.DispatchRoundId = gms.Id
			v.DispatchGameProvider = gms.GameProvider

			dataByte, _ := helper.JsonMarshal(v)
			dispatchData := modules.GameRecordDispatch{
				Prefix:        prefix,
				VenueTag:      "evo",
				OrderVenueTag: gms.GameProvider,
				Data:          dataByte,
				Node:          node,
			}
			payload, _ := helper.JsonMarshal(dispatchData)
			utils.ProduceDispatchOrder(prefix, "evo", v.SessionId, payload)
			continue
		}

		playerId := utils.ParsePlayerId(v.PlayerId)
		m, err := utils.MemberFindOne(playerId)
		if err != nil {
			fmt.Println("evoGameRecord.MemberFindOne err", err, prefix, playerId)
			continue
		}

		game, err := utils.CacheGameFindOne("evo", gms.Table.ID)
		if err != nil {
			fmt.Println("evoGameRecord.CacheGameFindOne.ERR", gms.Table.ID, err)
			return
		}

		// 加注存在注单号不同和注单号一致的情况，组合注单记录入库
		idToTotalStake := make(map[string]float64)
		idToTotalPayout := make(map[string]float64)
		idToTotalBetCode := make(map[string][]string)
		for _, bet := range v.Bets {
			idToTotalStake[bet.TransactionId] += bet.Stake
			idToTotalPayout[bet.TransactionId] += bet.Payout
			idToTotalBetCode[bet.TransactionId] = append(idToTotalBetCode[bet.TransactionId], bet.Code)
		}
		var summary []Summary
		for id, totalStake := range idToTotalStake {
			summary = append(summary, Summary{TransactionId: id, Stake: totalStake, Payout: idToTotalPayout[id], BetCode: idToTotalBetCode[id]})
		}
		domain, _ := utils.GetLoginDomain(m.Uid)

		for _, b := range summary { // 加注

			hashBillNo := utils.Xxhash(b.TransactionId, 0)
			lockKey := fmt.Sprintf("pull:%s:%d", "evo", hashBillNo)
			isLocked, _ := utils.MerchantRedis.SetNX(utils.Ctx, lockKey, 1, 5*time.Second).Result()
			if !isLocked {
				fmt.Printf("evo.fetchOrder.Lock.Failed %d \n", hashBillNo)
				continue
			}

			betAmount := decimal.NewFromFloat(b.Stake)
			gmr := modules.GameRecord{
				Id:             helper.GenId(),
				BillNoHash:     hashBillNo,
				BillNo:         b.TransactionId,
				PlatformBillNo: b.TransactionId,
				Prefix:         prefix,
				PlatformId:     game.PlatformId,
				PlatformName:   game.PlatformName,
				PlayerName:     v.PlayerId,
				Uid:            m.Uid,
				Username:       m.Username,
				Phone:          m.Phone,
				ParentUid:      m.ParentUid,
				ParentName:     m.ParentName,
				GameClass:      game.GameType,
				GameName:       gms.Table.Name,
				GameCode:       gms.Table.ID,
				RoundId:        gms.Id,
				BetAmount:      betAmount.String(),
				ValidBetAmount: betAmount.String(),
				NetAmount:      "0",
				BetTime:        betTime,
				State:          state,
				Tester:         m.Tester,
				SettleTime:     settleTime,
				Detail:         GetEvoBetAreaName(b.BetCode),
				CreatedAt:      betTime,
				UpdatedAt:      betTime,
				Domain:         domain,
				ShopId:         uint64(m.Sid),
				Node:           utils.GetPullOrderGameNode(m.Uid, game.PlatformName, node),
			}

			//已结算
			if state == 1 {
				//场馆派彩金额
				payOutAmount := decimal.NewFromFloat(b.Payout)
				//场馆输赢金额
				netAmount := payOutAmount.Sub(betAmount)
				gmr.ValidBetAmount = betAmount.String()
				gmr.NetAmount = netAmount.String()
				// 默认有效投注金额 = 投注金额
				if gms.GameProvider == "evolution" { // 真人
					// 实际有效金额为输赢绝对值和投注金额较小的值
					//if betAmount.GreaterThan(netAmount.Abs()) {
					//gmr.ValidBetAmount = netAmount.Abs().String()
					//}
				}

				payload, _ := helper.JsonMarshal(gmr)
				_, _ = utils.StreamXAdd(topic, payload)
			}
		}
	}
}
