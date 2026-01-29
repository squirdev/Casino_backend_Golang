package pull

import (
	"errors"
	"fmt"
	"game/modules"

	"github.com/levi380/contrib/helper"

	"game/utils"
	"net/url"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

type pull_pg_t struct {
}

// 拉单
func (that pull_pg_t) PullOrder(args []string) error {

	node := modules.GameNodeB
	if len(args) >= 2 {
		argNode, _ := strconv.Atoi(args[1])
		if argNode == modules.GameNodeB || argNode == modules.GameNodeA {
			node = argNode
		}
	}

	tm := time.Now().In(pgLoc)
	limit := 3000
	switch args[0] {
	case "min": // 每30s，执行例行拉单
		//定时获取过去一分钟的数据
		rowVersion := tm.Add(-10 * time.Minute).UnixMilli()
		for {
			fmt.Println("rowVersion", rowVersion)
			count, newRowVer, err := pgGetTransaction(rowVersion, limit, node)
			if err != nil {
				return err
			}
			if count < limit {
				return errors.New("there is no more data")
			}
			fmt.Println("latestRowVersion = ", newRowVer)
			rowVersion = newRowVer
			time.Sleep(100 * time.Millisecond)
		}
	case "hour": //例行获取前一小时所有注单，校验注单
		startTimeStr := strconv.FormatInt(tm.Add(-2*time.Hour).In(utils.LocUTC).UnixMilli(), 10)
		endTimeStr := strconv.FormatInt(tm.Add(0*time.Hour).In(utils.LocUTC).UnixMilli(), 10)
		for {
			fmt.Println("startTimeStr", startTimeStr)
			count, latestBetEndTime, err := pgGetTransactionByTxTime(startTimeStr, endTimeStr, strconv.Itoa(limit), node)
			if err != nil {
				return err
			}

			if count < limit {
				return errors.New("there is no more data")
			}

			fmt.Println("latestBetEndTime = ", latestBetEndTime)
			startTimeStr = strconv.FormatInt(latestBetEndTime, 10)

			time.Sleep(100 * time.Millisecond)
		}

	case "day": // 例行获取昨天的所有注单，校验注单
		ts := time.Now().UTC()
		// 今天的00:00:00
		stopTime := time.Date(ts.Year(), ts.Month(), ts.Day(), 0, 0, 0, 0, utils.LocUTC)
		// 昨天的00:00:00
		startTime := stopTime.AddDate(0, 0, -1)
		for startTime.Unix() <= stopTime.Unix()-3600 {
			endTime := startTime.Add(1 * time.Hour)
			startTimeStr := strconv.FormatInt(startTime.In(utils.LocUTC).UnixMilli(), 10)
			endTimeStr := strconv.FormatInt(endTime.In(utils.LocUTC).UnixMilli(), 10)
			startTime = endTime
			for {
				fmt.Println("startTimeStr", startTimeStr)
				count, latestBetEndTime, err := pgGetTransactionByTxTime(startTimeStr, endTimeStr, strconv.Itoa(limit), node)
				if err != nil {
					return err
				}

				if count < limit {
					break
				}

				fmt.Println("latestBetEndTime = ", latestBetEndTime)
				startTimeStr = strconv.FormatInt(latestBetEndTime, 10)

				time.Sleep(5 * time.Second)
			}
		}
	case "by_hour": //精确时间补单（到小时）
		if len(args) < 3 {
			return errors.New("args error")
		}

		// 202109010000  时间格式
		startTime, err := time.ParseInLocation("2006010215", args[2], time.UTC)
		if err != nil {
			return errors.New("start time format error")
		}

		stopTime := time.Now()
		if len(args) == 3 {
			// 202109010000  时间格式
			stopTime, err = time.ParseInLocation("2006010215", args[2], time.UTC)
			if err != nil {
				return errors.New("start time format error")
			}
		}

		for startTime.Unix() <= stopTime.Unix()-3600 {
			endTime := startTime.Add(1 * time.Hour)
			startTimeStr := strconv.FormatInt(startTime.In(utils.LocUTC).UnixMilli(), 10)
			endTimeStr := strconv.FormatInt(endTime.In(utils.LocUTC).UnixMilli(), 10)
			startTime = endTime
			for {
				fmt.Println("startTimeStr", startTimeStr)
				count, latestBetEndTime, err := pgGetTransactionByTxTime(startTimeStr, endTimeStr, strconv.Itoa(limit), node)
				if err != nil {
					return err
				}

				if count < limit {
					break
				}

				fmt.Println("latestBetEndTime = ", latestBetEndTime)
				startTimeStr = strconv.FormatInt(latestBetEndTime, 10)

				time.Sleep(5 * time.Second)
			}
		}
	}
	return nil
}

// 抓取特定时间内的投注历史记录
func pgGetTransactionByTxTime(startTime, endTime, count string, node int) (dataLength int, betTime int64, err error) {

	config := utils.GetPlatConfigByNode(node)

	params := url.Values{}
	params.Set("operator_token", config.PG.OperatorToken)
	params.Set("secret_key", config.PG.SecretKey)
	params.Set("count", count)
	params.Set("bet_type", "1")
	params.Set("from_time", startTime)
	params.Set("to_time", endTime)

	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/Bet/v4/GetHistoryForSpecificTimeRange?trace_id=%s", config.PG.DataURL, utils.UUID())
	requestBody := params.Encode()
	statusCode, body, err := utils.HttpPostWithPushLog([]byte(requestBody), "pull", "VerifySession", requestURI, headers)
	fmt.Printf("pgGetTransactionByTxTime.requestURI=%v,body=%v,statusCode=%v,res=%v,err=%v", requestURI, requestBody, statusCode, string(body), err)
	if err != nil {
		return 0, 0, errors.New("system error")
	}

	if statusCode != fasthttp.StatusOK {
		return 0, 0, errors.New("system error")
	}

	rsp := pgTransactions{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		fmt.Println("pgGetTransactionByTxTime.JsonUnmarshal.ERR", err)
		return 0, 0, errors.New("format error")
	}

	if rsp.Error != nil {
		if pgErr, ok := rsp.Error.(pgErrorField); ok {
			fmt.Println("pgGetTransactionByTxTimeError", pgErr.Message)
		}

		return 0, 0, errors.New("system error")
	}

	l := len(rsp.Data)
	if l > 0 {
		betTime = rsp.Data[l-1].BetEndTime
		for _, datum := range rsp.Data {
			pgFetchOrder(datum, node)
		}
	}

	return l, betTime, nil
}

// 抓取最近60天的投注历史记录
func pgGetTransaction(rowVersion int64, limit, node int) (dataLength int, rowVer int64, err error) {

	config := utils.GetPlatConfigByNode(node)
	if limit < 1500 {
		fmt.Println("pgGetTransaction, limit must gt 1500, received", limit)
		return 0, 0, errors.New("system error")
	}

	params := url.Values{}
	params.Set("operator_token", config.PG.OperatorToken)
	params.Set("secret_key", config.PG.SecretKey)
	params.Set("count", strconv.Itoa(limit))
	params.Set("bet_type", "1")
	params.Set("row_version", strconv.FormatInt(rowVersion, 10))

	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/Bet/v4/GetHistory?trace_id=%s", config.PG.DataURL, utils.UUID())
	requestBody := params.Encode()
	statusCode, body, err := utils.HttpPostWithPushLog([]byte(requestBody), "pull", "VerifySession", requestURI, headers)
	fmt.Printf("pgGetTransaction.requestURI=%v,body=%v,statusCode=%v,res=%v,err=%v", requestURI, requestBody, statusCode, string(body), err)
	if err != nil {
		fmt.Println("pgGetTransaction error", err.Error())
		return 0, 0, errors.New("system error")
	}

	if statusCode != fasthttp.StatusOK {
		fmt.Println("pgGetTransaction statusCode != fasthttp.StatusOK", statusCode)
		return 0, 0, errors.New("system error")
	}

	rsp := pgTransactions{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		fmt.Println("pgGetTransaction helper.JsonUnmarshal", err.Error())
		return 0, 0, errors.New("format error")
	}

	if rsp.Error != nil {
		if pgErr, ok := rsp.Error.(pgErrorField); ok {
			fmt.Println("pgGetTransactionError", pgErr.Message)
		}

		return 0, 0, errors.New("system error")
	}

	l := len(rsp.Data)
	if l > 0 {
		rowVer = rsp.Data[l-1].RowVersion
		for _, datum := range rsp.Data {
			pgFetchOrder(datum, node)
		}
	}

	return l, rowVer, nil
}

// 将注单存到数据库
func pgFetchOrder(v pgTransaction, node int) {

	fmt.Printf("pgFetchOrder=%+v\n", v)
	billNo := fmt.Sprintf("%d", v.BetID)
	hashBillNo := utils.Xxhash(billNo, 0)
	lockKey := fmt.Sprintf("pull:%s:%d", "pg", hashBillNo)
	isLocked, _ := utils.MerchantRedis.SetNX(utils.Ctx, lockKey, 1, 5*time.Second).Result()
	if !isLocked {
		fmt.Println("pgFetchOrder.Lock.Failed", billNo, hashBillNo)
		return
	}

	isDispatch, prefix, err := getOrderPrefix(v.PlayerName)
	if err != nil {
		fmt.Println("pgFetchOrder.GetPrefix.ERR", billNo, v.PlayerName, err)
		return
	}

	if isDispatch {
		dataByte, _ := helper.JsonMarshal(v)
		dispatchData := modules.GameRecordDispatch{
			Prefix:   prefix,
			VenueTag: "pg",
			Data:     dataByte,
			Node:     node,
		}
		payload, _ := helper.JsonMarshal(dispatchData)
		utils.ProduceDispatchOrder(prefix, "pg", billNo, payload)
		return
	}

	playerId := utils.ParsePlayerId(v.PlayerName)
	m, err := utils.MemberFindOne(playerId)
	if err != nil || m.State != 0 {
		fmt.Println("pgFetchOrder.MemberFind err", billNo, prefix, playerId, err)
		return
	}
	game, err := utils.CacheGameFindOne("pg", fmt.Sprintf("%v", v.GameID))
	if err != nil {
		fmt.Println("pgFetchOrder.CacheGameFindOne err", billNo, prefix, v.GameID, err)
		return
	}

	parentBetId := fmt.Sprintf("%d", v.ParentBetID)
	betTime := time.UnixMilli(v.BetTime).UTC().UnixMilli()
	betEndTime := time.UnixMilli(v.BetEndTime).UTC().UnixMilli()

	winAmount := decimal.NewFromFloat(v.WinAmount)
	betAmount := decimal.NewFromFloat(v.BetAmount)
	netAmount := winAmount.Sub(betAmount)
	domain, _ := utils.GetLoginDomain(m.Uid)
	gmr := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     hashBillNo,
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: parentBetId,
		Prefix:         prefix,
		PlatformId:     game.PlatformId,
		PlatformName:   game.PlatformName,
		PlayerName:     v.PlayerName,
		Uid:            m.Uid,
		Username:       m.Username,
		ParentUid:      m.ParentUid,
		ParentName:     m.ParentName,
		Phone:          m.Phone,
		GameClass:      game.GameType,
		GameName:       game.EnName,
		GameCode:       strconv.Itoa(v.GameID),
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(),
		NetAmount:      netAmount.String(),
		BetTime:        betTime,
		State:          1,
		Tester:         m.Tester,
		SettleTime:     betEndTime,
		Detail:         "[]",
		CreatedAt:      betTime,
		UpdatedAt:      time.Now().UTC().UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(m.Sid),
		Node:           utils.GetPullOrderGameNode(m.Uid, game.PlatformName, node),
	}

	err = utils.GameRecordProduceLock(utils.MerchantRedis, gmr)
	if err != nil {
		fmt.Printf("record already published.%v\n", gmr.BillNo)
		return
	}
	// 写入到数据库中
	payload, _ := helper.JsonMarshal(gmr)
	_, _ = utils.StreamXAdd(topic, payload)
}
