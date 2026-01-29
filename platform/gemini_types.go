package platform

var (
	geminiGameCategorys = map[string]string{
		"StandAloneDragonTower":    "hashes",
		"StandAlonePlinkoNE":       "hashes",
		"BonusBingo":               "bingo",
		"StandAloneHiloGR":         "hashes",
		"StandAloneLimboGR":        "hashes",
		"StandAloneMinesGR":        "hashes",
		"MultiPlayerCrashGR":       "hashes",
		"StandAloneLuckyDropOLY":   "hashes",
		"StandAlonePlinkoGR":       "hashes",
		"MapleBingo":               "bingo",
		"StandAloneMinesMA":        "hashes",
		"StandAloneLuckyDropCOC":   "hashes",
		"StandAloneMinesRaider":    "hashes",
		"StandAloneLuckyHilo":      "hashes",
		"StandAloneLimboNE":        "hashes",
		"ArcadeBingo":              "bingo",
		"StandAloneLuckyDropGX":    "hashes",
		"EggHuntBingo":             "bingo",
		"StandAloneMinesCA":        "hashes",
		"Steampunk2":               "bingo",
		"StandAloneMinesPM":        "hashes",
		"MultiPlayerAviator2":      "hashes",
		"MultiPlayerBoomersGR":     "hashes",
		"StandAloneMinesSC":        "hashes",
		"StandAloneEgyptHilo":      "hashes",
		"StandAloneForestTeaParty": "hashes",
		"StandAloneMinesCL":        "hashes",
		"CaveBingo":                "bingo",
		"OdinBingo":                "bingo",
		"LostRuins":                "bingo",
		"MagicBingo":               "bingo",
		"Steampunk":                "bingo",
		"MultiPlayerCrash":         "hashes",
		"StandAloneDiamonds":       "hashes",
		"StandAloneDice":           "hashes",
		"StandAloneHilo":           "hashes",
		"StandAloneKeno":           "hashes",
		"StandAloneLimbo":          "hashes",
		"StandAloneMines":          "hashes",
		"CaribbeanBingo":           "bingo",
		"StandAlonePlinko":         "hashes",
		"StandAlonePlinkoCL":       "hashes",
		"StandAloneVideoPoker":     "hashes",
		"StandAloneWheel":          "hashes",
		"MultiPlayerCrashCL":       "hashes",
		"StandAloneLimboCL":        "hashes",
		"StandAloneHiloCL":         "hashes",
		"MultiPlayerAviator":       "hashes",
		"StandAloneHiloNE":         "hashes",
		"StandAloneMinesNE":        "hashes",
		"MultiPlayerMultiHilo":     "hashes",
		"MultiPlayerCrashNE":       "hashes",
	}
)

type GeminiLoginRsp struct {
	Code     int    `json:"code"`
	Message  string `json:"message"`
	LoginUrl string `json:"login_url"`
}

type GeminiBalanceRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Balance string `json:"balance"`
	Player  string `json:"player"`
}

type GeminiBetReq struct {
	ApiId    string `json:"api_id"`
	Player   string `json:"player"`
	Amount   string `json:"amount"`
	Provider string `json:"provider"`
	Channel  string `json:"channel"`
	BetNum   string `json:"bet_num"`
	BetAt    string `json:"bet_at"`
}

type GeminiBetRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Balance string `json:"balance"`
	Player  string `json:"player"`
}

type GeminiCancelBetReq struct {
	ApiId    string `json:"api_id"`
	OriApiId string `json:"ori_api_id"`
	Player   string `json:"player"`
	Amount   string `json:"amount"`
	Provider string `json:"provider"`
	BetNum   string `json:"bet_num"`
}

type GeminiCancelBetRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Balance string `json:"balance"`
	Player  string `json:"player"`
}

type GeminiSettleReq struct {
	ApiId    string `json:"api_id"`
	Player   string `json:"player"`
	Amount   string `json:"amount"`
	OriApiId string `json:"ori_api_id"`
	Provider string `json:"provider"`
	BetNum   string `json:"bet_num"`
	BetAt    string `json:"bet_at"`
	SettleAt string `json:"settle_at"`
}

type GeminiCheckRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	ApiId   string `json:"api_id"`
}

type GeminiCheckReq struct {
	ApiId    string `json:"api_id"`
	Player   string `json:"player"`
	Provider string `json:"provider"`
	BetNum   string `json:"bet_num"`
	Type     string `json:"type"` //bet / cancel / settle
}

type GeminiSettleRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Balance string `json:"balance"`
	Player  string `json:"player"`
}

type GeminiJackpotReq struct {
	ApiId       string `json:"api_id"`
	Player      string `json:"player"`
	Amount      string `json:"amount"`
	OriApiId    string `json:"ori_api_id"`
	Provider    string `json:"provider"`
	Channel     string `json:"channel"`
	BetNum      string `json:"bet_num"`
	BetAt       string `json:"bet_at"`
	SettleAt    string `json:"settle_at"`
	Prize       string `json:"prize"`
	JackpotId   string `json:"jackpot_id"`
	JackpotType string `json:"jackpot_type"` //中獎類型 1. base(基底) 2. accumulated（彩池)
}

type GeminiJackpotRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Balance string `json:"balance"`
	Player  string `json:"player"`
}

type GeminiTableStatusRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type GeminiTableStatusReq struct {
	Channel    string                  `json:"channel"`
	StartBetAt string                  `json:"start_bet_at"`
	EndBetAt   string                  `json:"end_bet_at"`
	Data       []GeminiTableStatusData `json:"data"`
}
type GeminiTableStatusData struct {
	BetNum        string `json:"bet_num"`
	Player        string `json:"player"`
	TotalBetCount int    `json:"total_bet_count"`
}

type GeminiReSettleReq struct {
	ApiId    string `json:"api_id"`
	Player   string `json:"player"`
	Amount   string `json:"amount"`
	OriApiId string `json:"ori_api_id"`
	Provider string `json:"provider"`
	Channel  string `json:"channel"`
	BetNum   string `json:"bet_num"`
	BetAt    string `json:"bet_at"`
	SettleAt string `json:"settle_at"`
}

type GeminiReSettleRsp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Balance string `json:"balance"`
	Player  string `json:"player"`
}
