package platform

import (
	"game/modules"
	"github.com/shopspring/decimal"
)

var (
	FastspinType     = "3" //modules.GameTypeMini
	FastspinGameName = "fastspin"
	FastspinGameId   = "fastspin"

	fastspinGameIds = map[string]string{
		"S-SW01": modules.FastspinSlot,
		"S-BF03": modules.FastspinSlot,
		"F-FT01": modules.FastspinSlot,
		"S-FJ01": modules.FastspinSlot,
		"S-HF02": modules.FastspinSlot,
		"S-MB02": modules.FastspinSlot,
		"F-OC01": modules.FastspinSlot,
		"S-MP03": modules.FastspinSlot,
		"S-YB01": modules.FastspinSlot,
		"S-TH01": modules.FastspinSlot,
		"S-GR01": modules.FastspinSlot,
		"S-BL01": modules.FastspinSlot,
		"S-LN01": modules.FastspinSlot,
		"S-ST01": modules.FastspinSlot,
		"S-RN01": modules.FastspinSlot,
		"S-AW01": modules.FastspinSlot,
		"S-SC01": modules.FastspinSlot,
		"S-RC01": modules.FastspinSlot,
		"S-CJ01": modules.FastspinSlot,
		"S-LB02": modules.FastspinSlot,
		"S-MM02": modules.FastspinSlot,
		"S-WM04": modules.FastspinSlot,
		"S-LO01": modules.FastspinSlot,
		"S-SB02": modules.FastspinSlot,
		"S-GE01": modules.FastspinSlot,
		"S-HF03": modules.FastspinSlot,
		"S-RM01": modules.FastspinSlot,
		"S-LF02": modules.FastspinSlot,
		"S-CT01": modules.FastspinSlot,
		"S-MS01": modules.FastspinSlot,
		"S-FM03": modules.FastspinSlot,
		"S-FL04": modules.FastspinSlot,
		"S-PG02": modules.FastspinSlot,
		"S-MD01": modules.FastspinSlot,
		"S-GW02": modules.FastspinSlot,
		"S-AR01": modules.FastspinSlot,
		"S-RS01": modules.FastspinSlot,
		"S-GS05": modules.FastspinSlot,
		"S-PW03": modules.FastspinSlot,
		"S-NF01": modules.FastspinSlot,
		"S-TR01": modules.FastspinSlot,
		"S-CR02": modules.FastspinSlot,
		"S-HT01": modules.FastspinSlot,
		"S-BW01": modules.FastspinSlot,
		"S-NR01": modules.FastspinSlot,
		"S-OM01": modules.FastspinSlot,
		"S-AS01": modules.FastspinSlot,
		"S-LE04": modules.FastspinSlot,
		"S-WC04": modules.FastspinSlot,
		"S-RH02": modules.FastspinSlot,
		"S-MB03": modules.FastspinSlot,
		"S-WW02": modules.FastspinSlot,
		"S-MT01": modules.FastspinSlot,
		"S-GL03": modules.FastspinSlot,
		"S-GM01": modules.FastspinSlot,
		"S-VB01": modules.FastspinSlot,
		"S-RK02": modules.FastspinSlot,
		"S-TN01": modules.FastspinSlot,
		"S-SF02": modules.FastspinSlot,
		"S-FL03": modules.FastspinSlot,
		"S-ME01": modules.FastspinSlot,
		"S-FF02": modules.FastspinSlot,
		"S-JQ01": modules.FastspinSlot,
	}

	fastspinGameTypes = map[string]string{
		"S-SW01": FastspinType,
		"S-BF03": FastspinType,
		"F-FT01": FastspinType,
		"S-FJ01": FastspinType,
		"S-HF02": FastspinType,
		"S-MB02": FastspinType,
		"F-OC01": FastspinType,
		"S-MP03": FastspinType,
		"S-YB01": FastspinType,
		"S-TH01": FastspinType,
		"S-GR01": FastspinType,
		"S-BL01": FastspinType,
		"S-LN01": FastspinType,
		"S-ST01": FastspinType,
		"S-RN01": FastspinType,
		"S-AW01": FastspinType,
		"S-SC01": FastspinType,
		"S-RC01": FastspinType,
		"S-CJ01": FastspinType,
		"S-LB02": FastspinType,
		"S-MM02": FastspinType,
		"S-WM04": FastspinType,
		"S-LO01": FastspinType,
		"S-SB02": FastspinType,
		"S-GE01": FastspinType,
		"S-HF03": FastspinType,
		"S-RM01": FastspinType,
		"S-LF02": FastspinType,
		"S-CT01": FastspinType,
		"S-MS01": FastspinType,
		"S-FM03": FastspinType,
		"S-FL04": FastspinType,
		"S-PG02": FastspinType,
		"S-MD01": FastspinType,
		"S-GW02": FastspinType,
		"S-AR01": FastspinType,
		"S-RS01": FastspinType,
		"S-GS05": FastspinType,
		"S-PW03": FastspinType,
		"S-NF01": FastspinType,
		"S-TR01": FastspinType,
		"S-CR02": FastspinType,
		"S-HT01": FastspinType,
		"S-BW01": FastspinType,
		"S-NR01": FastspinType,
		"S-OM01": FastspinType,
		"S-AS01": FastspinType,
		"S-LE04": FastspinType,
		"S-WC04": FastspinType,
		"S-RH02": FastspinType,
		"S-MB03": FastspinType,
		"S-WW02": FastspinType,
		"S-MT01": FastspinType,
		"S-GL03": FastspinType,
		"S-GM01": FastspinType,
		"S-VB01": FastspinType,
		"S-RK02": FastspinType,
		"S-TN01": FastspinType,
		"S-SF02": FastspinType,
		"S-FL03": FastspinType,
		"S-ME01": FastspinType,
		"S-FF02": FastspinType,
		"S-JQ01": FastspinType,
	}
	fastspinGameNames = map[string]string{
		"S-BF03": "Blade of Fortune",
		"F-FT01": "Fishing Treasure",
		"S-BW01": "Pumpkins Go Lucky",
		"S-TH01": "Triple Happiness",
		"S-HF03": "Heavenly Fortunes 2",
		"S-MB03": "Mushroom Bandit",
		"S-LN01": "Legend of Nian",
		"S-ME01": "Money Empire",
		"S-AS01": "Alien Smash",
		"S-LO01": "Loki",
		"S-CR02": "Caribbean Riches",
		"S-AR01": "Apollo Ray of Luck",
		"S-TR01": "Tiki Rush",
		"S-SB02": "Safari Blitz",
		"S-RH02": "Royale House",
		"S-RS01": "Ranger Showdown",
		"S-YB01": "Yeti Boom",
		"S-OM01": "Oceanic Melodies",
		"S-FJ01": "Fortune Jewels I",
		"S-SW01": "Spin and Win",
		"S-WM04": "Wild Mafia",
		"S-FF02": "Farm of Fortune",
		"S-GM01": "Guardian Of The Museum",
		"S-FL03": "Fiery Lava",
		"S-WW02": "Wild Wet Win",
		"S-SC01": "Space Conquest",
		"S-WC04": "Wild Calavera",
		"S-AW01": "Adventure To The West",
		"S-MB02": "Mining Bonanza",
		"S-MP03": "Mahjong Princess",
		"S-FM03": "Fruits Mania",
		"S-MM02": "The Maya Myth",
		"S-FL04": "Fortune Lions",
		"S-NF01": "Neon Fantasy",
		"S-PG02": "Pai Gow Ways",
		"S-LF02": "Lucky Fortune",
		"S-MD01": "Money Dragon",
		"S-NR01": "Neko Riches",
		"S-ST01": "Snake Treasure",
		"S-HT01": "Honey Trap",
		"F-OC01": "Ocean Carnival",
		"S-RN01": "Nezha",
		"S-RK02": "Royal Katt",
		"S-PW03": "Poker Ways",
		"S-GR01": "Gold Rush Cowboys",
		"S-MT01": "Muay Thai Fighter",
		"S-RM01": "Roma",
		"S-GL03": "Ganesha Luck	",
		"S-CT01": "Candy Super Tumble",
		"S-JQ01": "Jungle Quest",
		"S-GE01": "Goddess of Egypt",
		"S-SF02": "Sweet Frenzy",
		"S-LE04": "Legend of Eagle",
		"S-GW02": "God of Wealth",
		"S-HF02": "Heavenly Fortunes",
		"S-LB02": "Leprechaun Bonanza",
		"S-MS01": "Mighty Sevens",
		"S-RC01": "Rich Cai Shen",
		"S-GS05": "The Great Safari",
		"S-TN01": "The Nutcrackers",
		"S-BL01": "Beasts Of Luck",
		"S-CJ01": "City of Jewels",
		"S-VB01": "Sexy Vegas",
	}
)

type FastspinErrorRsp struct {
	SerialNo     string `json:"serialNo"`
	MerchantCode string `json:"merchantCode"`
	Code         int    `json:"code"`
	Msg          string `json:"msg"`
}

type FastspinLoginRsp struct {
	Code     int    `json:"code"`
	Msg      string `json:"msg"`
	GameUrl  string `json:"gameUrl"`
	Token    string `json:"token"`
	SerialNo string `json:"serialNo"`
}

type FastspinBalanceReq struct {
	SerialNo     string `json:"serialNo"`
	MerchantCode string `json:"merchantCode"`
	AcctId       string `json:"acctId"`
	GameCode     string `json:"gameCode"`
}

type FastspinBalanceRsp struct {
	SerialNo     string           `json:"serialNo"`
	MerchantCode string           `json:"merchantCode"`
	Code         int              `json:"code"`
	Msg          string           `json:"msg"`
	AcctInfo     FastspinAcctInfo `json:"acctInfo"`
}

type FastspinAcctInfo struct {
	AcctId   string          `json:"acctId"`
	UserName string          `json:"userName"`
	Currency string          `json:"currency"`
	Balance  decimal.Decimal `json:"balance"`
}

type FastspinGameTransferReq struct {
	SerialNo     string `json:"serialNo"`
	MerchantCode string `json:"merchantCode"`
	AcctId       string `json:"acctId"`
	GameCode     string `json:"gameCode"`
	Type         int    `json:"type"`
}

type FastspinTransferReq struct {
	SerialNo     string              `json:"serialNo"`
	MerchantCode string              `json:"merchantCode"`
	GameCode     string              `json:"gameCode"`
	AcctId       string              `json:"acctId"`
	Type         int                 `json:"type"`
	TransferId   string              `json:"transferId"`
	Currency     string              `json:"currency"`
	Amount       decimal.Decimal     `json:"amount"`
	TicketId     string              `json:"ticketId"`
	Channel      string              `json:"channel"`
	ReferenceId  string              `json:"referenceId"`
	PlayerIp     string              `json:"playerIp"`
	GameFeature  string              `json:"gameFeature"`
	TransferTime string              `json:"transferTime"`
	SpecialGame  FastspinSpecialGame `json:"specialGame"`
	RefTicketIds []string            `json:"refTicketIds"`
}

type FastspinSpecialGame struct {
	Type     string `json:"type"`
	Count    int    `json:"count"`
	Sequence int    `json:"sequence"`
}

type FastspinTransferRsp struct {
	SerialNo     string          `json:"serialNo"`
	MerchantCode string          `json:"merchantCode"`
	Code         int             `json:"code"`
	Msg          string          `json:"msg"`
	TransferId   string          `json:"transferId"`
	MerchantTxId string          `json:"merchantTxId"`
	AcctId       string          `json:"acctId"`
	Balance      decimal.Decimal `json:"balance"`
}
