package pull

import (
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"strconv"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/valyala/fasthttp"
)

var (
	cq9Loc = time.FixedZone("GMT", -4*3600)
)

type pull_cq9_t struct {
}

// 拉单
func (that pull_cq9_t) PullOrder(args []string) error {

	node := modules.GameNodeB
	if len(args) >= 2 {
		argNode, _ := strconv.Atoi(args[1])
		if argNode == modules.GameNodeB || argNode == modules.GameNodeA {
			node = argNode
		}
	}

	tm := time.Now().In(cq9Loc)
	switch args[0] {
	case "min": // 每120s，执行例行拉单
		startTime := tm.Add(-5 * time.Minute).In(cq9Loc)
		endTime := tm.Add(1 * time.Minute).In(cq9Loc)
		// 不同币种单独拉取
		err := cq9GetTransactionByTxTime(startTime.Format(time.RFC3339), endTime.Format(time.RFC3339), node)
		if err != nil {
			fmt.Println("cq9拉单", err)
		}
	case "hour": //例行获取前一小时所有注单，校验注单
		oneDayAgo := tm.Add(-time.Hour)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), oneDayAgo.Hour(), 0, 0, 0, cq9Loc)
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		for i := 0; i < 12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err := cq9GetTransactionByTxTime(startTime.Format(time.RFC3339), endTime.Format(time.RFC3339), node)
			if err != nil {
				fmt.Println("cq9拉单", err)
			}

			startTime = endTime
		}

	case "day": // 例行获取昨天的所有注单，校验注单
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		oneDayAgo := tm.AddDate(0, 0, -1)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), 0, 0, 0, 0, cq9Loc)
		for i := 0; i < 24*12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err := cq9GetTransactionByTxTime(startTime.Format(time.RFC3339), endTime.Format(time.RFC3339), node)
			if err != nil {
				fmt.Println("cq9拉单", err)
			}

			startTime = endTime
		}
	case "by_day": // 例行获取昨天的所有注单，校验注单
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		if len(args) != 3 {
			return errors.New("parameter error")
		}

		date, err := time.Parse("20060102", args[2])
		if err != nil {
			fmt.Println("日期解析错误:", err)
			return err
		}

		startTime := time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), 0, 0, 0, cq9Loc)
		for i := 0; i < 24*12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err := cq9GetTransactionByTxTime(startTime.Format(time.RFC3339), endTime.Format(time.RFC3339), node)
			if err != nil {
				fmt.Println("cq9拉单", err)
			}

			startTime = endTime
		}
	case "by_hour": //精确时间补单（到小时）
		if len(args) != 3 {
			return errors.New("parameter error")
		}

		date, err := time.Parse("2006010215", args[2])
		if err != nil {
			fmt.Println("日期解析错误:", err)
			return err
		}

		startTime := time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), 0, 0, 0, cq9Loc)
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		for i := 0; i < 12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err = cq9GetTransactionByTxTime(startTime.Format(time.RFC3339), endTime.Format(time.RFC3339), node)
			if err != nil {
				fmt.Println("cq9拉单", err)
			}

			startTime = endTime
		}
	}
	return nil
}

// 抓取特定时间内的投注历史记录
func cq9GetTransactionByTxTime(startTime, endTime string, node int) error {

	config := utils.GetPlatConfigByNode(node)
	page := 0
	for {
		page += 1
		requestURI := fmt.Sprintf("%s/gameboy/order/view?starttime=%s&endtime=%s&page=%d", config.CQ9.API, startTime, endTime, page)
		headers := map[string]string{
			"Content-Type":  "application/x-www-form-urlencoded",
			"Authorization": config.CQ9.APIToken,
		}
		statusCode, body, err := utils.HttpGetHeaderWithPushLog("CQ9 Pull", "CQ9", requestURI, headers)
		fmt.Println("cq9Pull.REQ", requestURI)
		if err != nil {
			fmt.Println("cq9Pull.ERR", err)
			return err
		}

		fmt.Println("cq9Pull.Res", string(body))
		if statusCode != fasthttp.StatusOK {
			fmt.Println("cq9Pull", errors.New("statusCode"))
			return errors.New("statusCode")
		}

		rsp := Cq9OrderPullRsp{}
		err = helper.JsonUnmarshal(body, &rsp)
		if err != nil {
			fmt.Println("cq9PullRes.JsonUnmarshal.ERR", err)
			return err
		}

		for _, v := range rsp.Data.Data {
			err = cq9FetchOrder(v, node)
			if err != nil {
				fmt.Println("cq9Pull.Save.ERR", err)
			}
		}

		if rsp.Data.TotalSize < 500 {
			return errors.New("there is no more data")
		}
	}

}

func cq9FetchOrder(cq9Data Cq9OrderData, node int) error {

	platformName := "cq9"
	// 注单号
	billNo := cq9Data.Round
	hashBillNo := utils.Xxhash(billNo, 0)
	lockKey := fmt.Sprintf("pull:%s:%d", platformName, hashBillNo)
	isLocked, _ := utils.MerchantRedis.SetNX(utils.Ctx, lockKey, 1, 5*time.Second).Result()
	if !isLocked {
		return fmt.Errorf("cq9.fetchOrder.Lock.Failed %d %s", hashBillNo, billNo)
	}

	betTimeString, err := time.ParseInLocation(time.RFC3339, cq9Data.Bettime, cq9Loc)
	if err != nil {
		fmt.Println("cq9FetchOrder.ParseTime.ERR", billNo, cq9Data.Bettime, err)
		return err
	}

	betTime := betTimeString.UTC().UnixMilli()
	betEndTimeString, err := time.ParseInLocation(time.RFC3339, cq9Data.Createtime, cq9Loc)
	if err != nil {
		fmt.Println("cq9FetchOrder.ParseCTime.ERR", billNo, cq9Data.Bettime, err)
		return err
	}

	isDispatch, prefix, err := getOrderPrefix(cq9Data.Account)
	if err != nil {
		return fmt.Errorf("cq9.fetchOrder.GetPrefix.ERR %s %s %v", cq9Data.Round, cq9Data.Account, err)
	}

	if isDispatch {
		dataByte, _ := helper.JsonMarshal(cq9Data)
		dispatchData := modules.GameRecordDispatch{
			Prefix:   prefix,
			VenueTag: platformName,
			Data:     dataByte,
			Node:     node,
		}
		payload, _ := helper.JsonMarshal(dispatchData)
		utils.ProduceDispatchOrder(prefix, platformName, cq9Data.Round, payload)
		return nil
	}

	game, err := utils.CacheGameFindOne("cq9", cq9Data.Gamecode)
	if err != nil {
		fmt.Println("cq9FetchOrder.GameFind.ERR", billNo, cq9Data.Gamecode, err)
		return err
	}

	playerId := utils.ParsePlayerId(cq9Data.Account)
	m, err := utils.MemberFindOne(playerId)
	if err != nil {
		fmt.Println("cq9FetchOrder.MemberFind.ERR", billNo, prefix, playerId, err)
		return err
	}

	betEndTime := betEndTimeString.UTC().UnixMilli()
	domain, _ := utils.GetLoginDomain(m.Uid)
	gmr := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     hashBillNo,
		BillNo:         billNo,
		PlatformBillNo: billNo,
		Prefix:         prefix,
		PlatformId:     game.PlatformId,
		PlatformName:   platformName,
		PlayerName:     cq9Data.Account,
		Uid:            m.Uid,
		Username:       m.Username,
		ParentUid:      m.ParentUid,
		ParentName:     m.ParentName,
		Phone:          m.Phone,
		GameClass:      game.GameType,
		GameName:       game.EnName,
		GameCode:       cq9Data.Gamecode,
		BetAmount:      fmt.Sprintf("%f", cq9Data.Bet),
		ValidBetAmount: fmt.Sprintf("%f", cq9Data.Bet),             // 有效投注投多少，为多少
		NetAmount:      fmt.Sprintf("%f", cq9Data.Win-cq9Data.Bet), // 玩家输赢 派彩-投注
		BetTime:        betTime,
		State:          1,
		Tester:         m.Tester,
		SettleTime:     betEndTime,
		Detail:         "[]",
		CreatedAt:      betTime,
		UpdatedAt:      time.Now().UTC().UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(m.Sid),
		Node:           utils.GetPullOrderGameNode(m.Uid, platformName, node),
	}

	// 写入到数据库中
	payload, _ := helper.JsonMarshal(gmr)
	_, _ = utils.StreamXAdd(topic, payload)

	return nil
}
