package summary

import (
	"time"
)

var (
	pgLoc = time.FixedZone("UTC", 8*3600)
)

type pgErrorField struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type PgReportData struct {
	TotalCollapseSpinCount                     int     `json:"totalCollapseSpinCount"`
	TotalCollapseFreeSpinCount                 int     `json:"totalCollapseFreeSpinCount"`
	Currency                                   string  `json:"currency"`
	TotalRowCount                              int     `json:"totalRowCount"`
	TotalGames                                 int     `json:"totalGames"`
	TotalHands                                 int     `json:"totalHands"`
	TotalBetAmountConverted                    float64 `json:"totalBetAmountConverted"`
	TotalWinLossAmountConverted                float64 `json:"totalWinLossAmountConverted"`
	TotalCompanyWinLossAmountConverted         float64 `json:"totalCompanyWinLossAmountConverted"`
	TotalJackpotRtpContributionAmountConverted float64 `json:"totalJackpotRtpContributionAmountConverted"`
	TotalJackpotContributionAmountConverted    float64 `json:"totalJackpotContributionAmountConverted"`
	TotalJackpotWinAmountConverted             float64 `json:"totalJackpotWinAmountConverted"`
	TotalBetAmount                             float64 `json:"totalBetAmount"`
	TotalWinLossAmount                         float64 `json:"totalWinLossAmount"`
	TotalCompanyWinLossAmount                  float64 `json:"totalCompanyWinLossAmount"`
	TotalJackpotRtpContributionAmount          float64 `json:"totalJackpotRtpContributionAmount"`
	TotalJackpotContributionAmount             float64 `json:"totalJackpotContributionAmount"`
	TotalJackpotWinAmount                      float64 `json:"totalJackpotWinAmount"`
}

type PgReportResp struct {
	Data  []PgReportData `json:"data"`
	Error interface{}    `json:"error"`
}

type pgTransaction struct {
	BetID                        int64   `json:"betId"`
	ParentBetID                  int64   `json:"parentBetId"`
	PlayerName                   string  `json:"playerName"`
	Currency                     string  `json:"currency"`
	GameID                       int     `json:"gameId"`
	Platform                     int     `json:"platform"`
	BetType                      int     `json:"betType"`
	TransactionType              int     `json:"transactionType"`
	BetAmount                    float64 `json:"betAmount"`
	WinAmount                    float64 `json:"winAmount"`
	JackpotRtpContributionAmount float64 `json:"jackpotRtpContributionAmount"`
	JackpotContributionAmount    float64 `json:"jackpotContributionAmount"`
	JackpotWinAmount             float64 `json:"jackpotWinAmount"`
	BalanceBefore                float64 `json:"balanceBefore"`
	BalanceAfter                 float64 `json:"balanceAfter"`
	HandsStatus                  int     `json:"handsStatus"`
	RowVersion                   int64   `json:"rowVersion"`
	BetTime                      int64   `json:"betTime"`
	BetEndTime                   int64   `json:"betEndTime"`
	IsFeatureBuy                 bool    `json:"isFeatureBuy"`
}

// 游戏结果
type pgResults struct {
	BetID            string `json:"betId"`            // 交易单号
	BetAmount        string `json:"betAmount"`        // 投注
	WinAmount        string `json:"winAmount"`        // 盈利
	BalanceAfter     string `json:"balanceAfter"`     // 余额
	IsFeatureBuy     bool   `json:"isFeatureBuy"`     // True：奖金游戏 False：普通旋转
	BetSize          string `json:"betSize"`          // 投注大小
	BetMultiple      string `json:"BetMultiple"`      // 投注倍数
	GameImg          string `json:"gameImg"`          // 游戏图片
	WinningSituation string `json:"winningSituation"` // 赢奖情况
}

type pgUnfinishedTransactions struct {
	Data  []pgUnfinishedTransaction `json:"data"`
	Error interface{}               `json:"error"`
}

type pgUnfinishedTransaction struct {
	ParentBetId                  int64   `json:"parentBetId"`
	GameId                       int     `json:"gameId"`
	TransactionType              int     `json:"transactionType"`
	Platform                     int     `json:"platform"`
	Currency                     string  `json:"currency"`
	BetAmount                    float64 `json:"betAmount"`
	WinAmount                    float64 `json:"winAmount"`
	JackpotRtpContributionAmount float64 `json:"jackpotRtpContributionAmount"`
	JackpotContributionAmount    float64 `json:"jackpotContributionAmount"`
	BalanceBefore                float64 `json:"balanceBefore"`
	BalanceAfter                 float64 `json:"balanceAfter"`
	HandStartTime                int64   `json:"handStartTime"`
	HandEndTime                  int64   `json:"handEndTime"`
}

// 获取玩家未完成的投注的請求參數
type pgUserUnfinishedReq struct {
	OperatorToken string `json:"operator_token"`
	SecretKey     string `json:"secret_key"`
	PlayerName    string `json:"player_name"`
	FromTime      string `json:"from_time"`
	ToTime        string `json:"to_time"`
	GameIds       string `json:"game_ids"`
	Timezone      int    `json:"time_zone"`
}

type pgTransactions struct {
	Data  []pgTransaction `json:"data"`
	Error interface{}     `json:"error"`
}
