package summary

import (
	"errors"
	"fmt"
	"game/utils"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/valyala/fasthttp"
)

type geminiWorker struct {
}

func (that geminiWorker) Execute(args []string) error {

	tm := time.Now().UTC()
	switch args[0] {
	case "hour":
		start := tm.Add(-time.Hour * 2)
		end := tm.Add(-time.Hour * 1)
		// 不同币种单独拉取
		err := that.execute(start, end)
		if err != nil {
			fmt.Println("gemini拉单", err)
		}
	case "day":
		start := tm.Add(-time.Hour * 48)
		end := tm.Add(-time.Hour * 24)
		// 不同币种单独拉取
		err := that.execute(start, end)
		if err != nil {
			fmt.Println("gemini拉单", err)
		}
	}
	return nil
}

type GeminiPage struct {
	Current int `json:"current"`
	Total   int `json:"total"`
}

type GeminiSummaryData struct {
	Provider    string `json:"provider"`
	Category    string `json:"category"`
	BetCount    int    `json:"bet_count"`
	BetAmount   string `json:"bet_amount"`
	ValidAmount string `json:"valid_amount"`
	NetIncome   string `json:"net_income"`
	Channel     string `json:"channel"`
	Player      string `json:"player"`
}

type GeminiSummaryRsp struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Page    GeminiPage          `json:"page"`
	Data    []GeminiSummaryData `json:"data"`
}

// 抓取特定时间内的投注历史记录
func (that geminiWorker) execute(start time.Time, end time.Time) error {
	startTime := start.UTC().Format("06010215")

	//summary := Report{
	//	Name:     "hour report - gemini",
	//	Start:    start.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format("06-01-02 15"),
	//	End:      end.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format("06-01-02 15"),
	//	Provider: ReportData{},
	//	System:   ReportData{},
	//}

	page := 0
	for {
		page += 1
		requestURI := fmt.Sprintf("%s/v5/%s/summary/hourly_bet/%v+1h?page=%v&locale=en", utils.PlatConfig.GEMINI.API, utils.PlatConfig.GEMINI.AgentID, startTime, page)
		headers := map[string]string{
			"Content-Type":  "application/json",
			"Authorization": fmt.Sprintf("Bearer %s", utils.PlatConfig.GEMINI.AgentKey),
		}
		statusCode, body, err := utils.HttpGetHeaderWithPushLog("gemini Pull", "gemini", requestURI, headers)
		fmt.Printf("geminiGetTransactionByTxTime.requestURI=%v, statusCode=%v,body=%v,err=%v\n", requestURI, statusCode, string(body), err)
		if err != nil {
			return err
		}
		if statusCode != fasthttp.StatusOK {
			return errors.New("statusCode")
		}
		rsp := GeminiSummaryRsp{}
		err = helper.JsonUnmarshal(body, &rsp)
		if err != nil {
			fmt.Println("geminiGetTransactionByTxTime.JsonUnmarshal.error", err)
			return err
		}
		if rsp.Page.Current == rsp.Page.Total {
			fmt.Println("there is no more data")
			break
		}
	}

	//marshal, _ := json.MarshalIndent(summary, "", "  ")
	//utils.TgSend(string(marshal))
	return nil
}
