package pull

import (
	"errors"
	"fmt"
	"game/modules"
	"game/utils"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/levi380/contrib/helper"
)

var playtechLoc, _ = time.LoadLocation("Asia/Shanghai")

type pull_playtech_t struct{}

type PlaytechOrder struct {
	PlayerUsername             string    `json:"player_username"`
	BetDate                    time.Time `json:"bet_date"`
	ResultDate                 time.Time `json:"result_date"`
	OperatorToken              any       `json:"operator_token"`
	GameCode                   string    `json:"game_code"`
	GameRound                  string    `json:"game_round"`
	Status                     string    `json:"status"`
	IsClosed                   bool      `json:"is_closed"`
	IsRefund                   bool      `json:"is_refund"`
	Currency                   string    `json:"currency"`
	Bet                        float64   `json:"bet"`
	Win                        float64   `json:"win"`
	Refund                     float64   `json:"refund"`
	ProgressiveBet             float64   `json:"progressive_bet"`
	ProgressiveWin             float64   `json:"progressive_win"`
	FreeSpinBet                float64   `json:"free_spin_bet"`
	FreeSpinWin                float64   `json:"free_spin_win"`
	GoldenChipBet              float64   `json:"golden_chip_bet"`
	GoldenChipWin              float64   `json:"golden_chip_win"`
	GameHistoryUrl             []string  `json:"game_history_url"`
	OperatorResultAcknowledged bool      `json:"operator_result_acknowledged"`
	LineItems                  []struct {
		Id                   string    `json:"id"`
		TransactionDate      time.Time `json:"transaction_date"`
		TransactionCode      string    `json:"transaction_code"`
		Type                 string    `json:"type"`
		GameRoundClose       bool      `json:"game_round_close"`
		OperatorAcknowledged bool      `json:"operator_acknowledged"`
		Currency             string    `json:"currency"`
		Amount               float64   `json:"amount"`
		ProgressiveBet       float64   `json:"progressive_bet"`
		ProgressiveWin       float64   `json:"progressive_win"`
		FreeSpinAmount       float64   `json:"free_spin_amount"`
		GoldenChipAmount     float64   `json:"golden_chip_amount"`
		CreatedAt            time.Time `json:"created_at"`
	} `json:"line_items"`
}

type PlaytechPagination struct {
	CurrentPage int    `json:"current_page"`
	LastPage    int    `json:"last_page"`
	Path        string `json:"path"`
	PerPage     int    `json:"per_page"`
	TotalItems  int    `json:"total_items"`
}

type PlaytechOrderList struct {
	Code       int                `json:"code"`
	Message    string             `json:"message"`
	Data       []PlaytechOrder    `json:"data"`
	Timestamp  time.Time          `json:"timestamp"`
	Pagination PlaytechPagination `json:"pagination"`
}

// PullOrder 拉单
func (that pull_playtech_t) PullOrder(args []string) error {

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
		startTime := tm.Add(-15 * time.Minute)
		endTime := tm.Add(1 * time.Minute)
		err := that.getTransactionByTime(startTime.Format(time.DateTime), endTime.Format(time.DateTime), node)
		if err != nil {
			fmt.Println("playtech拉单", err)
		}
		fmt.Println("playtech.success")
	case "hour": //例行获取前一小时所有注单，校验注单
		oneDayAgo := tm.Add(-time.Hour)
		startTime := time.Date(oneDayAgo.Year(), oneDayAgo.Month(), oneDayAgo.Day(), oneDayAgo.Hour(), 0, 0, 0, time.UTC)
		// 查询时间区间最大为10分钟，设置5分钟拉取一次
		for i := 0; i < 12; i++ {
			time.Sleep(time.Second * 2)
			endTime := startTime.Add(5 * time.Minute).Round(5 * time.Minute)
			// 不同币种单独拉取
			err := that.getTransactionByTime(startTime.Format(time.DateTime), endTime.Format(time.DateTime), node)
			if err != nil {
				fmt.Println("playtech拉单", err)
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
			err := that.getTransactionByTime(startTime.Format(time.DateTime), endTime.Format(time.DateTime), node)
			if err != nil {
				fmt.Println("playtech拉单", err)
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
			err = that.getTransactionByTime(startTime.Format(time.DateTime), endTime.Format(time.DateTime), node)
			if err != nil {
				fmt.Println("playtech拉单", err)
			}
			time.Sleep(time.Second * 2)
			startTime = endTime
		}
	}
	return nil
}

func (that pull_playtech_t) getTransactionByTime(begin string, end string, node int) error {

	start := time.Now()
	defer func() {
		fmt.Printf("pull_playtech_t.getTransactionByTime.success.%v\n", time.Since(start).Seconds())
	}()

	config := utils.GetPlatConfigByNode(node)
	page := 0
	for {
		page++
		requestURI := fmt.Sprintf("%s/reports/playerGameTransactionReport?bet_start_date=%v&bet_end_date=%v&game_server=%v&timezone=%v&per_page=%v&page=%v",
			config.PLAYTECH.API,
			url.QueryEscape(begin),
			url.QueryEscape(end),
			config.PLAYTECH.ServerName,
			url.QueryEscape("Asia/Shanghai"),
			500,
			page,
		)
		headers := map[string]string{
			"Content-Type":     "application/json",
			"x-auth-admin-key": config.PLAYTECH.AdminKey,
		}

		body, statusCode, err := helper.HttpDoTimeout(nil, fasthttp.MethodGet, requestURI, headers, 10*time.Second)
		fmt.Printf("playtech.getTransactionByTime.%v,%v,%v,%v\n", requestURI, string(body), statusCode, err)
		if err != nil {
			return err
		}

		if statusCode != fasthttp.StatusOK {
			return fmt.Errorf("fail to pull")
		}

		var rsp PlaytechOrderList
		err = helper.JsonUnmarshal(body, &rsp)
		if err != nil {
			return err
		}
		for _, item := range rsp.Data {
			err = that.fetchOrder(item, node)
			if err != nil {
				fmt.Printf("playtech.fetchOrder=%v\n", err)
			}
		}

		if rsp.Pagination.CurrentPage == rsp.Pagination.LastPage {
			fmt.Printf("playtech.fetchOrder no more data,%v,%v\n", rsp.Pagination.CurrentPage, rsp.Pagination.LastPage)
			return nil
		}

		time.Sleep(time.Second * 1)
	}
}

func (that pull_playtech_t) fetchOrder(in PlaytechOrder, node int) error {

	marshal, _ := helper.JsonMarshal(in)
	fmt.Printf("playtech.fetchOrder=%v\n", string(marshal))
	//if !in.IsClosed {
	//	fmt.Printf("game round not closed,%v\n", in.GameRound)
	//	return nil
	//}

	config := utils.GetPlatConfigByNode(node)
	// 注单号
	billNo := fmt.Sprintf("%v", in.GameRound)
	hashBillNo := utils.Xxhash(billNo, 0)
	lockKey := fmt.Sprintf("pull:%s:%d", "playtech", hashBillNo)
	isLocked, _ := utils.MerchantRedis.SetNX(utils.Ctx, lockKey, 1, 5*time.Second).Result()
	if !isLocked {
		return fmt.Errorf("playtech.fetchOrder.Lock.Failed %d %s", hashBillNo, billNo)
	}

	playerPrefix := config.PLAYTECH.KioskPrefix + "_"
	playerID := strings.TrimPrefix(in.PlayerUsername, playerPrefix)

	isDispatch, prefix, err := getOrderPrefix(playerID)
	if err != nil {
		return fmt.Errorf("playtech.fetchOrder.GetPrefix.ERR %s %s %v", billNo, in.PlayerUsername, err)
	}

	if isDispatch {
		dataByte, _ := helper.JsonMarshal(in)
		dispatchData := modules.GameRecordDispatch{
			Prefix:   prefix,
			VenueTag: "playtech",
			Data:     dataByte,
			Node:     node,
		}
		payload, _ := helper.JsonMarshal(dispatchData)
		utils.ProduceDispatchOrder(prefix, "playtech", billNo, payload)
		return nil
	}

	realPlayerId := utils.ParsePlayerId(playerID)
	m, err := utils.MemberFindOne(realPlayerId)
	if err != nil {
		fmt.Println("playtech.fetchOrder.MemberFind err", billNo, prefix, in.PlayerUsername, err)
		return err
	}
	game, err := utils.CacheGameFindOne("playtech", in.GameCode)
	if err != nil {
		fmt.Println("playtech.fetchOrder.CacheGameFindOne.ERR", billNo, prefix, in.GameCode, err)
		if len(in.LineItems) == 0 {
			return err
		}

		operationNo := fmt.Sprintf("%s", in.LineItems[0].TransactionCode)
		trans, err := utils.TransactionFindOneByMap(modules.TransactionBet, m.Uid, billNo, operationNo, modules.PlaytechLIve, 3)
		if err != nil {
			fmt.Printf("playtech.fetchOrder.TransactionFindOneByMap.%v,%v,%v\n", operationNo, billNo, err)
			return err
		}
		game, err = utils.CacheGameFindOne("playtech", trans.Remark)
		if err != nil {
			fmt.Printf("playtech.fetchOrder.CacheGameFindOne.Remark,%v,%v\n", trans.Remark, err)
			return err
		}
	}

	domain, _ := utils.GetLoginDomain(m.Uid)
	betAmount := decimal.NewFromFloat(in.Bet)
	winAmount := decimal.NewFromFloat(in.Win)
	netAmount := winAmount.Sub(betAmount)
	state := 1
	if in.IsRefund {
		state = 2
		netAmount = decimal.Zero
	}
	gmr := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     hashBillNo,
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: billNo,
		Prefix:         prefix,
		PlatformId:     game.PlatformId,
		PlatformName:   game.PlatformName,
		PlayerName:     in.PlayerUsername,
		Uid:            m.Uid,
		Username:       m.Username,
		ParentUid:      m.ParentUid,
		ParentName:     m.ParentName,
		Phone:          m.Phone,
		GameClass:      game.GameType,
		GameName:       game.EnName,
		GameCode:       game.GameId,
		BetAmount:      betAmount.String(),
		ValidBetAmount: betAmount.String(), // 有效投注投多少，为多少
		NetAmount:      netAmount.String(), // 玩家输赢 派彩-投注
		BetTime:        in.BetDate.UnixMilli(),
		State:          state,
		Tester:         m.Tester,
		SettleTime:     in.BetDate.UnixMilli(),
		Detail:         "[]",
		CreatedAt:      in.BetDate.UnixMilli(),
		UpdatedAt:      in.BetDate.UnixMilli(),
		Domain:         domain,
		ShopId:         uint64(m.Sid),
		Node:           utils.GetPullOrderGameNode(m.Uid, game.PlatformName, modules.GameNodeB),
	}

	// 写入到数据库中
	bytes, _ := helper.JsonMarshal(gmr)
	_, _ = utils.StreamXAdd(topic, bytes)

	return nil
}
