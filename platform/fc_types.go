package platform

import (
	"game/modules"
)

var (
	fcGameNames = map[string]string{
		"22043": "sugar bang bang",
		"22041": "chinese new year 2",
		"22018": "night market",
		"22032": "magic beans",
		"22040": "lucky fortunes",
		"22020": "chinese new year",
		"22047": "golden genie",
		"22029": "cowboys",
		"22048": "crazy buffalo",
		"22037": "grand blue",
		"22050": "win win neko",
		"22054": "night market 2",
		"22056": "egypt bonanza",
		"22059": "chilihuahua",
		"22049": "zeus",
		"21004": "bao chuan fishing",
		"21007": "fa chai fishing",
		"21006": "fierce fishing",
		"21009": "gods grant fortune",
		"21003": "monkey king fishing",
		"21008": "star hunter",
		"22024": "animal racing",
		"27002": "circus dozer",
		"22023": "da le men",
		"27003": "fa chai dozer",
		"22051": "fortune egg",
		"22022": "fortune koi",
		"22062": "fortune sheep",
		"22038": "glory of rome",
		"27008": "gogo rise",
		"22034": "gold rush",
		"22027": "happy duo bao",
		"22026": "hot pot party",
		"22053": "legend of inca",
		"27005": "lightning bomb",
		"22030": "luxury golden panther",
		"22045": "merge magic",
		"27009": "mines",
		"27001": "money tree dozer",
		"22019": "panda dragon boat",
		"22021": "pong pong hu",
		"22036": "rich man",
		"22039": "robin hood",
		"27007": "super color game",
		"22055": "super elements",
		"22016": "the golden panther",
		"22017": "three little pigs",
		"27010": "tower",
		"22028": "treasure cruise",
		"22042": "treasure raiders",
		"22031": "war of the universe",
		"28001": "lucky 9",
	}
	fcPids = map[string]string{
		"22043": modules.FCSlot,
		"22041": modules.FCSlot,
		"22018": modules.FCSlot,
		"22032": modules.FCSlot,
		"22040": modules.FCSlot,
		"22020": modules.FCSlot,
		"22047": modules.FCSlot,
		"22029": modules.FCSlot,
		"22048": modules.FCSlot,
		"22037": modules.FCSlot,
		"22050": modules.FCSlot,
		"22054": modules.FCSlot,
		"22056": modules.FCSlot,
		"22059": modules.FCSlot,
		"22049": modules.FCSlot,
		"21004": modules.FCFish,
		"21007": modules.FCFish,
		"21006": modules.FCFish,
		"21009": modules.FCFish,
		"21003": modules.FCFish,
		"21008": modules.FCFish,
		"22024": modules.FCSlot,
		"27002": modules.FCSlot,
		"22023": modules.FCSlot,
		"27003": modules.FCSlot,
		"22051": modules.FCSlot,
		"22022": modules.FCSlot,
		"22062": modules.FCSlot,
		"22038": modules.FCSlot,
		"27008": modules.FCSlot,
		"22034": modules.FCSlot,
		"22027": modules.FCSlot,
		"22026": modules.FCSlot,
		"22053": modules.FCSlot,
		"27005": modules.FCSlot,
		"22030": modules.FCSlot,
		"22045": modules.FCSlot,
		"27009": modules.FCSlot,
		"27001": modules.FCSlot,
		"22019": modules.FCSlot,
		"22021": modules.FCSlot,
		"22036": modules.FCSlot,
		"22039": modules.FCSlot,
		"27007": modules.FCSlot,
		"22055": modules.FCSlot,
		"22016": modules.FCSlot,
		"22017": modules.FCSlot,
		"27010": modules.FCSlot,
		"22028": modules.FCSlot,
		"22042": modules.FCSlot,
		"22031": modules.FCSlot,
		"28001": modules.FCSlot,
	}
)

type FCRegMember struct {
	MemberAccount string `json:"MemberAccount"`
}

type FCResponse struct {
	Params   string `json:"Params"`
	ReParams string `json:"ReParams"`
	Sign     string `json:"Sign"`
}

type FCRegRsp struct {
	Result int `json:"Result"`
}

type FCLoginRequest struct {
	MemberAccount    string `json:"MemberAccount"`
	GameID           int    `json:"GameID"`
	LanguageID       int    `json:"LanguageID"`
	HomeUrl          string `json:"HomeUrl"`
	JackpotStatus    bool   `json:"JackpotStatus"`
	GameHallGameType []int  `json:"GameHallGameType"`
	CloseFeatureBuy  bool   `json:"CloseFeatureBuy"`
	IsLandscapeGame  bool   `json:"IsLandscapeGame"`
}

type FCLoginResponse struct {
	Result int    `json:"Result"`
	Url    string `json:"Url"`
}

type FCCallbackReq struct {
	AgentCode string `json:"AgentCode"`
	Currency  string `json:"Currency"`
	Params    string `json:"Params"`
	Sign      string `json:"Sign"`
}

type FCWalletRsp struct {
	Result     int     `json:"Result"`
	MainPoints float64 `json:"MainPoints"`
	ErrorText  string  `json:"ErrorText"`
}

type FCBalancePayload struct {
	MemberAccount string `json:"MemberAccount"`
	Currency      string `json:"Currency"`
	GameID        any    `json:"GameID"`
	Ts            int64  `json:"Ts"`
}

type FCCancelBetNInfoPayload struct {
	BankID        string `json:"BankID"`
	MemberAccount string `json:"MemberAccount"`
	Currency      string `json:"currency"`
	GameID        int    `json:"gameID"`
	Ts            int64  `json:"Ts"`
}

type FCBetNInfoPayload struct {
	RecordID      string  `json:"RecordID"`
	BankID        string  `json:"BankID"`
	MemberAccount string  `json:"MemberAccount"`
	Currency      string  `json:"Currency"`
	GameID        int     `json:"GameID"`
	GameType      int     `json:"GameType"`
	IsBuyFeature  bool    `json:"isBuyFeature"`
	Bet           float64 `json:"Bet"`
	Win           float64 `json:"Win"`
	JPBet         float64 `json:"JPBet"`
	JPPrize       float64 `json:"JPPrize"`
	GameJPBet     float64 `json:"GameJPBet"`
	GameJPPrize   float64 `json:"GameJPPrize"`
	NetWin        float64 `json:"NetWin"`
	RequireAmt    float64 `json:"RequireAmt"`
	GameDate      string  `json:"GameDate"`
	CreateDate    string  `json:"CreateDate"`
	Ts            int64   `json:"Ts"`
}

type FCBetPayload struct {
	RecordID      string  `json:"RecordID"`
	BetID         string  `json:"BetID"`
	MemberAccount string  `json:"MemberAccount"`
	Currency      string  `json:"Currency"`
	GameID        int     `json:"GameID"`
	GameType      int     `json:"GameType"`
	Bet           float64 `json:"Bet"`
	CreateDate    string  `json:"CreateDate"`
	Ts            int64   `json:"Ts"`
}

type FCCancelBetPayload struct {
	RecordID      string `json:"RecordID"`
	BetID         string `json:"BetID"`
	MemberAccount string `json:"MemberAccount"`
	Currency      string `json:"Currency"`
	GameID        int    `json:"GameID"`
	Ts            int64  `json:"Ts"`
}

type FCSettleBet struct {
	BetID    string  `json:"betID"`
	Bet      float64 `json:"bet"`
	ValidBet float64 `json:"validBet"`
	Win      float64 `json:"win"`
	WinLose  float64 `json:"winLose"`
}

type FCSettlePayload struct {
	RecordID      string        `json:"RecordID"`
	BankID        string        `json:"BankID"`
	MemberAccount string        `json:"MemberAccount"`
	Currency      string        `json:"Currency"`
	GameID        int           `json:"GameID"`
	GameType      int           `json:"GameType"`
	Bet           float64       `json:"Bet"`
	ValidBet      float64       `json:"ValidBet"`
	Win           float64       `json:"Win"`
	Commission    float64       `json:"Commission"`
	NetWin        float64       `json:"NetWin"`
	GameDate      string        `json:"GameDate"`   // 使用自定义时间解析
	CreateDate    string        `json:"CreateDate"` // 注意实际数据可能存在格式问题
	Refund        float64       `json:"Refund"`
	SettleBetIDs  []FCSettleBet `json:"SettleBetIDs"`
	Ts            int64         `json:"Ts"`
}

type FCFreeSpinPayload struct {
	RecordID        string  `json:"RecordID"`
	MemberAccount   string  `json:"MemberAccount"`
	Currency        string  `json:"Currency"`
	GameID          int     `json:"GameID"`
	GameType        int     `json:"GameType"`
	Bet             float64 `json:"Bet"`
	Win             float64 `json:"Win"`
	NetWin          float64 `json:"NetWin"`
	GameDate        string  `json:"GameDate"`
	CreateDate      string  `json:"CreateDate"`
	Ts              int64   `json:"Ts"`
	IsFreeSpin      bool    `json:"IsFreeSpin"`
	EventID         string  `json:"EventID"`
	RemainSpinTimes int     `json:"RemainSpinTimes"`
}

type FCEventPayload struct {
	List []FCEvent `json:"List"`
}

type FCEvent struct {
	EventID       string  `json:"eventID"`
	MemberAccount string  `json:"memberAccount"`
	GameID        int     `json:"gameID"`
	BankID        string  `json:"bankID"`
	TrsID         string  `json:"trsID"`
	Points        float64 `json:"points"`
	CreateTime    string  `json:"createTime"`
	EventType     string  `json:"eventType"`
}
