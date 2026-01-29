package pull

import (
	"encoding/hex"
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/forgoer/openssl"
	"strconv"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/valyala/fasthttp"
)

type pull_habanero_t struct{}

type HabaneroOrderData struct {
	GameStateId            int     `json:"GameStateId"`
	FeatureCount           int     `json:"FeatureCount"`
	BuyFeatureId           int     `json:"BuyFeatureId"`
	Provider               string  `json:"Provider"`
	PlayerId               string  `json:"PlayerId"`
	BrandId                string  `json:"BrandId"`
	Username               string  `json:"Username"`
	BrandGameId            string  `json:"BrandGameId"`
	GameKeyName            string  `json:"GameKeyName"`
	GameTypeId             int     `json:"GameTypeId"`
	DtStarted              string  `json:"DtStarted"`
	DtCompleted            string  `json:"DtCompleted"`
	FriendlyGameInstanceId int64   `json:"FriendlyGameInstanceId"`
	GameInstanceId         string  `json:"GameInstanceId"`
	Stake                  float64 `json:"Stake"`
	Payout                 float64 `json:"Payout"`
	JackpotWin             float64 `json:"JackpotWin"`
	JackpotContribution    float64 `json:"JackpotContribution"`
	CurrencyCode           string  `json:"CurrencyCode"`
	ChannelTypeId          int     `json:"ChannelTypeId"`
	BalanceAfter           float64 `json:"BalanceAfter"`
}

// 拉单
func (that pull_habanero_t) PullOrder(args []string) error {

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
		startTime := tm.Add(-5 * time.Minute)
		endTime := tm.Add(1 * time.Minute)
		// 不同币种单独拉取
		err := habaneroGameHistory(startTime.Format("20060102150405"), endTime.Format("20060102150405"), node)
		if err != nil {
			fmt.Println("habanero拉单", err)
		}
	case "hour": //例行获取前一小时所有注单，校验注单
		oneDayAgo := tm.Add(-time.Hour)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), oneDayAgo.Hour(), 0, 0, 0, time.UTC)
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		for i := 0; i < 12; i++ {
			time.Sleep(time.Second * 2)
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err := habaneroGameHistory(startTime.Format("20060102150405"), endTime.Format("20060102150405"), node)
			if err != nil {
				fmt.Println("habanero拉单", err)
			}

			startTime = endTime
		}

	case "day": // 例行获取昨天的所有注单，校验注单
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		oneDayAgo := tm.AddDate(0, 0, -1)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), 0, 0, 0, 0, cq9Loc)
		for i := 0; i < 24*12; i++ {
			time.Sleep(time.Second * 2)
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err := habaneroGameHistory(startTime.Format("20060102150405"), endTime.Format("20060102150405"), node)
			if err != nil {
				fmt.Println("habanero拉单", err)
			}

			startTime = endTime
		}
	case "by_day": // 例行获取昨天的所有注单，校验注单
		if len(args) != 3 {
			return errors.New("parameter error")
		}

		date, err := time.Parse("20060102", args[2])
		if err != nil {
			fmt.Println("日期解析错误:", err)
			return err
		}

		startTime := time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), 0, 0, 0, time.UTC)
		for i := 0; i < 24*12; i++ {
			time.Sleep(time.Second * 2)
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err := habaneroGameHistory(startTime.Format("20060102150405"), endTime.Format("20060102150405"), node)
			if err != nil {
				fmt.Println("habanero拉单", err)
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

		startTime := time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), 0, 0, 0, time.UTC)
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		for i := 0; i < 12; i++ {
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err = habaneroGameHistory(startTime.Format("20060102150405"), endTime.Format("20060102150405"), node)
			if err != nil {
				fmt.Println("habanero拉单", err)
			}
			time.Sleep(time.Second * 2)
			startTime = endTime
		}
	}
	return nil
}

// 抓取特定时间内的投注历史记录
func habaneroGameHistory(startTime, endTime string, node int) error {

	config := utils.GetPlatConfigByNode(node)
	requestURI := fmt.Sprintf("%s/jsonapi/GetBrandCompletedGameResultsV2", config.HABANERO.FetchApi)
	headers := map[string]string{
		"Content-Type": "application/json",
	}

	data := map[string]any{
		"BrandId":    config.HABANERO.BrandId,
		"APIKey":     config.HABANERO.Key,
		"DTStartUTC": startTime,
		"DTEndUTC":   endTime,
	}

	marshal, err := helper.JsonMarshal(data)
	if err != nil {
		return err
	}

	statusCode, body, err := utils.HttpPostWithPushLog(marshal, "habanero Pull", "habanero", requestURI, headers)
	fmt.Printf("habanero.requestURI=%v,statusCode=%v, body=%v,res=%s err=%v\n", requestURI, marshal, statusCode, string(body), err)
	if err != nil {
		return err
	}

	if statusCode != fasthttp.StatusOK {
		return errors.New("statusCode")
	}

	var rsp []HabaneroOrderData
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		fmt.Println("habanero.JsonUnmarshal.ERR", err)
		return err
	}

	for _, v := range rsp {
		err = habaneroFetchOrder(v, config, node)
		if err != nil {
			fmt.Println(err.Error())
		}
	}
	return nil
}

func normalizeFraction(s string) string {
	if !strings.Contains(s, ".") {
		return s + ".000"
	}
	parts := strings.Split(s, ".")
	if len(parts) != 2 {
		return s
	}

	timeParts := strings.Split(parts[1], "T")
	if len(timeParts) > 1 {
		// 不处理日期小数部分
		return s
	}

	// 补足毫秒为 3 位
	for len(parts[1]) < 3 {
		parts[1] += "0"
	}
	return parts[0] + "." + parts[1]
}

func habaneroFetchOrder(in HabaneroOrderData, config utils.PlatCfg_t, node int) error {

	platformName := "habanero"
	billNo := fmt.Sprintf("%v", in.FriendlyGameInstanceId)
	hashBillNo := utils.Xxhash(billNo, 0)
	lockKey := fmt.Sprintf("pull:%s:%d", platformName, hashBillNo)
	isLocked, _ := utils.MerchantRedis.SetNX(utils.Ctx, lockKey, 1, 5*time.Second).Result()
	if !isLocked {
		return fmt.Errorf("habanero.fetchOrder.Lock.Failed %s %d \n", billNo, hashBillNo)
	}

	isDispatch, prefix, err := getOrderPrefix(in.Username)
	if err != nil {
		return fmt.Errorf("habanero.fetchOrder.GetPrefix.ERR %s %s %v", billNo, in.Username, err)
	}

	if isDispatch {
		dataByte, _ := helper.JsonMarshal(in)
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

	playerName := utils.ParsePlayerId(in.Username)
	m, err := utils.MemberFindOne(playerName)
	if m.Uid == "" || err != nil {
		s, err := hex.DecodeString(playerName)
		if err != nil {
			fmt.Println("habanero.fetchOrder.Decode.ERR", billNo, prefix, in.Username, err)
			return err
		}

		key := config.HABANERO.Key
		dst, err := openssl.DesECBDecrypt(s, []byte(key[:8]), openssl.PKCS7_PADDING)
		if err != nil {
			fmt.Println("habanero.fetchOrder.Decrypt.ERR", billNo, prefix, in.Username, err.Error())
		}

		m, err = utils.MemberFindOne(string(dst))
		if err != nil {
			fmt.Println("habanero.fetchOrder.MemberFind.ERR", billNo, prefix, in.Username, err.Error())
			return err
		}
	}

	game, err := utils.CacheGameFindOne("habanero", in.GameKeyName)
	if err != nil {
		fmt.Println("habanero.fetchOrder.GameFind.ERR", billNo, prefix, in.GameKeyName, err)
		return err
	}

	platformId := game.PlatformId
	gameClass := game.GameType
	gameName := game.EnName
	layout := "2006-01-02T15:04:05.000"
	betTimeString, err := time.ParseInLocation(layout, normalizeFraction(in.DtStarted), time.UTC)
	if err != nil {
		fmt.Println("habanero.fetchOrder.ParseDtStarted.ERR", billNo, prefix, in.DtStarted, err)
		return err
	}

	betTime := betTimeString.UTC().UnixMilli()
	betEndTimeString, err := time.ParseInLocation(layout, normalizeFraction(in.DtCompleted), time.UTC)
	if err != nil {
		fmt.Println("habanero.fetchOrder.ParseDtCompleted.ERR", billNo, prefix, in.DtCompleted, err)
		return err
	}

	betEndTime := betEndTimeString.UTC().UnixMilli()
	domain, _ := utils.GetLoginDomain(m.Uid)
	gmr := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     hashBillNo,
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: billNo,
		Prefix:         prefix,
		PlatformId:     platformId,
		PlatformName:   platformName,
		PlayerName:     in.Username,
		Uid:            m.Uid,
		Username:       m.Username,
		ParentUid:      m.ParentUid,
		ParentName:     m.ParentName,
		Phone:          m.Phone,
		GameClass:      gameClass,
		GameName:       gameName,
		GameCode:       in.GameKeyName,
		BetAmount:      fmt.Sprintf("%f", in.Stake),
		ValidBetAmount: fmt.Sprintf("%f", in.Stake),           // 有效投注投多少，为多少
		NetAmount:      fmt.Sprintf("%f", in.Payout-in.Stake), // 玩家输赢 派彩-投注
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
	bytes, _ := helper.JsonMarshal(gmr)
	_, err = utils.StreamXAdd(topic, bytes)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	return nil
}
