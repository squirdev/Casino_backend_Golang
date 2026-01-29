package pull

import (
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
	"strconv"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"
)

var fastSpinLoc, _ = time.LoadLocation("Asia/Shanghai")

type pull_fastspin_t struct{}

type FastSpinGetBetHistoryRequest struct {
	BeginDate    string `json:"beginDate"`
	EndDate      string `json:"endDate"`
	PageIndex    int    `json:"pageIndex"`
	MerchantCode string `json:"merchantCode"`
	SerialNo     string `json:"serialNo"`
}

type FastSpinGetBetHistoryResult struct {
	SerialNo     string                      `json:"serialNo"`
	Code         int                         `json:"code"`
	Msg          string                      `json:"msg"`
	MerchantCode string                      `json:"merchantCode"`
	ResultCount  int                         `json:"resultCount"`
	PageCount    int                         `json:"pageCount"`
	List         []FastSpinGetBetHistoryData `json:"list"`
}

type FastSpinGetBetHistoryData struct {
	TicketId      int         `json:"ticketId"`
	AcctId        string      `json:"acctId"`
	CategoryId    string      `json:"categoryId"`
	GameCode      string      `json:"gameCode"`
	TicketTime    string      `json:"ticketTime"`
	BetIp         string      `json:"betIp"`
	Currency      string      `json:"currency"`
	BetAmount     float64     `json:"betAmount"`
	WinLoss       float64     `json:"winLoss"`
	JackpotAmount int         `json:"jackpotAmount"`
	Result        string      `json:"result"`
	Completed     bool        `json:"completed"`
	LuckyDrawId   int         `json:"luckyDrawId"`
	RoundId       int         `json:"roundId"`
	Sequence      int         `json:"sequence"`
	Channel       string      `json:"channel"`
	Balance       float64     `json:"balance"`
	JpWin         int         `json:"jpWin"`
	ReferenceId   string      `json:"referenceId"`
	GameFeature   interface{} `json:"gameFeature"`
}

// 拉单
func (that pull_fastspin_t) PullOrder(args []string) error {

	node := modules.GameNodeB
	if len(args) >= 2 {
		argNode, _ := strconv.Atoi(args[1])
		if argNode == modules.GameNodeB || argNode == modules.GameNodeA {
			node = argNode
		}
	}

	tm := time.Now()
	switch args[0] {
	case "min": // 每120s，执行例行拉单
		startTime := tm.Add(-10 * time.Minute)
		// 不同币种单独拉取
		err := that.getTransactionByTime(startTime.Format("20060102T150405"), tm.Format("20060102T150405"), node)
		if err != nil {
			fmt.Println("fastspin拉单", err)
		}
		fmt.Println("fastspin.success")
	case "hour": //例行获取前一小时所有注单，校验注单
		oneDayAgo := tm.Add(-time.Hour)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), oneDayAgo.Hour(), 0, 0, 0, time.UTC)
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		for i := 0; i < 12; i++ {
			time.Sleep(time.Second * 2)
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err := that.getTransactionByTime(startTime.Format("20060102T150405"), endTime.Format("20060102T150405"), node)
			if err != nil {
				fmt.Println("fastspin拉单", err)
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
			err := that.getTransactionByTime(startTime.Format("20060102T150405"), endTime.Format("20060102T150405"), node)
			if err != nil {
				fmt.Println("fastspin拉单", err)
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
			err = that.getTransactionByTime(startTime.Format("20060102T150405"), endTime.Format("20060102T150405"), node)
			if err != nil {
				fmt.Println("fastspin拉单", err)
			}
			time.Sleep(time.Second * 2)
			startTime = endTime
		}
	}
	return nil
}

// digest 计算 input 和 secretKey 拼接后的 MD5 摘要（input + secretKey）
func DigestWithKey(config utils.PlatCfg_t, input []byte) string {
	buffer := fmt.Sprintf("%s%s", string(input), config.FASTSPIN.SecurityKey)
	return utils.MD5Hash(buffer)
}

func (that pull_fastspin_t) getTransactionByTime(begin string, end string, node int) error {

	start := time.Now()
	defer func() {
		fmt.Printf("pull_fastspin_t.getTransactionByTime.success.%v\n", time.Since(start).Seconds())
	}()

	config := utils.GetPlatConfigByNode(node)
	page := 0
	for {
		page++
		params := FastSpinGetBetHistoryRequest{
			BeginDate:    begin,
			EndDate:      end,
			PageIndex:    page,
			MerchantCode: config.FASTSPIN.MerchantCode,
			SerialNo:     helper.GenId(),
		}

		requestURI := fmt.Sprintf("%s/api/getBetHistory", config.FASTSPIN.API)
		requestBody, err := helper.JsonMarshal(params)
		if err != nil {
			return err
		}

		headers := map[string]string{
			"Content-Type": "application/json",
			"API":          "getBetHistory",
			"DataType":     "JSON",
			"Digest":       DigestWithKey(config, requestBody),
		}
		body, statusCode, err := helper.HttpDoTimeout(requestBody, "POST", requestURI, headers, time.Second*10)
		fmt.Printf("fastspin.getTransactionByTime.%v,%s,%v,%v,%v\n", requestURI, requestBody, string(body), statusCode, err)
		if err != nil {
			return err
		}

		if statusCode != fasthttp.StatusOK {
			return fmt.Errorf("fail to pull")
		}

		data := FastSpinGetBetHistoryResult{}
		err = helper.JsonUnmarshal(body, &data)
		if err != nil {
			fmt.Println("fastspin.getTransactionByTime.JsonUnmarshal.ERR", err)
			return err
		}

		for _, item := range data.List {
			err = that.fetchGameRecord(item, node)
			if err != nil {
				fmt.Println("fastspin.fetchGameRecord.ERR", err)
			}
		}

		if page >= data.PageCount {
			fmt.Printf("no more data,%v,%v,%v\n", page, data.PageCount, data.ResultCount)
			return nil
		}
		time.Sleep(time.Second * 1)
	}
}

func (that pull_fastspin_t) fetchGameRecord(in FastSpinGetBetHistoryData, node int) error {

	in.AcctId = strings.ToLower(in.AcctId)
	platformName := "fastspin"
	// 注单号
	billNo := fmt.Sprintf("%v", in.TicketId)
	hashBillNo := utils.Xxhash(billNo, 0)
	lockKey := fmt.Sprintf("pull:%s:%d", platformName, hashBillNo)
	isLocked, _ := utils.MerchantRedis.SetNX(utils.Ctx, lockKey, 1, 5*time.Second).Result()
	if !isLocked {
		return fmt.Errorf("fastspin.fetchOrder.Lock.Failed %d %s \n", hashBillNo, billNo)
	}

	isDispatch, prefix, err := getOrderPrefix(in.AcctId)
	if err != nil {
		return fmt.Errorf("fastspin.fetchOrder.GetPrefix.ERR %s %s %v", billNo, in.AcctId, err)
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

	playerId := utils.ParsePlayerId(in.AcctId)
	m, err := utils.MemberFindOne(playerId)
	if err != nil {
		fmt.Println("fastspin.fetchOrder.MemberFind.ERR", billNo, prefix, playerId, err)
		return err
	}

	game, err := utils.CacheGameFindOne(platformName, in.GameCode)
	if err != nil {
		fmt.Println("fastspin.fetchOrder.MemberFind.ERR", billNo, prefix, in.GameCode, err)
		return err
	}

	platformId := game.PlatformId
	gameClass := game.GameType
	gameName := game.EnName
	layout := "20060102T150405"
	betTime, err := time.ParseInLocation(layout, normalizeFraction(in.TicketTime), fastSpinLoc)
	if err != nil {
		fmt.Println("fastspin.fetchOrder.ParseTime.ERR", billNo, prefix, in.TicketTime, err)
		return err
	}

	domain, _ := utils.GetLoginDomain(m.Uid)
	betAmount := decimal.NewFromFloat(in.BetAmount)
	netAmount := decimal.NewFromFloat(in.WinLoss)
	gmr := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     hashBillNo,
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: billNo,
		Prefix:         prefix,
		PlatformId:     platformId,
		PlatformName:   platformName,
		PlayerName:     in.AcctId,
		Uid:            m.Uid,
		Username:       m.Username,
		ParentUid:      m.ParentUid,
		ParentName:     m.ParentName,
		Phone:          m.Phone,
		GameClass:      gameClass,
		GameName:       gameName,
		GameCode:       in.GameCode,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(), // 有效投注投多少，为多少
		NetAmount:      netAmount.String(), // 玩家输赢 派彩-投注
		BetTime:        betTime.UnixMilli(),
		State:          1,
		Tester:         m.Tester,
		SettleTime:     betTime.UnixMilli(),
		Detail:         "[]",
		CreatedAt:      betTime.UnixMilli(),
		UpdatedAt:      betTime.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(m.Sid),
		Node:           utils.GetPullOrderGameNode(m.Uid, platformName, modules.GameNodeB),
	}

	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gmr)
	_, _ = utils.StreamXAdd(topic, bytes)

	return nil
}
