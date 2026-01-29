package platform

import (
	"game/modules"
	"time"
)

var (
	SexyLoc      = time.FixedZone("GMT", 7*3600)
	SexyFormat   = "2006-01-02T15:04:05.999+07:00"
	SexyGameType = map[string]string{
		"SEXYBCRT": modules.GameTypeCasino,
	}
	SexyPlatformPID = map[string]string{
		"SEXYBCRT": modules.Sexy,
	}
	SexyAPIName = map[string]string{
		"SEXYBCRT": "sexy",
	}
	sexyBaccaratBetTypes = map[string]string{
		"Banker":                             "庄",
		"Player":                             "闲",
		"Tie":                                "和",
		"BankerPair":                         "庄对",
		"PlayerPair":                         "闲对",
		"BankerBonus":                        "庄龙宝",
		"PlayerBonus":                        "闲龙宝",
		"Banker Insurance (P First 2 cards)": "庄保险 (闲补牌前)",
		"Banker Insurance (P 3 cards)":       "庄保险 (闲补牌后)",
		"Player Insurance (P First 2 cards)": "闲保险 (闲补牌前)",
		"Player Insurance (P 3 cards)":       "闲保险 (闲补牌后)",
		"Big":                                "大",
		"Small":                              "小",
		"NoCommBanker":                       "免佣庄",
		"SuperSix":                           "超級六",
		"Phoenix":                            "完美对子(Perfect pair)",
		"Turtle":                             "任意对子(Any pair)",
	}
	sexyDragonTigerBetTypes = map[string]string{
		"Tiger":  "虎",
		"Dragon": "龙",
		"Tie":    "和",
	}
	sexyExtraSicboBetTypes = map[string]string{
		"AnyTriple":  "全围",
		"Odd":        "单",
		"Even":       "双",
		"Small":      "小",
		"Big":        "大",
		"Sum 4":      "和值 4",
		"Sum 5":      "和值 5",
		"Sum 6":      "和值 6",
		"Sum 7":      "和值 7",
		"Sum 8":      "和值 8",
		"Sum 9":      "和值 9",
		"Sum 10":     "和值 10",
		"Sum 11":     "和值 11",
		"Sum 12":     "和值 12",
		"Sum 13":     "和值 13",
		"Sum 14":     "和值 14",
		"Sum 15":     "和值 15",
		"Sum 16":     "和值 16",
		"Sum 17":     "和值 17",
		"Triple 1":   "围 1",
		"Triple 2":   "围 2",
		"Triple 3":   "围 3",
		"Triple 4":   "围 4",
		"Triple 5":   "围 5",
		"Triple 6":   "围 6",
		"Double 1":   "对子 1",
		"Double 2":   "对子 2",
		"Double 3":   "对子 3",
		"Double 4":   "对子 4",
		"Double 5":   "对子 5",
		"Double 6":   "对子 6",
		"Combine 12": "组合 12",
		"Combine 13": "组合 13",
		"Combine 14": "组合 14",
		"Combine 15": "组合 15",
		"Combine 16": "组合 16",
		"Combine 23": "组合 23",
		"Combine 24": "组合 24",
		"Combine 25": "组合 25",
		"Combine 26": "组合 26",
		"Combine 34": "组合 34",
		"Combine 35": "组合 35",
		"Combine 36": "组合 36",
		"Combine 45": "组合 45",
		"Combine 46": "组合 46",
		"Combine 56": "组合 56",
		"Single 1":   "单点 1",
		"Single 2":   "单点 2",
		"Single 3":   "单点 3",
		"Single 4":   "单点 4",
		"Single 5":   "单点 5",
		"Single 6":   "单点 6",
	}
	sexyRouletteBetTypes = map[string]string{
		"Big":                    "大",
		"Small":                  "小",
		"Odd":                    "单",
		"Even":                   "双",
		"Red":                    "红",
		"Black":                  "黑",
		"Column 1st":             "列一",
		"Column 2nd":             "列二",
		"Column 3rd":             "列三",
		"Dozen 1st":              "打一",
		"Dozen 2nd":              "打二",
		"Dozen 3rd":              "打三",
		"Four Numbers 0,1,2,3":   "四数 0,1,2,3",
		"Triangle 0,1,2":         "三注 0,1,2",
		"Triangle 0,2,3":         "三注 0,2,3",
		"Direct 0":               "单注 0",
		"Direct 1":               "单注 1",
		"Direct 2":               "单注 2",
		"Direct 3":               "单注 3",
		"Direct 4":               "单注 4",
		"Direct 5":               "单注 5",
		"Direct 6":               "单注 6",
		"Direct 7":               "单注 7",
		"Direct 8":               "单注 8",
		"Direct 9":               "单注 9",
		"Direct 10":              "单注 10",
		"Direct 11":              "单注 11",
		"Direct 12":              "单注 12",
		"Direct 13":              "单注 13",
		"Direct 14":              "单注 14",
		"Direct 15":              "单注 15",
		"Direct 16":              "单注 16",
		"Direct 17":              "单注 17",
		"Direct 18":              "单注 18",
		"Direct 19":              "单注 19",
		"Direct 20":              "单注 20",
		"Direct 21":              "单注 21",
		"Direct 22":              "单注 22",
		"Direct 23":              "单注 23",
		"Direct 24":              "单注 24",
		"Direct 25":              "单注 25",
		"Direct 26":              "单注 26",
		"Direct 27":              "单注 27",
		"Direct 28":              "单注 28",
		"Direct 29":              "单注 29",
		"Direct 30":              "单注 30",
		"Direct 31":              "单注 31",
		"Direct 32":              "单注 32",
		"Direct 33":              "单注 33",
		"Direct 34":              "单注 34",
		"Direct 35":              "单注 35",
		"Direct 36":              "单注 36",
		"Separate 0,1":           "分注 0,1",
		"Separate 0,2":           "分注 0,2",
		"Separate 0,3":           "分注 0,3",
		"Separate 1,2":           "分注 1,2",
		"Separate 1,4":           "分注 1,4",
		"Separate 2,3":           "分注 2,3",
		"Separate 2,5":           "分注 2,5",
		"Separate 3,6":           "分注 3,6",
		"Separate 4,5":           "分注 4,5",
		"Separate 4,7":           "分注 4,7",
		"Separate 5,6":           "分注 5,6",
		"Separate 5,8":           "分注 5,8",
		"Separate 6,9":           "分注 6,9",
		"Separate 7,10":          "分注 7,10",
		"Separate 7,8":           "分注 7,8",
		"Separate 8,11":          "分注 8,11",
		"Separate 8,9":           "分注 8,9",
		"Separate 9,12":          "分注 9,12",
		"Separate 10,11":         "分注 10,11",
		"Separate 10,13":         "分注 10,13",
		"Separate 11,12":         "分注 11,12",
		"Separate 11,14":         "分注 11,14",
		"Separate 12,15":         "分注 12,15",
		"Separate 13,14":         "分注 13,14",
		"Separate 13,16":         "分注 13,16",
		"Separate 14,15":         "分注 14,15",
		"Separate 14,17":         "分注 14,17",
		"Separate 15,18":         "分注 15,18",
		"Separate 16,17":         "分注 16,17",
		"Separate 16,19":         "分注 16,19",
		"Separate 17,18":         "分注 17,18",
		"Separate 17,20":         "分注 17,20",
		"Separate 18,21":         "分注 18,21",
		"Separate 19,20":         "分注 19,20",
		"Separate 19,22":         "分注 19,22",
		"Separate 20,21":         "分注 20,21",
		"Separate 20,23":         "分注 20,23",
		"Separate 21,24":         "分注 21,24",
		"Separate 22,23":         "分注 22,23",
		"Separate 22,25":         "分注 22,25",
		"Separate 23,24":         "分注 23,24",
		"Separate 23,26":         "分注 23,26",
		"Separate 24,27":         "分注 24,27",
		"Separate 25,26":         "分注 25,26",
		"Separate 25,28":         "分注 25,28",
		"Separate 26,27":         "分注 26,27",
		"Separate 26,29":         "分注 26,29",
		"Separate 27,30":         "分注 27,30",
		"Separate 28,29":         "分注 28,29",
		"Separate 28,31":         "分注 28,31",
		"Separate 29,30":         "分注 29,30",
		"Separate 29,32":         "分注 29,32",
		"Separate 30,33":         "分注 30,33",
		"Separate 31,32":         "分注 31,32",
		"Separate 31,34":         "分注 31,34",
		"Separate 32,33":         "分注 32,33",
		"Separate 32,35":         "分注 32,35",
		"Separate 33,36":         "分注 33,36",
		"Separate 34,35":         "分注 34,35",
		"Separate 35,36":         "分注 35,36",
		"Street 1,2,3":           "街注 1,2,3",
		"Street 4,5,6":           "街注 4,5,6",
		"Street 7,8,9":           "街注 7,8,9",
		"Street 10,11,12":        "街注 10,11,12",
		"Street 13,14,15":        "街注 13,14,15",
		"Street 16,17,18":        "街注 16,17,18",
		"Street 19,20,21":        "街注 19,20,21",
		"Street 22,23,24":        "街注 22,23,24",
		"Street 25,26,27":        "街注 25,26,27",
		"Street 28,29,30":        "街注 28,29,30",
		"Street 31,32,33":        "街注 31,32,33",
		"Street 34,35,36":        "街注 34,35,36",
		"Corner 1,2,4,5":         "角注 1,2,4,5",
		"Corner 2,3,5,6":         "角注 2,3,5,6",
		"Corner 4,5,7,8":         "角注 4,5,7,8",
		"Corner 5,6,8,9":         "角注 5,6,8,9",
		"Corner 7,8,10,11":       "角注 7,8,10,11",
		"Corner 8,9,11,12":       "角注 8,9,11,12",
		"Corner 10,11,13,14":     "角注 10,11,13,14",
		"Corner 11,12,14,15":     "角注 11,12,14,15",
		"Corner 13,14,16,17":     "角注 13,14,16,17",
		"Corner 14,15,17,18":     "角注 14,15,17,18",
		"Corner 16,17,19,20":     "角注 16,17,19,20",
		"Corner 17,18,20,21":     "角注 17,18,20,21",
		"Corner 19,20,22,23":     "角注 19,20,22,23",
		"Corner 20,21,23,24":     "角注 20,21,23,24",
		"Corner 22,23,25,26":     "角注 22,23,25,26",
		"Corner 23,24,26,27":     "角注 23,24,26,27",
		"Corner 25,26,28,29":     "角注 25,26,28,29",
		"Corner 26,27,29,30":     "角注 26,27,29,30",
		"Corner 28,29,31,32":     "角注 28,29,31,32",
		"Corner 29,30,32,33":     "角注 29,30,32,33",
		"Corner 31,32,34,35":     "角注 31,32,34,35",
		"Corner 32,33,35,36":     "角注 32,33,35,36",
		"Line 1,2,3,4,5,6":       "线注 1,2,3,4,5,6",
		"Line 4,5,6,7,8,9":       "线注 4,5,6,7,8,9",
		"Line 7,8,9,10,11,12":    "线注 7,8,9,10,11,12",
		"Line 10,11,12,13,14,15": "线注 10,11,12,13,14,15",
		"Line 13,14,15,16,17,18": "线注 13,14,15,16,17,18",
		"Line 16,17,18,19,20,21": "线注 16,17,18,19,20,21",
		"Line 19,20,21,22,23,24": "线注 19,20,21,22,23,24",
		"Line 22,23,24,25,26,27": "线注 22,23,24,25,26,27",
		"Line 25,26,27,28,29,30": "线注 25,26,27,28,29,30",
		"Line 28,29,30,31,32,33": "线注 28,29,30,31,32,33",
		"Line 31,32,33,34,35,36": "线注 31,32,33,34,35,36",
	}
	sexyRedBlueDuelBetTypes = map[string]string{
		"Tie":           "和",
		"Red":           "紅",
		"Blue":          "蓝",
		"Red Odd":       "紅 - 单",
		"Red Even":      "紅  - 双",
		"Red Small":     "紅  - 小",
		"Red Big":       "紅  - 大",
		"Red Single 1":  "紅 -1",
		"Red Single 2":  "紅 -2",
		"Red Single 3":  "紅 -3",
		"Red Single 4":  "紅 -4",
		"Red Single 5":  "紅 -5",
		"Red Single 6":  "紅 -6",
		"Blue Odd":      "蓝 - 单",
		"Blue Even":     "蓝  - 双",
		"Blue Small":    "蓝  - 小",
		"Blue Big":      "蓝  - 大",
		"Blue Single 1": "蓝 -1",
		"Blue Single 2": "蓝 -2",
		"Blue Single 3": "蓝 -3",
		"Blue Single 4": "蓝 -4",
		"Blue Single 5": "蓝 -5",
		"Blue Single 6": "蓝 -6",
		"Sum Odd":       "总和 - 单",
		"Sum Even":      "总和 - 双",
		"Sum Small":     "总和 - 小",
		"Sum Big":       "总和 - 大",
		"Sum 2":         "和值 2",
		"Sum 3":         "和值 3",
		"Sum 4":         "和值 4",
		"Sum 5":         "和值 5",
		"Sum 6":         "和值 6",
		"Sum 7":         "和值 7",
		"Sum 8":         "和值 8",
		"Sum 9":         "和值 9",
		"Sum 10":        "和值 10",
		"Sum 11":        "和值 11",
		"Sum 12":        "和值 12",
	}
	sexyThaiHiLoBetTypes = map[string]string{
		"Hi":          "三骰和 12-18",
		"Lo":          "三骰和 3-10",
		"Eleven HiLo": "三骰和 11",
		"Point 1":     "单骰值 1",
		"Point 2":     "单骰值 2",
		"Point 3":     "单骰值 3",
		"Point 4":     "单骰值 4",
		"Point 5":     "单骰值 5",
		"Point 6":     "单骰值 6",
		"Combine 12":  "其中两骰为 1, 2",
		"Combine 13":  "其中两骰为 1, 3",
		"Combine 23":  "其中两骰为 2, 3",
		"Combine 34":  "其中两骰为 3, 4",
		"Combine 41":  "其中两骰为 4, 1",
		"Combine 42":  "其中两骰为 4, 2",
		"Combine 45":  "其中两骰为 4, 5",
		"Combine 46":  "其中两骰为 4. 6",
		"Combine 51":  "其中两骰为 5, 1",
		"Combine 52":  "其中两骰为 5, 2",
		"Combine 53":  "其中两骰为 5, 3",
		"Combine 61":  "其中两骰为 6, 1",
		"Combine 62":  "其中两骰为 6, 2",
		"Combine 63":  "其中两骰为 6, 3",
		"Combine 65":  "其中两骰为 6, 5",
		"Point 123":   "三骰值 1, 2, 3",
		"Point 456":   "三骰值 4, 5, 6",
		"Point 1 lo":  "三骰和 3-10 任一骰为 1",
		"Point 2 lo":  "三骰和 3-10 任一骰为 2",
		"Point 3 lo":  "三骰和 3-10 任一骰为 3",
		"Point 4 hi":  "三骰和 12-18 任一骰为 4",
		"Point 5 hi":  "三骰和 12-18 任一骰为 5",
		"Point 6 hi":  "三骰和 12-18 任一骰为 6",
	}
	sexyThaiFishPrawnCrabBetTypes = map[string]string{
		"Combine Crab Fish":     "蟹/鱼 组合",
		"Combine Crab Gourd":    "蟹/葫芦 组合",
		"Combine Crab Prawn":    "蟹/虾 组合",
		"Combine Crab Chicken":  "蟹/鸡 组合",
		"Combine Crab Tiger":    "蟹/虎 组合",
		"Combine Fish Gourd":    "鱼/葫芦 组合",
		"Combine Fish Prawn":    "鱼/虾 组合",
		"Combine Fish Chicken":  "鱼/鸡 组合",
		"Combine Fish Tiger":    "鱼/虎 组合",
		"Combine Gourd Prawn":   "葫芦/虾 组合",
		"Combine Gourd Chicken": "葫芦/鸡 组合",
		"Combine Gourd Tiger":   "葫芦/虎 组合",
		"Combine Prawn Chicken": "虾/鸡 组合",
		"Combine Prawn Tiger":   "虾/虎 组合",
		"Combine Chicken Tiger": "鸡/虎 组合",
		"Single Crab":           "单蟹",
		"Single Fish":           "单鱼",
		"Single Gourd":          "单葫芦",
		"Single Prawn":          "单虾",
		"Single Chicken":        "单鸡",
		"Single Tiger":          "单虎",
	}
	sexyExtraAndarBaharBetTypes = map[string]string{
		"Color":         "同色",
		"Andar":         "Andar",
		"Bahar":         "Bahar",
		"Card 1 To 5":   "纸牌张数 1-5",
		"Card 6 To 10":  "纸牌张数 6-10",
		"Card 11 To 15": "纸牌张数 11-15",
		"Card 16 To 25": "纸牌张数 16-25",
		"Card 26 To 30": "纸牌张数 26-30",
		"Card 31 To 35": "纸牌张数 31-35",
		"Card 36 To 40": "纸牌张数 36-40",
		"Card 41 Up":    "纸牌张数 41+",
	}
	sexySedieBetTypes = map[string]string{
		"Odd":           "单",
		"Even":          "双",
		"Small":         "小",
		"Big":           "大",
		"4 White 4 Red": "4白4红",
		"4 White":       "4白",
		"3 White 1 Red": "3白1红",
		"2 White 2 Red": "2白2红",
		"3 Red 1 White": "3红1白",
		"4 Red":         "4红",
	}
	sexyTeenPatti2020BetTypes = map[string]string{
		"PlayerA": "A 玩家",
		"PlayerB": "B 玩家",
		"A Bonus": "龙宝 A",
		"B Bonus": "龙宝 B",
	}
	SexyBetTypes = map[string]SexyGameBts{
		//百家乐
		"Baccarat": {
			GameName: "百家乐",
			Bts:      sexyBaccaratBetTypes,
		},
		"Baccarat Classic": {
			GameName: "百家乐",
			Bts:      sexyBaccaratBetTypes,
		},
		//龙虎
		"DragonTiger": {
			GameName: "龙虎",
			Bts:      sexyDragonTigerBetTypes,
		},
		//Sicbo 骰宝
		"Extra Sicbo": {
			GameName: "骰宝",
			Bts:      sexyExtraSicboBetTypes,
		},
		//轮盘
		"Roulette": {
			GameName: "轮盘",
			Bts:      sexyRouletteBetTypes,
		},
		//红蓝对决
		"Red Blue duel": {
			GameName: "红蓝对决",
			Bts:      sexyRedBlueDuelBetTypes,
		},
		//泰国骰宝
		"Thai hi lo": {
			GameName: "泰国骰宝",
			Bts:      sexyThaiHiLoBetTypes,
		},
		//泰国鱼虾蟹
		"Thai Fish Prawn Crab": {
			GameName: "泰国鱼虾蟹",
			Bts:      sexyThaiFishPrawnCrabBetTypes,
		},
		//Extra Andar Bahar
		"Extra Andar Bahar": {
			GameName: "Extra Andar Bahar",
			Bts:      sexyExtraAndarBaharBetTypes,
		},
		//Sedie
		"Sedie": {
			GameName: "色碟",
			Bts:      sexySedieBetTypes,
		},
		//Teen Patti 2020
		"Teen Patti 2020": {
			GameName: "Teen Patti 2020",
			Bts:      sexyTeenPatti2020BetTypes,
		},
	}
)

type SexyGameBts struct {
	GameName string
	Bts      map[string]string
}

type SexyBalanceResult struct {
	Status    string `json:"status"`
	UserId    string `json:"userId"`
	Balance   string `json:"balance"`
	BalanceTs string `json:"balanceTs"`
	Desc      string `json:"desc"`
}

type SexyResult struct {
	Status    string  `json:"status"`
	Desc      string  `json:"desc"`
	Balance   float64 `json:"balance"`
	BalanceTs string  `json:"balanceTs"`
	UserId    string  `json:"userId"`
}

type SexyBetReqData struct {
	Action string       `json:"action"`
	Txns   []SexyBetReq `json:"txns"`
}
type SexyBetReq struct {
	PlatformTxId string                 `json:"platformTxId"`
	UserId       string                 `json:"userId"`
	Currency     string                 `json:"currency"`
	Platform     string                 `json:"platform"`
	GameType     string                 `json:"gameType"`
	GameCode     string                 `json:"gameCode"`
	GameName     string                 `json:"gameName"`
	BetType      string                 `json:"betType"`
	BetAmount    float64                `json:"betAmount"`
	BetTime      string                 `json:"betTime"`
	RoundId      string                 `json:"roundId"`
	GameInfo     map[string]interface{} `json:"gameInfo"`
}

type SexyCancelBetReqData struct {
	Action string             `json:"action"`
	Txns   []SexyCancelBetReq `json:"txns"`
}
type SexyCancelBetReq struct {
	PlatformTxId string                 `json:"platformTxId"`
	UserId       string                 `json:"userId"`
	Platform     string                 `json:"platform"`
	GameType     string                 `json:"gameType"`
	GameCode     string                 `json:"gameCode"`
	RoundId      string                 `json:"roundId"`
	GameInfo     map[string]interface{} `json:"gameInfo"`
}

type SexyAdjustBetReqData struct {
	Action string             `json:"action"`
	Txns   []SexyAdjustBetReq `json:"txns"`
}
type SexyAdjustBetReq struct {
	PlatformTxId string                 `json:"platformTxId"`
	UserId       string                 `json:"userId"`
	Platform     string                 `json:"platform"`
	GameType     string                 `json:"gameType"`
	GameCode     string                 `json:"gameCode"`
	GameName     string                 `json:"gameName"`
	BetAmount    float64                `json:"betAmount"`
	AdjustAmount float64                `json:"adjustAmount"`
	UpdateTime   string                 `json:"updateTime"`
	GameInfo     map[string]interface{} `json:"gameInfo"`
}

type SexyVoidBetReqData struct {
	Action string           `json:"action"`
	Txns   []SexyVoidBetReq `json:"txns"`
}
type SexyVoidBetReq struct {
	PlatformTxId string                 `json:"platformTxId"`
	UserId       string                 `json:"userId"`
	Platform     string                 `json:"platform"`
	GameType     string                 `json:"gameType"`
	GameCode     string                 `json:"gameCode"`
	GameName     string                 `json:"gameName"`
	BetAmount    float64                `json:"betAmount"`
	UpdateTime   string                 `json:"updateTime"`
	RoundId      string                 `json:"roundId"`
	GameInfo     map[string]interface{} `json:"gameInfo"`
	VoidType     int                    `json:"voidType"`
}

type SexyUnVoidBetReqData struct {
	Action string             `json:"action"`
	Txns   []SexyUnVoidBetReq `json:"txns"`
}
type SexyUnVoidBetReq struct {
	PlatformTxId string `json:"platformTxId"`
	UserId       string `json:"userId"`
	Platform     string `json:"platform"`
	GameType     string `json:"gameType"`
	GameCode     string `json:"gameCode"`
	GameName     string `json:"gameName"`
	UpdateTime   string `json:"updateTime"`
	RoundId      string `json:"roundId"`
	VoidType     string `json:"voidType"`
}

type SexyRefundBetReqData struct {
	Action string             `json:"action"`
	Txns   []SexyRefundBetReq `json:"txns"`
}
type SexyRefundBetReq struct {
	PlatformTxId       string                 `json:"platformTxId"`
	UserId             string                 `json:"userId"`
	Platform           string                 `json:"platform"`
	GameType           string                 `json:"gameType"`
	GameCode           string                 `json:"gameCode"`
	GameName           string                 `json:"gameName"`
	BetType            string                 `json:"betType"`
	BetAmount          float64                `json:"betAmount"`
	WinAmount          float64                `json:"winAmount"`
	Turnover           float64                `json:"turnover"`
	BetTime            string                 `json:"betTime"`
	UpdateTime         string                 `json:"updateTime"`
	RoundId            string                 `json:"roundId"`
	RefundPlatformTxId string                 `json:"refundPlatformTxId"`
	GameInfo           map[string]interface{} `json:"gameInfo"`
}

type SexySettleReqData struct {
	Action string          `json:"action"`
	Txns   []SexySettleReq `json:"txns"`
}
type SexySettleReq struct {
	PlatformTxId    string                 `json:"platformTxId"`
	UserId          string                 `json:"userId"`
	Platform        string                 `json:"platform"`
	GameType        string                 `json:"gameType"`
	GameCode        string                 `json:"gameCode"`
	GameName        string                 `json:"gameName"`
	BetType         string                 `json:"betType"`
	BetAmount       float64                `json:"betAmount"`
	WinAmount       float64                `json:"winAmount"`
	Turnover        float64                `json:"turnover"`
	BetTime         string                 `json:"betTime"`
	UpdateTime      string                 `json:"updateTime"`
	RoundId         string                 `json:"roundId"`
	GameInfo        map[string]interface{} `json:"gameInfo"`
	TxTime          string                 `json:"txTime"`
	SettleType      string                 `json:"settleType"`
	RefPlatformTxId string                 `json:"refPlatformTxId"`
	Rebate          float64                `json:"rebate"`
}

type SexyUnsettleReqData struct {
	Action string            `json:"action"`
	Txns   []SexyUnsettleReq `json:"txns"`
}
type SexyUnsettleReq struct {
	PlatformTxId string                 `json:"platformTxId"`
	UserId       string                 `json:"userId"`
	Platform     string                 `json:"platform"`
	GameType     string                 `json:"gameType"`
	GameCode     string                 `json:"gameCode"`
	GameName     string                 `json:"gameName"`
	BetType      string                 `json:"betType"`
	BetAmount    float64                `json:"betAmount"`
	UpdateTime   string                 `json:"updateTime"`
	RoundId      string                 `json:"roundId"`
	GameInfo     map[string]interface{} `json:"gameInfo"`
}

type SexyVoidSettleReqData struct {
	Action string              `json:"action"`
	Txns   []SexyVoidSettleReq `json:"txns"`
}
type SexyVoidSettleReq struct {
	PlatformTxId string  `json:"platformTxId"`
	UserId       string  `json:"userId"`
	Platform     string  `json:"platform"`
	GameType     string  `json:"gameType"`
	GameCode     string  `json:"gameCode"`
	GameName     string  `json:"gameName"`
	BetType      string  `json:"betType"`
	BetAmount    float64 `json:"betAmount"`
	UpdateTime   string  `json:"updateTime"`
	VoidType     int     `json:"voidType"`
}

type SexyUnVoidSettleReqData struct {
	Action string                `json:"action"`
	Txns   []SexyUnVoidSettleReq `json:"txns"`
}
type SexyUnVoidSettleReq struct {
	PlatformTxId string `json:"platformTxId"`
	UserId       string `json:"userId"`
	Platform     string `json:"platform"`
	GameType     string `json:"gameType"`
	GameCode     string `json:"gameCode"`
	GameName     string `json:"gameName"`
	UpdateTime   string `json:"updateTime"`
	VoidType     string `json:"voidType"`
}

type SexyBetNSettleReqData struct {
	Action string              `json:"action"`
	Txns   []SexyBetNSettleReq `json:"txns"`
}
type SexyBetNSettleReq struct {
	PlatformTxId  string                 `json:"platformTxId"`
	UserId        string                 `json:"userId"`
	Platform      string                 `json:"platform"`
	GameType      string                 `json:"gameType"`
	GameCode      string                 `json:"gameCode"`
	GameName      string                 `json:"gameName"`
	BetType       string                 `json:"betType"`
	BetAmount     float64                `json:"betAmount"`
	BetTime       string                 `json:"betTime"`
	RoundId       string                 `json:"roundId"`
	WinAmount     float64                `json:"winAmount"`
	Turnover      float64                `json:"turnover"`
	UpdateTime    string                 `json:"updateTime"`
	GameInfo      map[string]interface{} `json:"gameInfo"`
	RequireAmount float64                `json:"requireAmount"`
}

type SexyCancelBetNSettleReqData struct {
	Action string                    `json:"action"`
	Txns   []SexyCancelBetNSettleReq `json:"txns"`
}
type SexyCancelBetNSettleReq struct {
	PlatformTxId string                 `json:"platformTxId"`
	UserId       string                 `json:"userId"`
	Platform     string                 `json:"platform"`
	GameType     string                 `json:"gameType"`
	GameCode     string                 `json:"gameCode"`
	GameName     string                 `json:"gameName"`
	BetAmount    float64                `json:"betAmount"`
	UpdateTime   string                 `json:"updateTime"`
	RoundId      string                 `json:"roundId"`
	GameInfo     map[string]interface{} `json:"gameInfo"`
}

type SexyFreeSpinReqData struct {
	Action string            `json:"action"`
	Txns   []SexyFreeSpinReq `json:"txns"`
}
type SexyFreeSpinReq struct {
	PlatformTxId    string                 `json:"platformTxId"`
	RefPlatformTxId string                 `json:"refPlatformTxId"`
	UserId          string                 `json:"userId"`
	Platform        string                 `json:"platform"`
	GameType        string                 `json:"gameType"`
	GameCode        string                 `json:"gameCode"`
	GameName        string                 `json:"gameName"`
	BetType         string                 `json:"betType"`
	BetAmount       float64                `json:"betAmount"`
	WinAmount       float64                `json:"winAmount"`
	Turnover        float64                `json:"turnover"`
	BetTime         string                 `json:"betTime"`
	UpdateTime      string                 `json:"updateTime"`
	RoundId         string                 `json:"roundId"`
	GameInfo        map[string]interface{} `json:"gameInfo"`
}

type SexyGiveReqData struct {
	Action string        `json:"action"`
	Txns   []SexyGiveReq `json:"txns"`
}
type SexyGiveReq struct {
	TxTime          string  `json:"txTime"`
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	PromotionTxId   string  `json:"promotionTxId"`
	PromotionId     string  `json:"promotionId"`
	PromotionTypeId string  `json:"promotionTypeId"`
	UserId          string  `json:"userId"`
	Platform        string  `json:"platform"`
}

type SexyTipReqData struct {
	Action string       `json:"action"`
	Txns   []SexyTipReq `json:"txns"`
}
type SexyTipReq struct {
	PlatformTxId string                 `json:"platformTxId"`
	UserId       string                 `json:"userId"`
	Platform     string                 `json:"platform"`
	GameType     string                 `json:"gameType"`
	GameCode     string                 `json:"gameCode"`
	GameName     string                 `json:"gameName"`
	Tip          float64                `json:"tip"`
	Currency     string                 `json:"currency"`
	TxTime       string                 `json:"txTime"`
	TipInfo      map[string]interface{} `json:"tipinfo"`
}

type SexyCancelTipReqData struct {
	Action string             `json:"action"`
	Txns   []SexyCancelTipReq `json:"txns"`
}
type SexyCancelTipReq struct {
	PlatformTxId string                 `json:"platformTxId"`
	UserId       string                 `json:"userId"`
	Platform     string                 `json:"platform"`
	GameType     string                 `json:"gameType"`
	GameCode     string                 `json:"gameCode"`
	GameName     string                 `json:"gameName"`
	TipInfo      map[string]interface{} `json:"tipinfo"`
}
