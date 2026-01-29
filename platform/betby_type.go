package platform

import (
	"github.com/golang-jwt/jwt/v5"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	BetbySlot     = "407" //modules.WEMini
	BetbyType     = "4"   //modules.GameTypeMini
	BetbyGameName = "sportsbook"
	BetbyGameId   = "sportsbook"

	betbyGameIds = map[string]string{
		"sportsbook": BetbySlot,
		//"1/1":  BetbySlot,
		//"N/N":  BetbySlot,
		//"N/M":  BetbySlot,
		//"F/3":  BetbySlot,
		//"FS/3": BetbySlot,
		//"F/4":  BetbySlot,
		//"FS/4": BetbySlot,
		//"F/5":  BetbySlot,
		//"FS/5": BetbySlot,
		//"F/6":  BetbySlot,
		//"FS/6": BetbySlot,
		//"F/7":  BetbySlot,
		//"F/8":  BetbySlot,
	}
	betbyGameTypes = map[string]string{
		"sportsbook": BetbyType,
		//"1/1":  BetbyType,
		//"N/N":  BetbyType,
		//"N/M":  BetbyType,
		//"F/3":  BetbyType,
		//"FS/3": BetbyType,
		//"F/4":  BetbyType,
		//"FS/4": BetbyType,
		//"F/5":  BetbyType,
		//"FS/5": BetbyType,
		//"F/6":  BetbyType,
		//"FS/6": BetbyType,
		//"F/7":  BetbyType,
		//"F/8":  BetbyType,
	}
	betbyGameNames = map[string]string{
		"sportsbook": BetbyGameName,
		//"1/1":  "Single",
		//"N/N":  "Combo",
		//"N/M":  "System",
		//"F/3":  "Trixie",
		//"FS/3": "Patent",
		//"F/4":  "Yankee",
		//"FS/4": "Lucky 15",
		//"F/5":  "Canadian",
		//"FS/5": "Lucky 31",
		//"F/6":  "Heinz",
		//"FS/6": "Lucky 63",
		//"F/7":  "Super Heinz",
		//"F/8":  "Goliath",
	}
)

func ProcessBetbyStringType(input string) string {

	// 按斜杠分割字符串
	parts := strings.Split(input, "/")
	if len(parts) != 2 {
		return input // 如果不是两部分，原样返回
	}

	a, b := parts[0], parts[1]

	// 检查a和b是否都是数字
	aIsAllDigits := isAllDigitsBetby(a)
	bIsAllDigits := isAllDigitsBetby(b)

	if aIsAllDigits && bIsAllDigits {
		// 将字符串转换为数字进行比较
		aNum, _ := strconv.Atoi(a)
		bNum, _ := strconv.Atoi(b)

		if aNum == bNum {
			return "n/n"
		} else {
			return "n/m"
		}
	}

	// 如果a和b不都是数字，原样返回
	return input
}

// isAllDigits 检查字符串是否全部由数字组成
func isAllDigitsBetby(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return s != "" // 空字符串不算全数字
}

// FeatureFlags 表示Betby平台的功能特性标志
type FeatureFlags struct {
	IsCashoutAvailable      bool `json:"is_cashout_available"`
	IsMatchTrackerAvailable bool `json:"is_match_tracker_available"`
}

// BetbyClaims 定义Betby平台的JWT声明结构
type BetbyClaims struct {
	Issuer     string        `json:"iss"`                   // 品牌ID
	Subject    string        `json:"sub"`                   // 玩家唯一ID
	Name       string        `json:"name"`                  // 显示用户名
	JWTID      string        `json:"jti"`                   // JWT唯一ID
	Language   string        `json:"lang"`                  // 语言代码
	Currency   string        `json:"currency"`              // 货币代码
	OddsFormat string        `json:"odds_format,omitempty"` // 赔率格式（可选）
	FF         *FeatureFlags `json:"ff,omitempty"`          // 功能特性标志（可选）

	jwt.RegisteredClaims // 嵌入标准声明
}

// 创建BetbyClaims实例
func NewBetbyClaims(issuer, subject, name, jti, lang, currency string) *BetbyClaims {
	return &BetbyClaims{
		Issuer:   issuer,
		Subject:  subject,
		Name:     name,
		JWTID:    jti,
		Language: lang,
		Currency: currency,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // 24小时有效期
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}
}

// 设置功能特性标志
func (c *BetbyClaims) SetFeatureFlags(isCashoutAvailable, isMatchTrackerAvailable bool) {
	c.FF = &FeatureFlags{
		IsCashoutAvailable:      isCashoutAvailable,
		IsMatchTrackerAvailable: isMatchTrackerAvailable,
	}
}

// 设置赔率格式
func (c *BetbyClaims) SetOddsFormat(format string) {
	c.OddsFormat = format
}

// BetbyRequest 表示从Betby接收的请求结构
type BetbyRequest struct {
	Payload string `json:"payload"` // JWT令牌字符串
}

type BetbyBaseRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type BetbyPingRsp struct {
	TimeStamp int64 `json:"timestamp"`
}

type BetbyBetMakeRsp struct {
	Id                  string `json:"id"`
	ExtTransactionId    string `json:"ext_transaction_id"`
	ParentTransactionId string `json:"parent_transaction_id"`
	UserId              string `json:"user_id"`
	Operation           string `json:"operation"`
	Amount              int64  `json:"amount"`
	Currency            string `json:"currency"`
	Balance             int64  `json:"balance"`
	OperatorBonusAmount int64  `json:"operator_bonus_amount"`
}

type BetbyBetMakeReq struct {
	Amount                 int64               `json:"amount"`
	Currency               string              `json:"currency"`
	PlayerId               string              `json:"player_id"`
	SessionId              string              `json:"session_id"`
	BonusId                string              `json:"bonus_id"`
	BonusType              string              `json:"bonus_type"`
	Transaction            BetbyBetTransaction `json:"transaction"`
	BetSlip                BetbyBetSlip        `json:"betslip"`
	PotentialWin           int64               `json:"potential_win"`
	PotentialComboboostWin int64               `json:"potential_comboboost_win"`
}

type BetbyBetTransaction struct {
	Id                  string  `json:"id"`
	BetslipId           string  `json:"betslip_id"`
	PlayerId            string  `json:"player_id"`
	OperatorId          string  `json:"operator_id"`
	OperatorBrandId     string  `json:"operator_brand_id"`
	ExtPlayerId         string  `json:"ext_player_id"`
	Timestamp           float64 `json:"timestamp"`
	Amount              int64   `json:"amount"`
	Currency            string  `json:"currency"`
	CrossRateEuro       string  `json:"cross_rate_euro"`
	Operation           string  `json:"operation"`
	BonusId             string  `json:"bonus_id"`
	ParentTransactionId string  `json:"parent_transaction_id"`
}

type BetbyBetSlip struct {
	Id               string         `json:"id"`
	Timestamp        float64        `json:"timestamp"`
	PlayerId         string         `json:"player_id"`
	OperatorId       string         `json:"operator_id"`
	OperatorBrandId  string         `json:"operator_brand_id"`
	ExtPlayerId      string         `json:"ext_player_id"`
	Currency         string         `json:"currency"`
	Type             string         `json:"type"`
	Sum              int64          `json:"sum"`
	K                string         `json:"k"`
	IsQuickBet       bool           `json:"is_quick_bet"`
	AcceptOddsChange bool           `json:"accept_odds_change"`
	Bets             []BetbyBetItem `json:"bets"`
}

type BetbyBetItem struct {
	Id             string   `json:"id"`
	EventId        string   `json:"event_id"`
	SportId        string   `json:"sport_id"`
	TournamentId   string   `json:"tournament_id"`
	CategoryId     string   `json:"category_id"`
	Live           bool     `json:"live"`
	SportName      string   `json:"sport_name"`
	CategoryName   string   `json:"category_name"`
	TournamentName string   `json:"tournament_name"`
	CompetitorName []string `json:"competitor_name"`
	MarketName     string   `json:"market_name"`
	OutcomeName    string   `json:"outcome_name"`
	Scheduled      int64    `json:"scheduled"`
	Odds           string   `json:"odds"`
}

type BetbySelectionsItem struct {
	Id      string `json:"id"`
	EventId string `json:"event_id"`
	Status  string `json:"status"`
	Odds    string `json:"odds"`
}

type BetbyBetCommitRsp struct {
}

type BetbyBetCommitReq struct {
	BetTransactionId string `json:"bet_transaction_id"`
}

type BetbyBetSettlementRsp struct {
}

type BetbyBetSettlementReq struct {
	Status           string `json:"status"`
	BetTransactionId string `json:"bet_transaction_id"`
}

type BetbyBetCancelRsp struct {
	Id                  string `json:"id"`
	ExtTransactionId    string `json:"ext_transaction_id"`
	ParentTransactionId string `json:"parent_transaction_id"`
	UserId              string `json:"user_id"`
	Operation           string `json:"operation"`
	Amount              int64  `json:"amount"`
	Currency            string `json:"currency"`
	Balance             int64  `json:"balance"`
}

type BetbyBetCancelReq struct {
	BetTransactionId string              `json:"bet_transaction_id"`
	Reason           string              `json:"reason"`
	BonusId          string              `json:"bonus_id"`
	Transaction      BetbyBetTransaction `json:"transaction"`
}

type BetbyBetWinRsp struct {
	Id                  string `json:"id"`
	ExtTransactionId    string `json:"ext_transaction_id"`
	ParentTransactionId string `json:"parent_transaction_id"`
	UserId              string `json:"user_id"`
	Operation           string `json:"operation"`
	Amount              int64  `json:"amount"`
	Currency            string `json:"currency"`
	Balance             int64  `json:"balance"`
}

type BetbyBetWinReq struct {
	BetTransactionId     string                `json:"bet_transaction_id"`
	Amount               int64                 `json:"amount"`
	Currency             string                `json:"currency"`
	IsCashout            bool                  `json:"is_cashout"`
	Transaction          BetbyBetTransaction   `json:"transaction"`
	IsSnrLost            bool                  `json:"is_snr_lost"`
	Selections           []BetbySelectionsItem `json:"selections"`
	Odds                 string                `json:"odds"`
	BonusId              string                `json:"bonus_id"`
	BonusType            string                `json:"bonus_type"`
	ComboboostMultiplier string                `json:"comboboost_multiplier"`
}

type BetbyBetLostRsp struct {
	Id                  string `json:"id"`
	ExtTransactionId    string `json:"ext_transaction_id"`
	ParentTransactionId string `json:"parent_transaction_id"`
	UserId              string `json:"user_id"`
	Operation           string `json:"operation"`
	Balance             int64  `json:"balance"`
}

type BetbyBetLostReq struct {
	BetTransactionId string                `json:"bet_transaction_id"`
	Amount           int64                 `json:"amount"`
	Currency         string                `json:"currency"`
	Transaction      BetbyBetTransaction   `json:"transaction"`
	Selections       []BetbySelectionsItem `json:"selections"`
}

type BetbyBetDiscardRsp struct {
}

type BetbyBetDiscardReq struct {
	ExtPlayerId   string `json:"ext_player_id"`
	TransactionId string `json:"transaction_id"`
	Reason        string `json:"reason"`
}

type BetbyBetRollbackRsp struct {
	Id                  string `json:"id"`
	ExtTransactionId    string `json:"ext_transaction_id"`
	ParentTransactionId string `json:"parent_transaction_id"`
	UserId              string `json:"user_id"`
	Operation           string `json:"operation"`
	Amount              int64  `json:"amount"`
	Currency            string `json:"currency"`
	Balance             int64  `json:"balance"`
}

type BetbyBetRollbackReq struct {
	BetTransactionId    string              `json:"bet_transaction_id"`
	ParentTransactionId string              `json:"parent_transaction_id"`
	Transaction         BetbyBetTransaction `json:"transaction"`
}

type BetbyPlayerSegmentRsp struct {
}

type BetbyPlayerSegmentReq struct {
	BonusId          string `json:"bonus_id"`
	BonusType        string `json:"bonus_type"`
	PlayerId         string `json:"player_id"`
	PlayerName       string `json:"player_name"`
	ExternalPlayerId string `json:"external_player_id"`
	SegmentName      string `json:"segment_name"`
	SegmentCcf       string `json:"segment_ccf"`
}
