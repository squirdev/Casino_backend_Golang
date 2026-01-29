package platform

import "time"

var (
	ybGameTypes = map[string]string{
		//
		"3004": "3",
		"3006": "3",
		"3003": "3",
		"3005": "3",
		"3011": "3",
		"3008": "3",
		"3010": "3",
		"3009": "3",
		"3007": "3",
		"3002": "3",
		"3001": "3",
		//
		"4001": "4",
		"4002": "4",
		"4003": "4",
		//
		"2001": "2",
		//
		"1024": "1",
		"1005": "1",
		"1041": "1",
		"1001": "1",
		"1012": "1",
		"1016": "1",
		"1019": "1",
		"1003": "1",
		"1011": "1",
		"1026": "1",
		"1037": "1",
		"1018": "1",
		"1025": "1",
		"1040": "1",
		"1014": "1",
		"1010": "1",
		"1031": "1",
		"1004": "1",
		"1002": "1",
		"1008": "1",
		"1009": "1",
		"1013": "1",
		"1017": "1",
		"1032": "1",
		"1042": "1",
		"1039": "1",
		"1038": "1",
		"1015": "1",
		"1043": "1",
		"1062": "1",
		"1055": "1",
		"1054": "1",
		"1051": "1",
		"1046": "1",
		"1048": "1",
	}
	ybGNames = map[string]string{
		"3004": "atlantis",
		"3006": "beasty bingo",
		"3003": "bingo bingo",
		"3005": "bingo bonanza",
		"3011": "ez bingo",
		"3008": "heat bingo",
		"3010": "joy bingo",
		"3009": "lightning bingo",
		"3007": "money bingo",
		"3002": "open sesame",
		"3001": "win cai shen",
		"4001": "crazy color",
		"4002": "diamond mines",
		"4003": "money blast",
		"2001": "ocean phoenix",
		"1024": "boom boom marmot",
		"1005": "casino fantasy",
		"1041": "crazy money",
		"1001": "dragonova",
		"1012": "fa fa dragon",
		"1016": "fancy egypt",
		"1019": "fortune cat",
		"1003": "fortune treasure",
		"1011": "gladiator",
		"1026": "golden aztec",
		"1037": "golden aztec mega",
		"1018": "golden bunny",
		"1025": "king arthur gold",
		"1040": "lucky meow",
		"1014": "lucky star",
		"1010": "magic lamp",
		"1031": "mermaid slingo",
		"1004": "money horse",
		"1002": "power fortune",
		"1008": "power lion",
		"1009": "power mask",
		"1013": "rolling 7",
		"1017": "rolling fortune",
		"1032": "royal ace",
		"1042": "royal hunter",
		"1039": "sugar crush",
		"1038": "super egypt",
		"1015": "thor fortune",
		"1043": "zhao cai pao",
		"1062": "tiger boom",
		"1055": "sexy joker",
		"1054": "golden x ace",
		"1051": "dragon gems wheel",
		"1046": "dragon gems",
		"1048": "pirate legends",
	}
)

type YBLoginRsp struct {
	Status  string `json:"status"`
	Path    string `json:"path"`
	ErrText string `json:"err_text"`
}

type YBResponse struct {
	Status  string  `json:"status"`
	Balance float64 `json:"balance"`
	ErrText string  `json:"err_text"`
}

type YBBalance struct {
	Action   int    `json:"action"`
	Ts       int64  `json:"ts"`
	Uid      string `json:"uid"`
	Currency string `json:"currency"`
}

type YBBet struct {
	Action               int       `json:"action"`
	TS                   int64     `json:"ts"`
	TransferId           int64     `json:"transferId"`
	Uid                  string    `json:"uid"`
	GameSeqNo            int64     `json:"gameSeqNo"`
	GType                int       `json:"gType"`
	MType                int       `json:"mType"`
	GameDate             time.Time `json:"gameDate"`
	Currency             string    `json:"currency"`
	Bet                  float64   `json:"bet"`
	JackpotContribute    float64   `json:"jackpotContribute"`
	IsJoinMysteryJackpot bool      `json:"isJoinMysteryJackpot"`
	PlaySeq              int64     `json:"playSeq"`
}

type YBCancelBet struct {
	Action     int    `json:"action"`
	Ts         int64  `json:"ts"`
	TransferId int64  `json:"transferId"`
	Uid        string `json:"uid"`
	MType      int    `json:"mType"`
}

type YBSettle struct {
	JackpotWin           float64   `json:"jackpotWin"`
	JackpotContribute    float64   `json:"jackpotContribute"`
	Action               int       `json:"action"`
	TransferId           int64     `json:"transferId"`
	GameSeqNo            int64     `json:"gameSeqNo"`
	Uid                  string    `json:"uid"`
	GType                int       `json:"gType"`
	MType                int       `json:"mType"`
	ReportDate           time.Time `json:"reportDate"`
	GameDate             time.Time `json:"gameDate"`
	Bet                  float64   `json:"bet"`
	Win                  float64   `json:"win"`
	NetWin               float64   `json:"netWin"`
	Currency             string    `json:"currency"`
	LastModifyTime       time.Time `json:"lastModifyTime"`
	IsJoinMysteryJackpot bool      `json:"isJoinMysteryJackpot"`
	HasFreeGame          int       `json:"hasFreeGame"`
	HasBonusGame         int       `json:"hasBonusGame"`
	IsBuyFeature         bool      `json:"isBuyFeature"`
	Ts                   int64     `json:"ts"`
}

type YBBetNSettle struct {
	RoomType             int       `json:"roomType"`
	TotalBet             float64   `json:"totalBet"`
	TotalWin             float64   `json:"totalWin"`
	ReqBet               float64   `json:"reqBet"`
	OfflineSettle        bool      `json:"offlineSettle"`
	Action               int       `json:"action"`
	TransferId           int64     `json:"transferId"`
	GameSeqNo            int64     `json:"gameSeqNo"`
	Uid                  string    `json:"uid"`
	GType                int       `json:"gType"`
	MType                int       `json:"mType"`
	ReportDate           time.Time `json:"reportDate"`
	GameDate             time.Time `json:"gameDate"`
	NetWin               float64   `json:"netWin"`
	Currency             string    `json:"currency"`
	LastModifyTime       time.Time `json:"lastModifyTime"`
	IsJoinMysteryJackpot bool      `json:"isJoinMysteryJackpot"`
	IsBuyFeature         bool      `json:"isBuyFeature"`
	Ts                   int64     `json:"ts"`
}
