package platform

import (
	"game/modules"
)

var (
	funkyGameName = map[string]string{
		"1902617": "Seven Blazing Classic",
		"1902612": "CaiShenBaoXi",
		"1902611": "Clover Coin Combo",
		"192610":  "Sweet Bombs",
		"190267":  "Treasure Dragon",
		"190268":  "Three Brave Piggies",
		"190269":  "Sugar High",
		"880263":  "Rage Of Olympus",
		"190266":  "Haunted Spirit",
		"190265":  "Buffalo Rage",
		"880262":  "Aloha Fruityways",
		"190264":  "Golden Mahjong Deluxe",
		"1902616": "Seven Blazing Hold and Spin ",
		"190262":  "Aloha Fruit Punch",
		"190261":  "Sexy Blink",
		"880261":  "Golden Koi Rise",
		"8802638": "Sparta2",
		"60261":   "Poseidon 777",
		"10262":   "Caishens Fortune",
		"102626":  "Golden Mahjong",
		"10266":   "FaFaFa",
		"102622":  "5 Dragons Legend",
		"102618":  "Eros",
		"102614":  "FaFaFa2",
		"102617":  "Ji Ji Ji",
		"102611":  "Sparta",
		"10261":   "Golden Dynasty",
		"102635":  "Roma",
		"102636":  "White Tiger",
		"102637":  "Racing King",
		"102624":  "Boy Kings Treasure",
		"102633":  "Taj Mahal",
		"10264":   "Thunder Feng Shen",
		"10269":   "Peony Beauty",
		"102613":  "Fortune Goddess",
		"10263":   "LuBu",
		"10265":   "Huga",
		"102632":  "Bonus Bear",
		"102623":  "Monkey King",
		"102615":  "Southern Queen",
		"10267":   "ShuiHuHeroes",
		"10268":   "Hawaii",
		"102612":  "Poker Slam",
		"102627":  "Book Of Maya",
		"102616":  "Legend Of Egypt",
		"102628":  "Ice Land",
		"102631":  "Alice",
		"102634":  "Thai Paradise",
		//棋牌
		"60252":  "Bingo Bang Bang",
		"602855": "7 Up Down",
		"602813": "Football Strike",
		"60278":  "Happy Hour Fruit Slot",
		"602838": "Virtual DominoQQ",
		"602825": "Basketball Strike",
		"602835": "Speed Lotto",
		"602719": "Baccarat VVIP",
		"602848": "Speed Blackjack",
		"60271":  "Thunder Blackjack",
		"60275":  "Thunder Dice",
		"602840": "Virtual Tiger Baccarat",
		"602821": "Virtual Baccarat",
		"602830": "Virtual Roulette",
		"602824": "Baccarat Babes",
		"602816": "Lucky Wheel",
		"602833": "Bau Cua",
		"602829": "Virtual SicBo",
		"602841": "Virtual Dragon Bonus Baccarat",
		"602843": "Royal Tiger Baccarat",
		"602819": "Fish Prawn Crab",
		"602832": "Tai Xiu",
		"602822": "Caribbean Saga",
		"602831": "Thai HiLo",
		"602826": "FanTan",
		"602834": "Football Fever",
		"602837": "Belangkai",
	}
	funkyGamePids = map[string]string{
		"1902617": modules.FunkySlot,
		"1902612": modules.FunkySlot,
		"1902611": modules.FunkySlot,
		"192610":  modules.FunkySlot,
		"190267":  modules.FunkySlot,
		"190268":  modules.FunkySlot,
		"190269":  modules.FunkySlot,
		"880263":  modules.FunkySlot,
		"190266":  modules.FunkySlot,
		"190265":  modules.FunkySlot,
		"880262":  modules.FunkySlot,
		"190264":  modules.FunkySlot,
		"1902616": modules.FunkySlot,
		"190262":  modules.FunkySlot,
		"190261":  modules.FunkySlot,
		"880261":  modules.FunkySlot,
		"8802638": modules.FunkySlot,
		"60261":   modules.FunkySlot,
		"10262":   modules.FunkySlot,
		"102626":  modules.FunkySlot,
		"10266":   modules.FunkySlot,
		"102622":  modules.FunkySlot,
		"102618":  modules.FunkySlot,
		"102614":  modules.FunkySlot,
		"102617":  modules.FunkySlot,
		"102611":  modules.FunkySlot,
		"10261":   modules.FunkySlot,
		"102635":  modules.FunkySlot,
		"102636":  modules.FunkySlot,
		"102637":  modules.FunkySlot,
		"102624":  modules.FunkySlot,
		"102633":  modules.FunkySlot,
		"10264":   modules.FunkySlot,
		"10269":   modules.FunkySlot,
		"102613":  modules.FunkySlot,
		"10263":   modules.FunkySlot,
		"10265":   modules.FunkySlot,
		"102632":  modules.FunkySlot,
		"102623":  modules.FunkySlot,
		"102615":  modules.FunkySlot,
		"10267":   modules.FunkySlot,
		"10268":   modules.FunkySlot,
		"102612":  modules.FunkySlot,
		"102627":  modules.FunkySlot,
		"102616":  modules.FunkySlot,
		"102628":  modules.FunkySlot,
		"102631":  modules.FunkySlot,
		"102634":  modules.FunkySlot,
		//棋牌
		"60252":  modules.FunkyPoker,
		"602855": modules.FunkyPoker,
		"602813": modules.FunkyPoker,
		"60278":  modules.FunkyPoker,
		"602838": modules.FunkyPoker,
		"602825": modules.FunkyPoker,
		"602835": modules.FunkyPoker,
		"602719": modules.FunkyPoker,
		"602848": modules.FunkyPoker,
		"60271":  modules.FunkyPoker,
		"60275":  modules.FunkyPoker,
		"602840": modules.FunkyPoker,
		"602821": modules.FunkyPoker,
		"602830": modules.FunkyPoker,
		"602824": modules.FunkyPoker,
		"602816": modules.FunkyPoker,
		"602833": modules.FunkyPoker,
		"602829": modules.FunkyPoker,
		"602841": modules.FunkyPoker,
		"602843": modules.FunkyPoker,
		"602819": modules.FunkyPoker,
		"602832": modules.FunkyPoker,
		"602822": modules.FunkyPoker,
		"602831": modules.FunkyPoker,
		"602826": modules.FunkyPoker,
		"602834": modules.FunkyPoker,
		"602837": modules.FunkyPoker,
	}
)

type FunkyLaunchData struct {
	GameURL string `json:"gameUrl"`
	Token   string `json:"token"`
	Lang    string `json:"lang"`
}

type FunkyLaunchResponse struct {
	ErrorCode    int             `json:"errorCode"`
	ErrorMessage string          `json:"errorMessage"`
	Data         FunkyLaunchData `json:"data"`
}

// 基础响应结构
type FunkyResponse struct {
	ErrorCode    int         `json:"errorCode"`
	ErrorMessage string      `json:"errorMessage"`
	Data         interface{} `json:"data"`
}

// 获取余额请求
type FunkyBalanceRequest struct {
	PlayerId  string `json:"playerId"`
	SessionId string `json:"sessionId"`
}

// 获取余额回复
type FunkyBalanceData struct {
	Balance float64 `json:"balance"`
}

// 校验请求
type FunkyCheckRequest struct {
	PlayerId     string `json:"playerId"`
	Id           string `json:"id"`
	SessionId    string `json:"sessionId"`
	GameCode     string `json:"gameCode"`
	GameProvider string `json:"gameProvider"`
}

type FunkyCheckData struct {
	Stake         float64 `json:"stake"`
	WinAmount     float64 `json:"winAmount"`
	Status        string  `json:"status"`
	StatementDate string  `json:"statementDate"`
}

// 下注请求
type FunkyPlaceBetRequest struct {
	SessionID string              `json:"sessionId"`
	PlayerIP  string              `json:"playerIp"`
	PlayerID  string              `json:"playerId"`
	Bet       FunkyPlaceBetstruct `json:"bet"`
}

type FunkyPlaceBetstruct struct {
	GameCode     string  `json:"gameCode"`
	GameProvider string  `json:"gameProvider"`
	Stake        float64 `json:"stake"`
	RefNo        string  `json:"refNo"`
	VoucherID    string  `json:"voucherId"`
}

// 派彩请求
type FunkySettleRequest struct {
	RefNo        string         `json:"refNo"`
	SessionID    string         `json:"sessionId"`
	BetResultReq FunkyBetResult `json:"betResultReq"`
}

type FunkyBetResult struct {
	WinAmount       float64 `json:"winAmount"`
	Stake           float64 `json:"stake"`
	EffectiveStake  float64 `json:"effectiveStake"`
	PlayerID        string  `json:"playerId"`
	GameCode        string  `json:"gameCode"`
	VoucherID       string  `json:"voucherId"`
	FreeSpinMainBet string  `json:"freeSpinMainBet"`
}

type FunkySettleBetData struct {
	RefNo         string  `json:"refNo"`
	Balance       float64 `json:"balance"`
	PlayerId      string  `json:"playerId"`
	Currency      string  `json:"currency"`
	StatementDate string  `json:"statementDate"`
}

// 取消请求
type FunkyCancelRequest struct {
	PlayerId     string `json:"playerId"`
	RefNo        string `json:"refNo"`
	SessionId    string `json:"sessionId"`
	GameCode     string `json:"gameCode"`
	GameProvider string `json:"gameProvider"`
}

type FunkyCancelData struct {
	RefNo string `json:"refNo"`
}
