package summary

import "github.com/shopspring/decimal"

type Report struct {
	Name     string     `json:"name"`
	Start    string     `json:"start"`
	End      string     `json:"end"`
	Provider ReportData `json:"provider"`
	System   ReportData `json:"system"`
}

type ReportData struct {
	BetAmount decimal.Decimal `json:"bet"`
	ValidBet  decimal.Decimal `json:"valid_bet"`
	Payout    decimal.Decimal `json:"payout"`
	NetAmount decimal.Decimal `json:"net_amount"`
	Count     int64           `json:"count"`
}

type ReportSummary struct {
	ID               string `borm:"id" json:"id"`                                 // 主键
	PlatformName     string `borm:"platform_name" json:"platform_name"`           // 平台
	Day              string `borm:"day" json:"day"`                               // 执行日期
	Hour             int    `borm:"hour" json:"hour"`                             // 执行时段小时
	Node             int    `borm:"node" json:"node"`                             // 节点
	SystemBet        string `borm:"system_bet" json:"system_bet"`                 // 下注
	SystemValidBet   string `borm:"system_valid_bet" json:"system_valid_bet"`     // 有效下注
	SystemGgr        string `borm:"system_ggr" json:"system_ggr"`                 // ggr
	SystemCount      int64  `borm:"system_count" json:"system_count"`             // 数量
	ProviderBet      string `borm:"provider_bet" json:"provider_bet"`             // 厂商下注
	ProviderValidBet string `borm:"provider_valid_bet" json:"provider_valid_bet"` // 厂商有效下注
	ProviderGgr      string `borm:"provider_ggr" json:"provider_ggr"`             // 厂商ggr
	ProviderCount    int64  `borm:"provider_count" json:"provider_count"`         // 厂商数量
	DifBet           string `borm:"dif_bet" json:"dif_bet"`                       // 下注差异
	DifValidBet      string `borm:"dif_valid_bet" json:"dif_valid_bet"`           // 有效下注差异
	DifGgr           string `borm:"dif_ggr" json:"dif_ggr"`                       // ggr差异
	DifCount         int64  `borm:"dif_count" json:"dif_count"`                   // 数量差异
	Start            int64  `borm:"start" json:"start"`                           // 开始时间
	End              int64  `borm:"end" json:"end"`                               // 结束时间
	CreatedAt        int64  `borm:"created_at" json:"created_at"`                 // 执行时间
	UpdatedAt        int64  `borm:"updated_at" json:"updated_at"`                 // 更新时间
}

type OrderSummary struct {
	BetAmount string `json:"bet" borm:"SUM(bet_amount)"`
	ValidBet  string `json:"valid_bet" borm:"SUM(valid_bet_amount)"`
	NetAmount string `json:"net_amount" borm:"SUM(net_amount)"`
	Count     int64  `json:"count" borm:"COUNT(*)"`
}
