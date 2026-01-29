package summary

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"game/modules"
	"io"
	"sort"
	"strings"

	b "github.com/levi380/contrib/borm"
	"github.com/valyala/fasthttp/fasthttpproxy"

	"github.com/levi380/contrib/helper"

	"game/utils"
	"time"

	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

var (
	LocGMT0        = time.FixedZone("GMT", 0)
	LocShangHai, _ = time.LoadLocation("Asia/Shanghai")
	ppProxy        = &fasthttp.Client{
		MaxConnsPerHost: 60000,
		TLSConfig:       &tls.Config{InsecureSkipVerify: true},
		ReadTimeout:     time.Second * 10,
		WriteTimeout:    time.Second * 10,
	}
)

type ppWorker struct {
	PlatformName string
}

// Execute 拉单
func (that ppWorker) Execute(args []string) error {

	that.PlatformName = "pp"
	tm := time.Now().In(LocShangHai)
	fmt.Printf("ppWorker.Execute.args=%+v,%v\n", args, tm.Format(time.DateTime))
	if len(args) == 0 {
		return fmt.Errorf("invalid args")
	}

	switch args[0] {
	case "hour":
		currentHour := time.Date(tm.Year(), tm.Month(), tm.Day(), tm.Hour(), 0, 0, 0, tm.Location())
		startTime := currentHour.Add(-24 * time.Hour)
		switch utils.Prefix {
		case "fat":
			startTime = currentHour.Add(-1 * time.Hour)
		default:
		}
		endTime := startTime.Add(1 * time.Hour).Add(-1 * time.Millisecond)

		that.check(startTime, endTime, 1)
		that.check(startTime, endTime, 2)
	}
	fmt.Printf("ppWorker.Execute.success\n")
	return nil
}

func (that ppWorker) check(start, end time.Time, node int) (dataLength int, betTime int64, err error) {

	data := ReportSummary{
		ID:           helper.GenId(),
		Day:          start.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format(time.DateOnly),
		Hour:         start.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Hour(),
		PlatformName: that.PlatformName,
		Node:         node,
		Start:        start.UnixMilli(),
		End:          end.UnixMilli(),
		CreatedAt:    time.Now().UnixMilli(),
		UpdatedAt:    time.Now().UnixMilli(),
	}

	fmt.Printf("ppAdjust.check.Args %v %v %d \n", start, end, node)

	summaryBegin := start.Add(-time.Hour * 24 * 3)
	summaryEnd := end.Add(time.Hour * 24 * 3)
	sysSummary, err := GetSysOrderSummary(that.PlatformName, summaryBegin, summaryEnd, node)
	if err != nil {
		fmt.Printf("ppAdjust.check.GetSysOrderSummary.ERR %v\n", err)
	}

	data.SystemBet = sysSummary.BetAmount.String()
	data.SystemValidBet = sysSummary.ValidBet.String()
	data.SystemGgr = sysSummary.NetAmount.String()
	data.SystemCount = sysSummary.Count

	difbet := sysSummary.BetAmount
	difValidBet := sysSummary.ValidBet
	difGgr := sysSummary.NetAmount

	if !(data.DifCount == 0 && difbet.IsZero() && difValidBet.IsZero() && difGgr.IsZero()) {
		providerReportData := ReportData{}
		err = that.Resend(&providerReportData, start, end, node)
		if err != nil {
			fmt.Printf("ppAdjust.Resend.ERR %v\n", err)
		}

		providerReportData.NetAmount = providerReportData.Payout.Sub(providerReportData.BetAmount)
		data.ProviderBet = providerReportData.BetAmount.String()
		data.ProviderValidBet = providerReportData.ValidBet.String()
		data.ProviderGgr = providerReportData.NetAmount.String()
		data.ProviderCount = providerReportData.Count

		difbet = difbet.Sub(providerReportData.BetAmount)
		difValidBet = difValidBet.Sub(providerReportData.ValidBet)
		difGgr = difGgr.Sub(providerReportData.NetAmount)

		data.DifBet = difbet.String()
		data.DifValidBet = difValidBet.String()
		data.DifGgr = difGgr.String()
		data.DifCount = data.SystemCount - data.ProviderCount

		err = ReportSummaryUpdate(data)
		if err != nil {
			fmt.Printf("ppAdjust.ReportSummaryUpdate.ERR %v\n", err)
			return 0, 0, err
		}

		if !(data.DifCount == 0 && difValidBet.IsZero() && difGgr.IsZero()) {
			msgFmt := "⚠️⚠️⚠️PP注单校准完成⚠️⚠️⚠️\r\n 请求核心参数 [时间范围: %s~%s 线路: %d]r\\n" +
				"校准前【差异注单数量: %d, 差异有效投注金额: %v, 差异GGR: %v】"
			utils.TgSendNow(msgFmt, summaryBegin.Format(time.DateTime), summaryEnd.Format(time.DateTime), node,
				data.DifCount, difValidBet.String(), difGgr.String())
		}
	}
	return 0, 0, nil
}

func ppHash(secretKey string, req map[string]string) string {

	var (
		ks     []string
		sorted string
	)
	for k := range req {
		ks = append(ks, k)
	}
	//fmt.Println("before sort", ks)
	sort.Strings(ks)
	//fmt.Println("after sort", ks)
	for k, v := range ks {
		if k == 0 {
			sorted += fmt.Sprintf("%s=%s", v, req[v])
		} else {
			sorted += fmt.Sprintf("&%s=%s", v, req[v])
		}
	}
	sorted += secretKey
	//fmt.Println(sorted)
	return utils.MD5Hash(sorted)
}

type PPEnvironmentData struct {
	EnvName   string `json:"envName"`
	ApiDomain string `json:"apiDomain"`
}

type PPEnvironmentRsp struct {
	Error        string              `json:"error"`
	Description  string              `json:"description"`
	Environments []PPEnvironmentData `json:"environments"`
}

var ppEnv = map[int]*PPEnvironmentRsp{}

var ppDataType = []string{
	"RNG",
	//"LC",
}

func (that ppWorker) GetEnvironment(node int) (*PPEnvironmentRsp, error) {

	_, ok := ppEnv[node]
	if ok {
		return ppEnv[node], nil
	}

	config := utils.GetPlatConfigByNode(node)
	req := map[string]string{
		"secureLogin": config.PP.SecureLogin,
	}

	hash := ppHash(config.PP.SecretKey, req)
	requestBody := utils.ParamEncode(req)
	header := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	}

	requestURI := fmt.Sprintf("%s/IntegrationService/v3/http/SystemAPI/environments?secureLogin=%v&hash=%v", config.PP.ApiUrl, config.PP.SecureLogin, hash)
	ppProxy.Dial = fasthttpproxy.FasthttpHTTPDialer(utils.Socket5)
	body, statusCode, err := helper.HttpProxyTimeout(ppProxy, []byte(requestBody), fasthttp.MethodGet, requestURI, header, time.Second*10)
	fmt.Printf("PP.GetEnvironment.requestURI=%v,requestBody=%v, string(body)=%v, statusCode=%v, err=%v\n", requestURI, requestBody, string(body), statusCode, err)
	if err != nil {
		return nil, err
	}

	if statusCode != fasthttp.StatusOK {
		return nil, fmt.Errorf("statusCode=%v", statusCode)
	}

	rsp := PPEnvironmentRsp{}
	err = helper.JsonUnmarshal(body, &rsp)
	if err != nil {
		return nil, err
	}

	ppEnv[node] = &rsp
	return &rsp, nil
}

type PPDataFeedsTotalsDailyRsp struct {
	Error       string                       `json:"error"`
	Description string                       `json:"description"`
	Data        []PPDataFeedsTotalsDailyData `json:"data"`
}

type PPDataFeedsTotalsDailyData struct {
	Currency            string  `json:"currency"`
	TotalRounds         int     `json:"totalRounds"`
	TotalFreeSpinRounds int     `json:"totalFreeSpinRounds"`
	TotalBet            float64 `json:"totalBet"`
	TotalWin            float64 `json:"totalWin"`
	TotalJackpot        float64 `json:"totalJackpot"`
	TotalPromo          float64 `json:"totalPromo"`
}

type PPGameRoundsData struct {
	PlayerID        string          `json:"playerID"`
	ExtPlayerID     string          `json:"extPlayerID"`
	GameID          string          `json:"gameID"`
	PlaySessionID   string          `json:"playSessionID"`
	ParentSessionID string          `json:"parentSessionID"`
	StartDate       string          `json:"startDate"`
	EndDate         string          `json:"endDate"`
	Status          string          `json:"status"`
	Type            string          `json:"type"`
	Bet             float64         `json:"bet"`
	Win             float64         `json:"win"`
	Currency        string          `json:"currency"`
	Jackpot         float64         `json:"jackpot"`
	BonusBet        float64         `json:"bonusBet,omitempty"`
	BonusWin        float64         `json:"bonusWin,omitempty"`
	Platform        string          `json:"platform,omitempty"`
	BonusCode       string          `json:"bonusCode,omitempty"`
	RoundDetails    string          `json:"roundDetails,omitempty"`
	Balance         string          `json:"balance,omitempty"`
	Start           int64           `json:"start"`
	End             int64           `json:"end"`
	BetAmount       decimal.Decimal `json:"betAmount"`
	WinAmount       decimal.Decimal `json:"winAmount"`
	NewAmount       decimal.Decimal `json:"newAmount"`
	JackpotAmount   decimal.Decimal `json:"jackpotAmount"`
}

// GetRecordFromProvider
// login=username&password=testKey&startDate=2018-05-21 00:00:00&endDate=2018-05-22 00:00:00&options=addTotalPromo
func (that ppWorker) GetRecordFromProvider(start, end time.Time, node int) (ReportData, error) {

	fmt.Println(start.Format(time.DateTime))
	fmt.Println(start.UTC().Format(time.DateTime))
	fmt.Println(start.In(LocGMT0).Format(time.DateTime))

	resp := ReportData{}
	environment, err := that.GetEnvironment(node)
	if err != nil {
		return ReportData{}, err
	}
	if len(environment.Environments) == 0 {
		return ReportData{}, nil
	}
	config := utils.GetPlatConfigByNode(node)

	for _, item := range environment.Environments {
		for _, dataType := range ppDataType {
			header := map[string]string{
				"Content-Type": "application/x-www-form-urlencoded",
			}
			if !strings.Contains(item.ApiDomain, "https") {
				item.ApiDomain = fmt.Sprintf("https://%v", item.ApiDomain)
			}
			requestURI := fmt.Sprintf("%s/IntegrationService/v3/DataFeeds/totals/daily/?login=%v&password=%v&startDate=%v&endDate=%v&dataType=%v&options=addTotalPromo", item.ApiDomain, config.PP.SecureLogin, config.PP.SecretKey, start.Format(time.DateTime), end.Format(time.DateTime), dataType)
			ppProxy.Dial = fasthttpproxy.FasthttpHTTPDialer(utils.Socket5)
			body, statusCode, err := helper.HttpProxyTimeout(ppProxy, nil, fasthttp.MethodGet, requestURI, header, time.Second*10)
			fmt.Printf("PP.GetRecordFromProvider.requestURI=%v, string(body)=%v, statusCode=%v, err=%v\n", requestURI, string(body), statusCode, err)
			if err != nil {
				return resp, err
			}

			if statusCode != fasthttp.StatusOK {
				return resp, fmt.Errorf("statusCode=%v", statusCode)
			}
			rsp := PPDataFeedsTotalsDailyRsp{}
			err = helper.JsonUnmarshal(body, &rsp)
			if err != nil {
				fmt.Printf("GetRecordFromProvider.JsonUnmarshal.err=%v\n", err)
				return resp, err
			}
			if rsp.Error != "0" {
				fmt.Printf("GetRecordFromProvider.rsp.Error.err=%v\n", err)
				return resp, fmt.Errorf("rsp=%v", string(body))
			}
			if len(rsp.Data) == 0 {
				fmt.Printf("GetRecordFromProvider.len(rsp.Data) == 0.err=%v\n", err)
				return resp, fmt.Errorf("rsp=%v", string(body))
			}
			resp.BetAmount = resp.BetAmount.Add(decimal.NewFromFloat(rsp.Data[0].TotalBet))
			resp.ValidBet = resp.ValidBet.Add(decimal.NewFromFloat(rsp.Data[0].TotalBet))
			totalWin := decimal.NewFromFloat(rsp.Data[0].TotalWin)
			totalPromo := decimal.NewFromFloat(rsp.Data[0].TotalPromo)
			totalJackpot := decimal.NewFromFloat(rsp.Data[0].TotalJackpot)
			resp.Payout = resp.Payout.Add(totalWin.Add(totalPromo).Add(totalJackpot))
			resp.NetAmount = resp.BetAmount.Sub(resp.Payout)

			resp.Count = resp.Count + int64(rsp.Data[0].TotalRounds)
		}
	}

	return resp, nil
}

func (that ppWorker) Resend(data *ReportData, start, end time.Time, node int) error {

	switch utils.Prefix {
	case "fbt", "fat":
	default:
		fmt.Printf("pgAdjust.Resend.NotAllowed %s\n", utils.Prefix)
		return nil
	}

	fmt.Println(start.Format(time.DateTime))
	fmt.Println(start.UTC().Format(time.DateTime))
	fmt.Println(start.In(LocShangHai).Format(time.DateTime))

	environment, err := that.GetEnvironment(node)
	if err != nil {
		return err
	}
	if len(environment.Environments) == 0 {
		return nil
	}
	config := utils.GetPlatConfigByNode(node)

	var providerRecords []*PPGameRoundsData
	for _, item := range environment.Environments {
		for _, dataType := range ppDataType {
			for t := start.Add(-time.Minute * 10).UnixMilli(); t <= end.Add(time.Minute*10).UnixMilli(); t += 60 * 10 * 1000 {
				header := map[string]string{
					"Content-Type": "application/x-www-form-urlencoded",
				}
				if !strings.Contains(item.ApiDomain, "https") {
					item.ApiDomain = fmt.Sprintf("https://%v", item.ApiDomain)
				}
				requestURI := fmt.Sprintf("%s/IntegrationService/v3/DataFeeds/gamerounds/finished/?login=%v&password=%v&timepoint=%v&dataType=%v&options=addTotalPromo", item.ApiDomain, config.PP.SecureLogin, config.PP.SecretKey, t, dataType)
				ppProxy.Dial = fasthttpproxy.FasthttpHTTPDialer(utils.Socket5)
				body, statusCode, err := helper.HttpProxyTimeout(ppProxy, nil, fasthttp.MethodGet, requestURI, header, time.Second*10)
				fmt.Printf("PP.Resend.requestURI=%v, statusCode=%v, err=%v\n", requestURI, statusCode, err)
				if err != nil {
					return err
				}

				if statusCode != fasthttp.StatusOK {
					return fmt.Errorf("statusCode=%v", statusCode)
				}
				{
					bReader := bufio.NewReader(bytes.NewReader(body))
					metaLine, _, err := bReader.ReadLine()
					if err != nil {
						if err != io.EOF {
							return err
						}
					}
					fmt.Printf("Skipped Metadata: %s\n", string(metaLine))
					reader := csv.NewReader(bReader)
					// reader.Comma = ';'

					h, err := reader.Read()
					if err != nil {
						fmt.Printf("Error reading CSV header: %v", err)
						fmt.Printf("PP.Resend.requestURI=%v, statusCode=%v, body=%v,err=%v\n", requestURI, statusCode, string(body), err)
						return err
					}
					fmt.Printf("CSV Header: %v\n", h)

					for {
						record, err := reader.Read()

						if err == io.EOF {
							break
						}
						if err != nil {
							fmt.Printf("Error reading CSV record: %v\n", err)
							continue
						}

						bet, err := decimal.NewFromString(record[9])
						if err != nil {
							fmt.Printf("bet.err=%v\n", err)
							continue
						}
						win, err := decimal.NewFromString(record[10])
						if err != nil {
							fmt.Printf("win.err=%v\n", err)
							continue
						}
						jackpot, err := decimal.NewFromString(record[12])
						if err != nil {
							fmt.Printf("jackpot.err=%v\n", err)
							continue
						}
						newRecord := PPGameRoundsData{
							PlayerID:        record[0],
							ExtPlayerID:     record[1],
							GameID:          record[2],
							PlaySessionID:   record[3],
							ParentSessionID: record[4],
							StartDate:       record[5],
							EndDate:         record[6],
							Status:          record[7],
							Type:            record[8],
							Bet:             bet.InexactFloat64(),
							BetAmount:       bet,
							Win:             win.InexactFloat64(),
							WinAmount:       win,
							Jackpot:         jackpot.InexactFloat64(),
							NewAmount:       win.Sub(bet),
							JackpotAmount:   jackpot,
							Currency:        record[11],
						}
						startDate, err := time.ParseInLocation(time.DateTime, newRecord.StartDate, time.UTC)
						if err != nil {
							return err
						}
						newRecord.Start = startDate.UnixMilli()
						endDate, err := time.ParseInLocation(time.DateTime, newRecord.EndDate, time.UTC)
						if err != nil {
							return err
						}
						newRecord.End = endDate.UnixMilli()
						if !(newRecord.BetAmount.IsZero() && newRecord.WinAmount.IsZero() && newRecord.JackpotAmount.IsZero()) && newRecord.End >= start.UnixMilli() && newRecord.End <= end.UnixMilli() {
							providerRecords = append(providerRecords, &newRecord)
							data.BetAmount = data.BetAmount.Add(newRecord.BetAmount)
							data.ValidBet = data.BetAmount
							data.Payout = data.Payout.Add(newRecord.WinAmount)
							data.NetAmount = data.Payout.Sub(data.BetAmount)
							data.Count++
						}
					}
				}
			}
		}
	}
	fmt.Printf("\nSuccessfully parsed %d records.\n", len(providerRecords))

	systemRecords, err := that.checkRecordFromDB(start, end, node)
	if err != nil {
		return err
	}
	fmt.Printf("providerRecords %d,systemRecords %d records.\n", len(providerRecords), len(systemRecords))

	onlyInProvider, onlyInSystem, err := that.CheckRecord(providerRecords, systemRecords)
	if err != nil {
		return err
	}

	fmt.Printf("Records only in provider: %d\n", len(onlyInProvider))
	for _, item := range onlyInProvider {
		marshal, _ := helper.JsonMarshal(item)
		fmt.Printf("Provider record: %v\n", string(marshal))
	}
	fmt.Printf("Records only in system: %d\n", len(onlyInSystem))
	for _, item := range onlyInSystem {
		fmt.Printf("System record: %v\n", item)
	}
	for _, record := range onlyInProvider {
		if record == nil {
			continue
		}
		err := that.ResendOne(record, node)
		if err != nil {
			fmt.Printf("ResendOne.err=%v\n", err)
		}
	}

	return nil
}

func (that ppWorker) ResendOne(record *PPGameRoundsData, node int) error {

	prefix := record.ExtPlayerID[:3]
	playerId := utils.ParsePlayerId(record.ExtPlayerID)
	m, err := utils.MemberFindOne(playerId)
	if err != nil || m.State != 0 {
		fmt.Println("SRMemberFindOne err", err, prefix, record.ExtPlayerID)
		return err
	}
	game, err := utils.CacheGameFindOne("pp", fmt.Sprintf("%v", record.GameID))
	if err != nil {
		fmt.Println("ppWorker.ResendOne.CacheGameFindOne err", err, record.GameID)
		return err
	}
	billNo := record.PlaySessionID
	betTime := record.Start
	betEndTime := record.End

	winAmount := record.WinAmount
	betAmount := record.BetAmount
	netAmount := winAmount.Sub(betAmount)
	domain, _ := utils.GetLoginDomain(m.Uid)
	gmr := modules.GameRecord{
		Id:             helper.GenId(),
		BillNoHash:     utils.Xxhash(billNo, 0),
		BillNo:         billNo,
		RoundId:        billNo,
		PlatformBillNo: billNo,
		Prefix:         prefix,
		PlatformId:     game.PlatformId,
		PlatformName:   game.PlatformName,
		PlayerName:     record.ExtPlayerID,
		Uid:            m.Uid,
		Username:       m.Username,
		ParentUid:      m.ParentUid,
		ParentName:     m.ParentName,
		Phone:          m.Phone,
		GameClass:      game.GameType,
		GameName:       game.EnName,
		GameCode:       game.GameId,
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

	payload, _ := helper.JsonMarshal(gmr)
	_, err = utils.StreamXAdd(topic, payload)
	if err != nil {
		fmt.Println("RocketPublish", err)
	}

	return nil
}

func (that ppWorker) checkRecordFromDB(start time.Time, end time.Time, node int) ([]string, error) {

	gameRecords := []string{}
	t := b.Table(utils.OrderDoris, "tbl_game_record").Debug()
	conds := []any{
		b.Gte("created_time", start.Add(-time.Hour*24*3).Format(time.DateTime)),
		b.Lt("created_time", end.Add(time.Hour*24*3).Format(time.DateTime)),
		b.Between("settle_time", start.UnixMilli(), end.UnixMilli()),
		b.Eq("node", node),
		b.Eq("platform_name", "pp"),
		b.Eq("state", 1),
	}
	_, err := t.Fields("bill_no").Where(conds...).SelectSQL(&gameRecords)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	return gameRecords, nil
}

type ppMark struct {
	SystemRecord   *string
	ProviderRecord *PPGameRoundsData
}

func (that ppWorker) CheckRecord(providerRecords []*PPGameRoundsData, systemRecords []string) ([]*PPGameRoundsData, []string, error) {

	m := map[string]ppMark{}
	for _, item := range providerRecords {
		m[item.PlaySessionID] = ppMark{
			ProviderRecord: item,
		}
	}
	for _, item := range systemRecords {
		data, ok := m[item]
		if ok {
			data.SystemRecord = &item
			m[item] = data
		} else {
			m[item] = ppMark{
				SystemRecord: &item,
			}
		}
	}

	onlyInProvider := []*PPGameRoundsData{}
	onlyInSystem := []string{}
	for _, mark := range m {
		if mark.ProviderRecord != nil && mark.SystemRecord == nil {
			onlyInProvider = append(onlyInProvider, mark.ProviderRecord)
		}
		if mark.SystemRecord != nil && mark.ProviderRecord == nil {
			onlyInSystem = append(onlyInSystem, *mark.SystemRecord)
		}
	}

	return onlyInProvider, onlyInSystem, nil
}
