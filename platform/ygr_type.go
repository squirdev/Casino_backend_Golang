package platform

import (
	"game/modules"
)

type YGRStatus struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	DateTime  string `json:"dateTime"`
	TraceCode string `json:"traceCode"`
}

type YGRCreateTokenResp struct {
	Data   YGRCreateTokenData `json:"data"`
	Status YGRStatus          `json:"status"`
}

type YGRCreateTokenData struct {
	ConnectToken string `json:"connectToken"`
}

type YGRAuthTokenResp struct {
	Data   YGRAuthTokenData `json:"data"`
	Status YGRStatus        `json:"status"`
}

type YGRAuthTokenData struct {
	GameID   string  `json:"gameId"`
	UserID   string  `json:"userId"`
	Nickname string  `json:"nickname"`
	OwnerID  string  `json:"ownerId"`
	ParentID string  `json:"parentId"`
	Currency string  `json:"currency"`
	Amount   float64 `json:"amount"`
}

type YGRTokenAmountResp struct {
	Data   YGRTokenAmountData `json:"data"`
	Status YGRStatus          `json:"status"`
}

type YGRTokenAmountData struct {
	Currency string  `json:"currency"`
	Amount   float64 `json:"amount"`
}

type DeleteTokenResp struct {
	Data   YGRDeleteData `json:"data"`
	Status YGRStatus     `json:"status"`
}

type YGRDeleteData struct{}

type YGRGameRecordReq struct {
	ConnectToken  string  `json:"connectToken"`
	TransID       string  `json:"transID"`
	RoundID       string  `json:"roundID"`
	BetAmount     float64 `json:"betAmount"`
	PayoutAmount  float64 `json:"payoutAmount"`
	WinLoseAmount float64 `json:"winLoseAmount"`
	WagersTime    string  `json:"wagersTime"`
}

type YGRGameResultResp struct {
	Data   YGRGameResultData `json:"data"`
	Status YGRStatus         `json:"status"`
}

type YGRGameResultData struct {
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
}

var ygrGameIds = map[string]string{
	"101": modules.YGRSlot,
	"100": modules.YGRSlot,
	"099": modules.YGRSlot,
	"098": modules.YGRSlot,
	"097": modules.YGRSlot,
	"096": modules.YGRSlot,
	"095": modules.YGRSlot,
	"094": modules.YGRSlot,
	"093": modules.YGRSlot,
	"092": modules.YGRSlot,
	"091": modules.YGRSlot,
	"090": modules.YGRSlot,
	"089": modules.YGRSlot,
	"088": modules.YGRSlot,
	"087": modules.YGRSlot,
	"086": modules.YGRSlot,
	"085": modules.YGRSlot,
	"084": modules.YGRSlot,
	"083": modules.YGRSlot,
	"082": modules.YGRSlot,
	"081": modules.YGRSlot,
	"080": modules.YGRSlot,
	"079": modules.YGRSlot,
	"078": modules.YGRSlot,
	"077": modules.YGRSlot,
	"076": modules.YGRSlot,
	"075": modules.YGRSlot,
	"074": modules.YGRSlot,
	"073": modules.YGRSlot,
	"072": modules.YGRSlot,
	"071": modules.YGRSlot,
	"070": modules.YGRFish,
	"069": modules.YGRSlot,
	"068": modules.YGRFish,
	"067": modules.YGRSlot,
	"066": modules.YGRSlot,
	"065": modules.YGRSlot,
	"064": modules.YGRSlot,
	"063": modules.YGRSlot,
	"062": modules.YGRSlot,
	"060": modules.YGRFish,
	"059": modules.YGRSlot,
	"058": modules.YGRSlot,
	"057": modules.YGRSlot,
	"056": modules.YGRSlot,
	"055": modules.YGRSlot,
	"054": modules.YGRSlot,
	"053": modules.YGRSlot,
	"052": modules.YGRFish,
	"051": modules.YGRSlot,
	"050": modules.YGRSlot,
	"049": modules.YGRSlot,
	"048": modules.YGRSlot,
	"047": modules.YGRSlot,
	"046": modules.YGRSlot,
	"045": modules.YGRSlot,
	"044": modules.YGRSlot,
	"043": modules.YGRSlot,
	"042": modules.YGRSlot,
	"041": modules.YGRSlot,
	"040": modules.YGRSlot,
	"039": modules.YGRSlot,
	"038": modules.YGRSlot,
	"037": modules.YGRSlot,
	"036": modules.YGRSlot,
	"035": modules.YGRSlot,
	"033": modules.YGRSlot,
	"032": modules.YGRSlot,
	"031": modules.YGRSlot,
	"030": modules.YGRFish,
	"029": modules.YGRSlot,
	"028": modules.YGRSlot,
	"027": modules.YGRSlot,
	"026": modules.YGRSlot,
	"025": modules.YGRSlot,
	"024": modules.YGRSlot,
	"023": modules.YGRSlot,
	"022": modules.YGRSlot,
	"021": modules.YGRSlot,
	"020": modules.YGRFish,
	"018": modules.YGRFish,
	"017": modules.YGRFish,
	"016": modules.YGRSlot,
	"012": modules.YGRFish,
	"004": modules.YGRSlot,
	"001": modules.YGRSlot,
}

var ygrGameName = map[string]string{
	"101": "Loong Fa Le",
	"100": "Captain Whale",
	"099": "Magic Treasure",
	"098": "Dinosaur Egg 2",
	"097": "Maya Golden City6",
	"096": "GOLDEN PHARAOH",
	"095": "Cash Maker 2",
	"094": "GOLDEN KINGDOM",
	"093": "Lucky Star2",
	"092": "Greek Mythology",
	"091": "R One",
	"090": "Maya Golden City5",
	"089": "Lucky Fortune God",
	"088": "Fortune Rolling",
	"087": "GO NEKO",
	"086": "Wealth Potion",
	"085": "R!CH",
	"084": "Maya Golden City4",
	"083": "ROMA GEMS",
	"082": "CASH RICH",
	"081": "Bison Gallop",
	"080": "FRENZY MONEY",
	"079": "Legendary Shaman",
	"078": "Super Neko",
	"077": "Cash Maker",
	"076": "Golden Bay Sands",
	"075": "Maya Golden City3",
	"074": "Bounty Pirate",
	"073": "Neon Night",
	"072": "Temple Adventure",
	"071": "Maya Golden City2",
	"070": "Make a Killing Fishing",
	"069": "Barista BONANZA",
	"068": "Fortune Fishing",
	"067": "Night of Millionaire",
	"066": "Chain Spin",
	"065": "MonteZuma's Treasure",
	"064": "Fruit & BAR",
	"063": "MahJong God",
	"062": "Maya Golden City",
	"060": "Captain Fishing",
	"059": "Cone BONANZA",
	"058": "Fu Lu Shou",
	"057": "Fish Prawn Crab",
	"056": "Treasure of Dragon",
	"055": "Lucky Doll",
	"054": "Dog's Vacation",
	"053": "Puffy Paradise",
	"052": "LongYa Fishing",
	"051": "100x Lions 7",
	"050": "10x Lions 7",
	"049": "100x Diamond 7",
	"048": "Bank Robbery",
	"047": "Pinball Fun",
	"046": "Scratch & Win",
	"045": "Rich Mahjong 2",
	"044": "Candy Xmas",
	"043": "Lucky Star",
	"042": "Cleopatra",
	"041": "Money Rush",
	"040": "Super More Cash II",
	"039": "Sabong",
	"038": "Muay Thai",
	"037": "Rocket Challenge",
	"036": "10x Diamond 7",
	"035": "Fortune God Coming",
	"033": "Piggy Bank",
	"032": "Piggy Boom",
	"031": "Gold Panda Rush",
	"030": "Chill Fishing",
	"029": "777 More Cash",
	"028": "Fortune Lucky 7",
	"027": "Lucky Dragon Ball 7",
	"026": "Rainbow & Clover 7",
	"025": "Super Fire 7",
	"024": "Lightning Respin 7",
	"023": "5X Diamond 7",
	"022": "Koi Respin 7",
	"021": "Fortune Lions 7",
	"020": "Zuma's Honor",
	"018": "Dragon Zuma",
	"017": "Insect Master",
	"016": "Rich Mahjong",
	"012": "Pirates Fishing",
	"004": "Fortune Mahjong",
	"001": "Long Long Long 2",
}
