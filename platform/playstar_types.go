package platform

var (
	PlaystarSlot     = "333" //modules.WEMini
	PlaystarType     = "3"   //modules.GameTypeMini
	PlaystarGameName = "Playstar"
	PlaystarGameId   = "Playstar"

	playstarGameIds = map[string]string{
		"PSS-ON-00108":  PlaystarSlot,
		"PSS-ON-00065":  PlaystarSlot,
		"PSS-ON-00116":  PlaystarSlot,
		"PSS-ON-00019":  PlaystarSlot,
		"PSS-ON-00100":  PlaystarSlot,
		"PSS-ON-00165":  PlaystarSlot,
		"PSS-ON-00163":  PlaystarSlot,
		"PSS-ON-00149":  PlaystarSlot,
		"PSS-ON-00044":  PlaystarSlot,
		"PSS-ON-00115":  PlaystarSlot,
		"PSS-ON-00152":  PlaystarSlot,
		"PSS-ON-00085":  PlaystarSlot,
		"PSS-ON-00015":  PlaystarSlot,
		"PSS-ON-00151":  PlaystarSlot,
		"PSS-ON-00112":  PlaystarSlot,
		"PSS-ON-00160":  PlaystarSlot,
		"PSS-ON-00133":  PlaystarSlot,
		"PSS-ON-00139":  PlaystarSlot,
		"PSS-ON-00104":  PlaystarSlot,
		"PSS-ON-00124":  PlaystarSlot,
		"PSS-ON-00127":  PlaystarSlot,
		"PSS-ON-00092":  PlaystarSlot,
		"PSS-ON-00156":  PlaystarSlot,
		"PSS-ON-00155":  PlaystarSlot,
		"PSS-ON-00059":  PlaystarSlot,
		"PSS-ON-00009":  PlaystarSlot,
		"PSS-ON-00150":  PlaystarSlot,
		"PSS-ON-00033":  PlaystarSlot,
		"PSS-ON-00001":  PlaystarSlot,
		"PSS-ON-00095":  PlaystarSlot,
		"PSS-ON-00099":  PlaystarSlot,
		"PSS-ON-00146":  PlaystarSlot,
		"PSS-ON-00161":  PlaystarSlot,
		"PSS-ON-00014":  PlaystarSlot,
		"PSS-ON-00119":  PlaystarSlot,
		"PSS-ON-00148":  PlaystarSlot,
		"PSS-ON-00091":  PlaystarSlot,
		"PSS-ON-00093":  PlaystarSlot,
		"PSS-ON-00154":  PlaystarSlot,
		"PSS-ON-00135":  PlaystarSlot,
		"PSS-ON-00158":  PlaystarSlot,
		"PSS-ON-00123":  PlaystarSlot,
		"PSS-ON-00129":  PlaystarSlot,
		"PSS-ON-00047":  PlaystarSlot,
		"PSS-ON-00110":  PlaystarSlot,
		"PSS-ON-00024":  PlaystarSlot,
		"PSS-ON-00067":  PlaystarSlot,
		"PSS-ON-00016":  PlaystarSlot,
		"PSS-ON-00029":  PlaystarSlot,
		"PSS-ON-00079":  PlaystarSlot,
		"PSS-ON-00051":  PlaystarSlot,
		"PSTM-ON-00001": PlaystarSlot,
		"PSS-ON-00083":  PlaystarSlot,
		"PSTM-ON-00003": PlaystarSlot,
		"PSS-ON-00094":  PlaystarSlot,
		"PSS-ON-00132":  PlaystarSlot,
		"PSS-ON-00054":  PlaystarSlot,
		"PSS-ON-00073":  PlaystarSlot,
		"PSS-ON-00035":  PlaystarSlot,
		"PSS-ON-00101":  PlaystarSlot,
		"PSS-ON-00005":  PlaystarSlot,
		"PSS-ON-00102":  PlaystarSlot,
		"PSS-ON-00147":  PlaystarSlot,
		"PSS-ON-00105":  PlaystarSlot,
		"PSS-ON-00107":  PlaystarSlot,
		"PSS-ON-00038":  PlaystarSlot,
		"PSS-ON-00086":  PlaystarSlot,
		"PSS-ON-00096":  PlaystarSlot,
		"PSS-ON-00141":  PlaystarSlot,
		"PSS-ON-00070":  PlaystarSlot,
		"PSS-ON-00153":  PlaystarSlot,
		"PSS-ON-00114":  PlaystarSlot,
		"PSS-ON-00157":  PlaystarSlot,
		"PSS-ON-00137":  PlaystarSlot,
		"PSS-ON-00028":  PlaystarSlot,
		"PSS-ON-00131":  PlaystarSlot,
		"PSS-ON-00106":  PlaystarSlot,
		"PSS-ON-00111":  PlaystarSlot,
		"PSS-ON-00136":  PlaystarSlot,
		"PSS-ON-00159":  PlaystarSlot,
		"PSS-ON-00025":  PlaystarSlot,
		"PSS-ON-00026":  PlaystarSlot,
	}

	playstarGameTypes = map[string]string{
		"PSS-ON-00108":  PlaystarType,
		"PSS-ON-00065":  PlaystarType,
		"PSS-ON-00116":  PlaystarType,
		"PSS-ON-00019":  PlaystarType,
		"PSS-ON-00100":  PlaystarType,
		"PSS-ON-00165":  PlaystarType,
		"PSS-ON-00163":  PlaystarType,
		"PSS-ON-00149":  PlaystarType,
		"PSS-ON-00044":  PlaystarType,
		"PSS-ON-00115":  PlaystarType,
		"PSS-ON-00152":  PlaystarType,
		"PSS-ON-00085":  PlaystarType,
		"PSS-ON-00015":  PlaystarType,
		"PSS-ON-00151":  PlaystarType,
		"PSS-ON-00112":  PlaystarType,
		"PSS-ON-00160":  PlaystarType,
		"PSS-ON-00133":  PlaystarType,
		"PSS-ON-00139":  PlaystarType,
		"PSS-ON-00104":  PlaystarType,
		"PSS-ON-00124":  PlaystarType,
		"PSS-ON-00127":  PlaystarType,
		"PSS-ON-00092":  PlaystarType,
		"PSS-ON-00156":  PlaystarType,
		"PSS-ON-00155":  PlaystarType,
		"PSS-ON-00059":  PlaystarType,
		"PSS-ON-00009":  PlaystarType,
		"PSS-ON-00150":  PlaystarType,
		"PSS-ON-00033":  PlaystarType,
		"PSS-ON-00001":  PlaystarType,
		"PSS-ON-00095":  PlaystarType,
		"PSS-ON-00099":  PlaystarType,
		"PSS-ON-00146":  PlaystarType,
		"PSS-ON-00161":  PlaystarType,
		"PSS-ON-00014":  PlaystarType,
		"PSS-ON-00119":  PlaystarType,
		"PSS-ON-00148":  PlaystarType,
		"PSS-ON-00091":  PlaystarType,
		"PSS-ON-00093":  PlaystarType,
		"PSS-ON-00154":  PlaystarType,
		"PSS-ON-00135":  PlaystarType,
		"PSS-ON-00158":  PlaystarType,
		"PSS-ON-00123":  PlaystarType,
		"PSS-ON-00129":  PlaystarType,
		"PSS-ON-00047":  PlaystarType,
		"PSS-ON-00110":  PlaystarType,
		"PSS-ON-00024":  PlaystarType,
		"PSS-ON-00067":  PlaystarType,
		"PSS-ON-00016":  PlaystarType,
		"PSS-ON-00029":  PlaystarType,
		"PSS-ON-00079":  PlaystarType,
		"PSS-ON-00051":  PlaystarType,
		"PSTM-ON-00001": PlaystarType,
		"PSS-ON-00083":  PlaystarType,
		"PSTM-ON-00003": PlaystarType,
		"PSS-ON-00094":  PlaystarType,
		"PSS-ON-00132":  PlaystarType,
		"PSS-ON-00054":  PlaystarType,
		"PSS-ON-00073":  PlaystarType,
		"PSS-ON-00035":  PlaystarType,
		"PSS-ON-00101":  PlaystarType,
		"PSS-ON-00005":  PlaystarType,
		"PSS-ON-00102":  PlaystarType,
		"PSS-ON-00147":  PlaystarType,
		"PSS-ON-00105":  PlaystarType,
		"PSS-ON-00107":  PlaystarType,
		"PSS-ON-00038":  PlaystarType,
		"PSS-ON-00086":  PlaystarType,
		"PSS-ON-00096":  PlaystarType,
		"PSS-ON-00141":  PlaystarType,
		"PSS-ON-00070":  PlaystarType,
		"PSS-ON-00153":  PlaystarType,
		"PSS-ON-00114":  PlaystarType,
		"PSS-ON-00157":  PlaystarType,
		"PSS-ON-00137":  PlaystarType,
		"PSS-ON-00028":  PlaystarType,
		"PSS-ON-00131":  PlaystarType,
		"PSS-ON-00106":  PlaystarType,
		"PSS-ON-00111":  PlaystarType,
		"PSS-ON-00136":  PlaystarType,
		"PSS-ON-00159":  PlaystarType,
		"PSS-ON-00025":  PlaystarType,
		"PSS-ON-00026":  PlaystarType,
	}
	playstarGameNames = map[string]string{
		"PSS-ON-00033":  "FORTUNE GOD",
		"PSS-ON-00054":  "RICH & HAPPY",
		"PSS-ON-00165":  "HIYAS GEMS",
		"PSS-ON-00106":  "WU XIA",
		"PSS-ON-00065":  "SUPER RICH",
		"PSS-ON-00059":  "VAMPIRE",
		"PSS-ON-00104":  "KUNGFU",
		"PSS-ON-00051":  "HALLOWEEN",
		"PSS-ON-00151":  "ATHENA-LUCKY SPREAD",
		"PSS-ON-00091":  "SUPER POWERFUL",
		"PSS-ON-00154":  "SUPER LUCKY",
		"PSS-ON-00150":  "CAISHEN-LUCKY SPREAD",
		"PSS-ON-00015":  "WHO'S THE BOSS",
		"PSS-ON-00110":  "MASTER HAHA",
		"PSS-ON-00100":  "ZUMA",
		"PSS-ON-00014":  "LUCKY PANDA",
		"PSS-ON-00044":  "FORTUNE TELLER",
		"PSS-ON-00028":  "ATHENA",
		"PSS-ON-00108":  "RAT OF WEALTH",
		"PSS-ON-00016":  "KUNG HEI",
		"PSS-ON-00116":  "BURLESQUE 2",
		"PSS-ON-00083":  "MY LORD",
		"PSS-ON-00147":  "TREASURES OF AZTEC Z",
		"PSTM-ON-00001": "LUCKY KOIN",
		"PSS-ON-00129":  "GOLDEN JADE",
		"PSS-ON-00131":  "FANTASY SOUTHEAST ASIA",
		"PSS-ON-00005":  "INDIA TREASURE",
		"PSS-ON-00086":  "SANTA CLAUS",
		"PSS-ON-00096":  "FORTUNE BULL",
		"PSS-ON-00079":  "MONEY MEOW",
		"PSS-ON-00159":  "HORDE 2 WINTER",
		"PSS-ON-00157":  "PIGGY MASTER",
		"PSS-ON-00101":  "CHALLENGE・FU LU SHOU XI",
		"PSS-ON-00019":  "THE EMPIRE",
		"PSS-ON-00163":  "NECROMANCER•SHA",
		"PSS-ON-00160":  "GO CLASH",
		"PSS-ON-00047":  "ELEPHANT",
		"PSS-ON-00127":  "SUPER AWESOME",
		"PSS-ON-00112":  "SUPER WIN",
		"PSS-ON-00135":  "FEATURE BUY・GOLDEN PIG",
		"PSS-ON-00102":  "GOLDEN WEEK",
		"PSS-ON-00133":  "COIN MANIAC",
		"PSS-ON-00158":  "CYBER CUBE",
		"PSS-ON-00136":  "FEATURE BUY・CHRISTMAS EXPRESS",
		"PSS-ON-00093":  "LOVE",
		"PSS-ON-00149":  "Lucky Ace",
		"PSS-ON-00026":  "DOUBLE HAPPINESS",
		"PSS-ON-00067":  "DRAGON BOAT FESTIVAL",
		"PSS-ON-00111":  "DA FU GUI",
		"PSS-ON-00119":  "LUCKY POKER 2",
		"PSS-ON-00139":  "CHEF HUSKY",
		"PSS-ON-00073":  "MOON FESTIVAL",
		"PSS-ON-00146":  "MAHJONG WAYS 3+",
		"PSS-ON-00141":  "MAHJONG WAYS 3",
		"PSS-ON-00105":  "CHALLENGE・GOLDEN PIG",
		"PSS-ON-00035":  "WEREWOLF",
		"PSS-ON-00132":  "CRAZY 777",
		"PSS-ON-00124":  "DIAO CHAN FA DA CAI",
		"PSS-ON-00095":  "HAND OF GOD",
		"PSS-ON-00070":  "ALCHEMY",
		"PSS-ON-00156":  "FOR THE HORDE",
		"PSS-ON-00094":  "PS CLUB",
		"PSS-ON-00148":  "SUGAR BOOM",
		"PSS-ON-00161":  "CUBE?",
		"PSS-ON-00155":  "PYRAMID OF FLAMES",
		"PSS-ON-00115":  "WHAT THE FA",
		"PSS-ON-00029":  "GLORIOUS KINGDOM",
		"PSS-ON-00085":  "AURORA WOLF",
		"PSS-ON-00114":  "FISH PRAWN CRAB",
		"PSS-ON-00025":  "777",
		"PSTM-ON-00003": "LUCKY CRUSH",
		"PSS-ON-00107":  "SUPER BOOM",
		"PSS-ON-00123":  "GOLDEN ZONGZI",
		"PSS-ON-00092":  "TOMB TREASURE",
		"PSS-ON-00099":  "CHALLENGE・MAYAN CALENDAR",
		"PSS-ON-00009":  "MADAME CAROLINE",
		"PSS-ON-00137":  "FEATURE BUY・SUPER POWERFUL",
		"PSS-ON-00153":  "MYSTIC LEGEND 2",
		"PSS-ON-00152":  "CAISHEN DADDY",
		"PSS-ON-00001":  "CHINA EMPRESS",
		"PSS-ON-00038":  "FACE OFF",
		"PSS-ON-00024":  "FA FA MONKEY",
	}
)

type PlaystarErrorRsp struct {
	StatusCode int   `json:"status_code"`
	Balance    int64 `json:"balance"`
}

type PlaystarLoginRsp struct {
	StatusCode int    `json:"status_code"`
	Url        string `json:"url"`
	SiteName   string `json:"site_name"`
}

type PlaystarAuthReq struct {
	AccessToken string `json:"access_token"`
	Step        int    `json:"step"`
	MemberId    string `json:"member_id"`
}

type PlaystarAuthRsp struct {
	StatusCode int    `json:"status_code"`
	MemberId   string `json:"member_id"`
	//MemberName string `json:"member_name"`
	Balance int64 `json:"balance"`
	Type    int   `json:"type"`
}

type PlaystarBalanceReq struct {
	AccessToken string `json:"access_token"`
	MemberId    string `json:"member_id"`
}

type PlaystarBalanceRsp struct {
	StatusCode int   `json:"status_code"`
	Balance    int64 `json:"balance"`
}

type PlaystarLogoutReq struct {
	AccessToken string `json:"access_token"`
	GameId      string `json:"game_id"`
	SubgameId   int    `json:"subgame_id"`
}

type PlaystarLogoutRsp struct {
	StatusCode int `json:"status_code"`
}

type PlaystarBetReq struct {
	AccessToken string `json:"access_token"`
	TxnId       int64  `json:"txn_id"`
	TotalBet    int64  `json:"total_bet"`
	GameId      string `json:"game_id"`
	SubgameId   int    `json:"subgame_id"`
	Ts          int64  `json:"ts"`
	MemberId    string `json:"member_id"`
}

type PlaystarBetRsp struct {
	StatusCode int   `json:"status_code"`
	Balance    int64 `json:"balance"`
}

type PlaystarResultReq struct {
	AccessToken string  `json:"access_token"`
	TxnId       int64   `json:"txn_id"`
	TotalWin    int64   `json:"total_win"`
	GameId      string  `json:"game_id"`
	SubgameId   int     `json:"subgame_id"`
	Ts          int64   `json:"ts"`
	JpContrib   float64 `json:"jp_contrib"`
	Betamt      int64   `json:"betamt"`
	Winamt      int64   `json:"winamt"`
	BonusWin    int64   `json:"bonus_win"`
	MemberId    string  `json:"member_id"`
}

type PlaystarResultRsp struct {
	StatusCode int   `json:"status_code"`
	Balance    int64 `json:"balance"`
}

type PlaystarRefundReq struct {
	AccessToken string `json:"access_token"`
	TxnId       int64  `json:"txn_id"`
	GameId      string `json:"game_id"`
	MemberId    string `json:"member_id"`
}

type PlaystarRefundRsp struct {
	StatusCode int   `json:"status_code"`
	Balance    int64 `json:"balance"`
}

type PlaystarBonusReq struct {
	AccessToken string `json:"access_token"`
	TxnId       int64  `json:"txn_id"`
	BonusId     int64  `json:"bonus_id"`
	BonusReward int64  `json:"bonus_reward"`
	BonusType   string `json:"bonus_type"`
	GameId      string `json:"game_id"`
	SubgameId   int    `json:"subgame_id"`
	MemberId    string `json:"member_id"`
}

type PlaystarBonusRsp struct {
	StatusCode int   `json:"status_code"`
	Balance    int64 `json:"balance"`
}
