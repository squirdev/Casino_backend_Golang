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
	geminiLoc = time.FixedZone("GMT", -4*3600)
)

type pull_gemini_t struct{}

type GeminiOrderPullPage struct {
	Current int `json:"current"`
	Total   int `json:"total"`
}

type GeminiOrderPullData struct {
	BetId            string    `json:"bet_id"`
	BetNum           string    `json:"bet_num"`
	ConfirmedAt      time.Time `json:"confirmed_at"`
	BetAt            time.Time `json:"bet_at"`
	SettledAt        time.Time `json:"settled_at"`
	Player           string    `json:"player"`
	Status           string    `json:"status"`
	Provider         string    `json:"provider"`
	Category         string    `json:"category"`
	Channel          string    `json:"channel"`
	MatchId          string    `json:"match_id"`
	BetAmount        string    `json:"bet_amount"`
	ValidAmount      string    `json:"valid_amount"`
	NetIncome        string    `json:"net_income"`
	BetReturn        string    `json:"bet_return"`
	LocaleBetType    *string   `json:"locale_bet_type"`
	LocaleChannel    *string   `json:"locale_channel"`
	LocaleGameResult *string   `json:"locale_game_result"`
}

type GeminiOrderPullRsp struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Page    GeminiOrderPullPage   `json:"page"`
	Data    []GeminiOrderPullData `json:"data"`
}

// 拉单
func (that pull_gemini_t) PullOrder(args []string) error {

	node := modules.GameNodeB
	if len(args) >= 2 {
		argNode, _ := strconv.Atoi(args[1])
		if argNode == modules.GameNodeB || argNode == modules.GameNodeA {
			node = argNode
		}
	}

	tm := time.Now().UTC()
	switch args[0] {
	case "min": // 每120s，执行例行拉单
		startTime := tm.Add(-20 * time.Minute)
		// 不同币种单独拉取
		err := geminiGetTransactionByTxTime(startTime.Format("0601021504"), tm.Format("0601021504"), node)
		if err != nil {
			fmt.Println("gemini拉单", err)
		}
	case "hour": //例行获取前一小时所有注单，校验注单
		oneDayAgo := tm.Add(-time.Hour)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), oneDayAgo.Hour(), 0, 0, 0, time.UTC)
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		for i := 0; i < 12; i++ {
			endTime := startTime.Add(10 * time.Minute).Round(10 * time.Minute)
			// 不同币种单独拉取
			err := geminiGetTransactionByTxTime(startTime.Format("0601021504"), endTime.Format("0601021504"), node)
			if err != nil {
				fmt.Println("gemini拉单", err)
			}

			startTime = endTime
		}

	case "day": // 例行获取昨天的所有注单，校验注单
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		oneDayAgo := tm.AddDate(0, 0, -1)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), 0, 0, 0, 0, time.UTC)
		startTime = startTime.Add(-5 * time.Minute)
		for i := 0; i < 24*12; i++ {
			endTime := startTime.Add(5 * time.Minute)
			// 不同币种单独拉取
			err := geminiGetTransactionByTxTime(startTime.Format("0601021504"), endTime.Format("0601021504"), node)
			if err != nil {
				fmt.Println("gemini拉单", err)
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

		startTime := time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), 0, 0, 0, geminiLoc)
		startTime = startTime.Add(-5 * time.Minute)
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		for i := 0; i < 12; i++ {
			endTime := startTime.Add(5 * time.Minute)
			// 不同币种单独拉取
			err = geminiGetTransactionByTxTime(startTime.Format("0601021504"), endTime.Format("0601021504"), node)
			if err != nil {
				fmt.Println("gemini拉单", err)
			}

			startTime = endTime
		}
	}
	return nil
}

// 抓取特定时间内的投注历史记录
func geminiGetTransactionByTxTime(startTime, endTime string, node int) error {

	config := utils.GetPlatConfigByNode(node)
	page := 0
	for {
		page += 1
		requestURI := fmt.Sprintf("%s/v5/%s/result/query/%v+10min?page=%v&locale=en", config.GEMINI.API, config.GEMINI.AgentID, startTime, page)
		headers := map[string]string{
			"Content-Type":  "application/json",
			"Authorization": fmt.Sprintf("Bearer %s", config.GEMINI.AgentKey),
		}
		statusCode, body, err := utils.HttpGetHeaderWithPushLog("gemini Pull", "gemini", requestURI, headers)
		fmt.Printf("geminiGetTransactionByTxTime.requestURI=%v, statusCode=%v,body=%v,err=%v\n", requestURI, statusCode, string(body), err)
		if err != nil {
			return err
		}
		if statusCode != fasthttp.StatusOK {
			return errors.New("statusCode")
		}
		rsp := GeminiOrderPullRsp{}
		err = helper.JsonUnmarshal(body, &rsp)
		if err != nil {
			fmt.Println("geminiGetTransactionByTxTime.JsonUnmarshal.error", err)
			return err
		}
		for _, v := range rsp.Data {
			err = geminiFetchOrder(v, node)
			if err != nil {
				fmt.Println("gemini:Pull", err)
			}
		}

		time.Sleep(5 * time.Second)
		if rsp.Page.Current == rsp.Page.Total {
			return errors.New("there is no more data")
		}
	}

}

func geminiFetchOrder(geminiData GeminiOrderPullData, node int) error {

	platformName := "gemini"
	billNo := geminiData.BetNum
	hashBillNo := utils.Xxhash(billNo, 0)
	lockKey := fmt.Sprintf("pull:%s:%d", platformName, hashBillNo)
	isLocked, _ := utils.MerchantRedis.SetNX(utils.Ctx, lockKey, 1, 5*time.Second).Result()
	if !isLocked {
		return fmt.Errorf("gemini.fetchOrder.Lock.Failed %s %d \n", billNo, hashBillNo)
	}

	isDispatch, prefix, err := getOrderPrefix(geminiData.Player)
	if err != nil {
		return fmt.Errorf("fastspin.fetchOrder.GetPrefix.ERR %s %s %v", billNo, geminiData.Player, err)
	}

	if isDispatch {
		dataByte, _ := helper.JsonMarshal(geminiData)
		dispatchData := modules.GameRecordDispatch{
			Prefix:   prefix,
			VenueTag: platformName,
			Data:     dataByte,
			Node:     node,
		}
		payload, _ := helper.JsonMarshal(dispatchData)
		utils.ProduceDispatchOrder(prefix, platformName, billNo, payload)
		return nil
	}

	playerId := utils.ParsePlayerId(geminiData.Player)
	m, err := utils.MemberFindOne(playerId)
	if err != nil {
		return fmt.Errorf("geminiFetchOrder.MemberFind.ERR %s %s %s %v", billNo, prefix, geminiData.Player, err)
	}

	g, err := utils.CacheGameFindOne("gemini", geminiData.Channel)
	if err != nil {
		return fmt.Errorf("geminiFetchOrder.GameFind.ERR %s %s %s %v", billNo, prefix, geminiData.Channel, err)
	}

	betTime := geminiData.BetAt.UTC().UnixMilli()
	betEndTime := geminiData.SettledAt.UTC().UnixMilli()
	domain, _ := utils.GetLoginDomain(m.Uid)
	gmr := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     hashBillNo,
		BillNo:         billNo,
		PlatformBillNo: billNo,
		RoundId:        billNo,
		PlatformId:     g.PlatformId,
		PlatformName:   platformName,
		PlayerName:     geminiData.Player,
		Uid:            m.Uid,
		Prefix:         prefix,
		Username:       m.Username,
		Phone:          m.Phone,
		ParentUid:      m.ParentUid,
		ParentName:     m.ParentName,
		GameClass:      g.GameType,
		GameName:       g.EnName,
		GameCode:       geminiData.Channel,
		BetAmount:      geminiData.BetAmount,
		ValidBetAmount: geminiData.ValidAmount,
		NetAmount:      geminiData.NetIncome,
		BetTime:        betTime,
		State:          1,
		Tester:         m.Tester,
		SettleTime:     betEndTime,
		Detail:         "[]",
		CreatedAt:      betTime,
		UpdatedAt:      time.Now().UTC().UnixMilli(),
		MongoRecordId:  0,
		PayoutAmount:   "",
		ShopId:         uint64(m.Sid),
		Domain:         domain,
		Node:           utils.GetPullOrderGameNode(m.Uid, platformName, node),
	}

	// 写入到数据库中
	payload, _ := helper.JsonMarshal(gmr)
	_, _ = utils.StreamXAdd(topic, payload)

	return nil
}
