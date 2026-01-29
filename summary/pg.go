package summary

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"

	b "github.com/levi380/contrib/borm"

	"github.com/levi380/contrib/helper"

	"game/utils"
	"net/url"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var loc, _ = time.LoadLocation("Asia/Shanghai")

type pgWorker struct {
	PlatformName string
}

// Execute 拉单
func (that pgWorker) Execute(args []string) error {

	that.PlatformName = "pg"
	tm := time.Now().In(pgLoc)
	fmt.Printf("pgAdjust.Execute.args=%+v,%v\n", args, tm.Format(time.DateTime))
	if len(args) == 0 {
		return fmt.Errorf("invalid args")
	}

	node := modules.GameNodeB
	if len(args) == 2 {
		argNode, _ := strconv.Atoi(args[1])
		if argNode == modules.GameNodeB || argNode == modules.GameNodeA {
			node = argNode
		}
	}

	limit := 3000
	switch args[0] {
	case "hour": //例行获取前一小时所有注单，校验注单
		currentHour := time.Date(tm.Year(), tm.Month(), tm.Day(), tm.Hour(), 0, 0, 0, tm.Location())
		startTime := currentHour.Add(-24 * time.Hour)
		endTime := startTime.Add(1 * time.Hour).Add(-1 * time.Millisecond)
		startTimeStr := strconv.FormatInt(startTime.In(utils.LocUTC).UnixMilli(), 10)
		endTimeStr := strconv.FormatInt(endTime.In(utils.LocUTC).UnixMilli(), 10)
		that.check(startTimeStr, endTimeStr, startTime, endTime, strconv.Itoa(limit), node)

	case "day": // 例行获取昨天的所有注单，校验注单
		ts := time.Now().UTC()
		// 今天的00:00:00
		stopTime := time.Date(ts.Year(), ts.Month(), ts.Day(), 0, 0, 0, 0, utils.LocUTC)
		// 昨天的00:00:00
		startTime := stopTime.AddDate(0, 0, -1)
		for startTime.Unix() <= stopTime.Unix()-3600 {
			endTime := startTime.Add(1 * time.Hour).Add(-1 * time.Millisecond)
			startTimeStr := strconv.FormatInt(startTime.In(utils.LocUTC).UnixMilli(), 10)
			endTimeStr := strconv.FormatInt(endTime.In(utils.LocUTC).UnixMilli(), 10)
			that.check(startTimeStr, endTimeStr, startTime, endTime, strconv.Itoa(limit), node)
			time.Sleep(5 * time.Second)
			startTime = startTime.Add(1 * time.Hour)
		}
	case "by_hour": //精确时间补单（到小时）
		for i, arg := range args {
			fmt.Println(i, arg)
		}
		if len(args) < 3 {
			return fmt.Errorf("args error,%v", len(args))
		}
		// 2021090101  时间格式
		startTime, err := time.ParseInLocation("2006010215", args[1], loc)
		if err != nil {
			return errors.New("start time format error")
		}
		// 2021090101  时间格式
		stopTime, err := time.ParseInLocation("2006010215", args[2], loc)
		if err != nil {
			return errors.New("start time format error")
		}
		if startTime.Compare(stopTime) == 1 {
			return fmt.Errorf("invalid time range=%v,%v", args[1], args[2])
		}

		for startTime.Unix() <= stopTime.Unix()-3600 {
			endTime := startTime.Add(1 * time.Hour).Add(-1 * time.Millisecond)
			startTimeStr := strconv.FormatInt(startTime.In(utils.LocUTC).UnixMilli(), 10)
			endTimeStr := strconv.FormatInt(endTime.In(utils.LocUTC).UnixMilli(), 10)
			that.check(startTimeStr, endTimeStr, startTime, endTime, strconv.Itoa(limit), node)
			time.Sleep(5 * time.Second)
			startTime = startTime.Add(1 * time.Hour)
		}
	}
	return nil
}

func (that pgWorker) check(startTime, endTime string, start, end time.Time, count string, node int) (dataLength int, betTime int64, err error) {

	data := ReportSummary{
		ID:           helper.GenId(),
		Day:          start.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format(time.DateOnly),
		Hour:         start.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Hour(),
		PlatformName: "pg",
		Node:         node,
		Start:        start.UnixMilli(),
		End:          end.UnixMilli(),
		CreatedAt:    time.Now().UnixMilli(),
		UpdatedAt:    time.Now().UnixMilli(),
	}

	fmt.Printf("pgAdjust.Args %v %v %d %s \n", startTime, endTime, node, count)

	summaryBegin := start.Add(-time.Hour * 24 * 3)
	summaryEnd := end.Add(time.Hour * 24 * 3)
	sysSummary, err := GetSysOrderSummary(that.PlatformName, summaryBegin, summaryEnd, node)
	if err != nil {
		fmt.Printf("pgAdjust.GetSysOrderSummary.ERR %v\n", err)
	}

	data.SystemBet = sysSummary.BetAmount.String()
	data.SystemValidBet = sysSummary.ValidBet.String()
	data.SystemGgr = sysSummary.NetAmount.String()
	data.SystemCount = sysSummary.Count

	reportDataDb, err := that.GetOrderSummaryFromProvider(startTime, endTime, start, end, count, node)
	if err != nil {
		fmt.Printf("pgAdjust.GetOrderSummaryFromProvider.ERR %v\n", err)
	}

	data.ProviderBet = reportDataDb.BetAmount.String()
	data.ProviderValidBet = reportDataDb.ValidBet.String()
	data.ProviderGgr = reportDataDb.NetAmount.String()
	data.ProviderCount = reportDataDb.Count

	diffBet := sysSummary.BetAmount.Sub(reportDataDb.BetAmount)
	diffValidBet := sysSummary.ValidBet.Sub(reportDataDb.ValidBet)
	diffGgr := sysSummary.NetAmount.Sub(reportDataDb.NetAmount)

	data.DifBet = diffBet.String()
	data.DifValidBet = diffValidBet.String()
	data.DifGgr = diffGgr.String()
	data.DifCount = data.SystemCount - data.ProviderCount

	err = ReportSummaryUpdate(data)
	if err != nil {
		fmt.Printf("pgAdjust.ReportSummaryUpdate.ERR %v\n", err)
		return 0, 0, err
	}

	if utils.Prefix == "fbt" &&
		data.DifCount == 0 &&
		diffBet.IsZero() &&
		diffValidBet.IsZero() &&
		diffGgr.IsZero() {

		return 0, 0, nil
	}

	msgFmt := "⚠️⚠️⚠️PG注单校准开始⚠️⚠️⚠️\r\n 请求核心参数 [时间范围: %s~%s 线路: %d]\r\n" +
		"差异注单数量: %d, 差异有效投注金额: %v, 差异GGR: %v"
	utils.TgSendNow(msgFmt, summaryBegin.Format(time.DateTime), summaryEnd.Format(time.DateTime),
		node, data.DifCount, diffValidBet, diffGgr)

	if !(data.DifCount == 0 && diffBet.IsZero() && diffValidBet.IsZero() && diffGgr.IsZero()) {
		limit, _ := strconv.Atoi(count)
		providerReportData := ReportData{}
		err = that.Resend(&providerReportData, startTime, endTime, start, end, limit, node)
		if err != nil {
			fmt.Printf("pgAdjust.OrderPULL.ERR %v\n", err)
			msgFmt = "⚠️⚠️⚠️PG注单校准失败⚠️⚠️⚠️\r\n请求核心参数 [时间范围: %s~%s 线路: %d 记录数量: %d]\r\n失败原因:%v"
			utils.TgSendNow(msgFmt, summaryBegin.Format(time.DateTime), summaryEnd.Format(time.DateTime), node, limit, err)
			return 0, 0, err
		}

		msgFmt = "⚠️⚠️⚠️PG注单校准完成⚠️⚠️⚠️\r\n 请求核心参数 [时间范围: %s~%s 线路: %d]"
		utils.TgSendNow(msgFmt, summaryBegin.Format(time.DateTime), summaryEnd.Format(time.DateTime), node)
	}

	return 0, 0, nil
}

func (that pgWorker) Resend(data *ReportData, startTime, endTime string, start, end time.Time, limit int, node int) error {

	switch utils.Prefix {
	case "fbt", "fat":
	default:
		fmt.Printf("pgAdjust.Resend.NotAllowed %s\n", utils.Prefix)
		return nil
	}

	for {
		count, latestBetEndTime, err := that.GetTransactionByTxTime(data, startTime, endTime, fmt.Sprintf("%v", limit), node)
		if err != nil {
			return err
		}

		if count < limit {
			return errors.New("there is no more data")
		}

		fmt.Println("latestBetEndTime = ", latestBetEndTime)
		startTime = strconv.FormatInt(latestBetEndTime, 10)
		time.Sleep(5 * time.Second)
	}
}

func (that pgWorker) GetOrderSummaryFromProvider(startTime, endTime string, start, end time.Time, count string, node int) (ReportData, error) {

	fmt.Printf("GetRecordFromProvider.params=%v,%v,%v\n", startTime, endTime, node)
	resp := ReportData{}
	config := utils.GetPlatConfigByNode(node)
	params := url.Values{}
	params.Set("operator_token", config.PG.OperatorToken)
	params.Set("secret_key", config.PG.SecretKey)
	params.Set("bet_type", "1")
	params.Set("from_time", startTime)
	params.Set("to_time", endTime)

	headers := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}
	requestURI := fmt.Sprintf("%s/Bet/v4/GetPlayerBetsSummationTotal?trace_id=%s", config.PG.DataURL, utils.UUID())
	requestBody := params.Encode()
	statusCode, body, err := utils.HttpPostWithPushLog([]byte(requestBody), "pull", "VerifySession", requestURI, headers)
	fmt.Printf("pg:GetRecordFromProvider:requestURI=%v,requestBody=%v,statusCode=%v,string(body)=%v,err=%v\n", requestURI, requestBody, statusCode, string(body), err)
	if err != nil {
		return resp, errors.New("system error")
	}

	if statusCode != fasthttp.StatusOK {
		fmt.Println("pg:GetRecordFromProvider", string(body))
		return resp, errors.New("system error")
	}

	rsp := PgReportResp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		fmt.Println("pg:GetRecordFromProvider", string(body))
		return resp, errors.New("format error")
	}

	if rsp.Error != nil {
		if pgErr, ok := rsp.Error.(pgErrorField); ok {
			fmt.Println("pg:GetRecordFromProvider", pgErr.Message)
		}
		return resp, errors.New("system error")
	}
	if len(rsp.Data) == 0 {
		return resp, fmt.Errorf("no record")
	}
	data := rsp.Data[0]
	resp.BetAmount = decimal.NewFromFloat(data.TotalBetAmount)
	resp.ValidBet = decimal.NewFromFloat(data.TotalBetAmount)
	resp.NetAmount = decimal.NewFromFloat(data.TotalWinLossAmount)
	resp.Payout = resp.BetAmount.Add(resp.NetAmount)
	resp.Count = int64(data.TotalGames)
	return resp, nil
}

// 抓取特定时间内的投注历史记录
func (that pgWorker) GetTransactionByTxTime(report *ReportData, startTime, endTime, count string, node int) (dataLength int, betTime int64, err error) {

	start, _ := strconv.Atoi(startTime)
	end, _ := strconv.Atoi(endTime)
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
	if err != nil {
		fmt.Printf("pg:getTransactionByTxTime:requestURI=%v,requestBody=%v,statusCode=%v,string(body)=%v,err=%v", requestURI, requestBody, statusCode, string(body), err)
		return 0, 0, errors.New("system error")
	}

	if statusCode != fasthttp.StatusOK {
		fmt.Println("pg:getTransactionByTxTime", string(body))
		return 0, 0, errors.New("system error")
	}

	rsp := pgTransactions{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		fmt.Println("pg:getTransactionByTxTime", string(body))
		return 0, 0, errors.New("format error")
	}

	if rsp.Error != nil {
		if pgErr, ok := rsp.Error.(pgErrorField); ok {
			fmt.Println("pg:getTransactionByTxTimeError", pgErr.Message)
		}

		return 0, 0, errors.New("system error")
	}

	l := len(rsp.Data)
	if l > 0 {
		report.Count += int64(l)
		betTime = rsp.Data[l-1].BetEndTime
		missedBillNos := []string{}
		providerBillNos := []string{}
		for _, v := range rsp.Data {
			report.BetAmount = report.BetAmount.Add(decimal.NewFromFloat(v.BetAmount))
			report.Payout = report.Payout.Add(decimal.NewFromFloat(v.WinAmount))
			report.ValidBet = report.ValidBet.Add(decimal.NewFromFloat(v.BetAmount))
			billNo := fmt.Sprintf("%d", v.BetID)
			providerBillNos = append(providerBillNos, billNo)
		}
		dbBillNos := []modules.GameRecord{}
		dbBillNoMap := map[string]modules.GameRecord{}
		{
			t := b.Table(utils.OrderDoris, "tbl_game_record").Debug()
			s := time.UnixMilli(int64(start))
			e := time.UnixMilli(int64(end))
			conds := []any{
				b.Between("created_time", s.Add(-time.Hour*24*3), e.Add(time.Hour*24*3)),
				b.Eq("node", node),
				b.Eq("platform_name", "pg"),
				b.In("bill_no", providerBillNos),
				b.Eq("state", 1),
			}
			_, err := t.Where(conds...).Select(&dbBillNos)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return 0, betTime, err
			}
			if errors.Is(err, sql.ErrNoRows) {
				return 0, betTime, err
			}
			for _, item := range dbBillNos {
				dbBillNoMap[item.BillNo] = item
			}

			for _, item := range rsp.Data {
				billNo := fmt.Sprintf("%d", item.BetID)
				record, ok := dbBillNoMap[billNo]
				if !ok {
					missedBillNos = append(missedBillNos, billNo)
				}
				{
					providerBetAmount := decimal.NewFromFloat(item.BetAmount)
					systemBetAmount, _ := decimal.NewFromString(record.BetAmount)
					if !providerBetAmount.Equal(systemBetAmount) {
						missedBillNos = append(missedBillNos, billNo)
					}

					providerWinAmount := decimal.NewFromFloat(item.WinAmount)
					providerNetAmount := providerWinAmount.Sub(providerBetAmount)
					systemNetAmount, _ := decimal.NewFromString(record.NetAmount)
					if !providerNetAmount.Abs().Equal(systemNetAmount.Abs()) {
						missedBillNos = append(missedBillNos, billNo)
					}
					if item.BetTime != record.BetTime {
						fmt.Printf("pg.resend,BetTimeErr=%v\n", billNo)
					}
				}
			}
		}
		{
			for _, item := range missedBillNos {
				fmt.Printf("pg.resend,billNo=%v\n", item)
			}
		}
		missedBillNoMap := map[string]string{}
		for _, item := range missedBillNos {
			missedBillNoMap[item] = item
		}
		for _, v := range rsp.Data {
			billNo := fmt.Sprintf("%d", v.BetID)
			_, ok := missedBillNoMap[billNo]
			if !ok {
				continue
			}
			pgGameRecord(v, node)
		}
	}

	return l, betTime, nil
}

// 将注单存到数据库
func pgGameRecord(v pgTransaction, node int) {

	prefix := v.PlayerName[:3]
	playerId := utils.ParsePlayerId(v.PlayerName)
	m, err := utils.MemberFindOne(playerId)
	if err != nil || m.State != 0 {
		fmt.Println("SRMemberFindOne err", err, prefix, v.PlayerName)
		return
	}
	game, err := utils.CacheGameFindOne("pg", fmt.Sprintf("%v", v.GameID))
	if err != nil {
		fmt.Println("pgGameRecord.CacheGameFindOne err", err, v.GameID)
		return
	}
	billNo := fmt.Sprintf("%d", v.BetID)
	parentBetId := fmt.Sprintf("%d", v.ParentBetID)
	betTime := time.UnixMilli(v.BetTime).UTC().UnixMilli()
	betEndTime := time.UnixMilli(v.BetEndTime).UTC().UnixMilli()

	winAmount := decimal.NewFromFloat(v.WinAmount)
	betAmount := decimal.NewFromFloat(v.BetAmount)
	netAmount := winAmount.Sub(betAmount)
	domain, _ := utils.GetLoginDomain(m.Uid)
	gmr := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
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

	// 写入到数据库中
	payload, _ := helper.JsonMarshal(gmr)
	_, err = utils.StreamXAdd(topic, payload)
}
