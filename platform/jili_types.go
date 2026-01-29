package platform

import (
	"game/modules"
)

var (
	jiliGameIds = map[int64]string{
		//捕鱼
		1:   modules.JILIFish,
		20:  modules.JILIFish,
		42:  modules.JILIFish,
		32:  modules.JILIFish,
		60:  modules.JILIFish,
		74:  modules.JILIFish,
		71:  modules.JILIFish,
		82:  modules.JILIFish,
		119: modules.JILIFish,
		212: modules.JILIFish,
		289: modules.JILIFish,
		464: modules.JILIFish,
		//老虎机
		2:   modules.JILISlot,
		4:   modules.JILISlot,
		5:   modules.JILISlot,
		6:   modules.JILISlot,
		9:   modules.JILISlot,
		10:  modules.JILISlot,
		13:  modules.JILISlot,
		14:  modules.JILISlot,
		17:  modules.JILISlot,
		21:  modules.JILISlot,
		23:  modules.JILISlot,
		26:  modules.JILISlot,
		27:  modules.JILISlot,
		30:  modules.JILISlot,
		33:  modules.JILISlot,
		35:  modules.JILISlot,
		36:  modules.JILISlot,
		37:  modules.JILISlot,
		38:  modules.JILISlot,
		40:  modules.JILISlot,
		43:  modules.JILISlot,
		44:  modules.JILISlot,
		45:  modules.JILISlot,
		46:  modules.JILISlot,
		47:  modules.JILISlot,
		48:  modules.JILISlot,
		49:  modules.JILISlot,
		51:  modules.JILISlot,
		58:  modules.JILISlot,
		16:  modules.JILISlot,
		67:  modules.JILISlot,
		77:  modules.JILISlot,
		78:  modules.JILISlot,
		85:  modules.JILISlot,
		91:  modules.JILISlot,
		100: modules.JILISlot,
		102: modules.JILISlot,
		103: modules.JILISlot,
		109: modules.JILISlot,
		92:  modules.JILISlot,
		76:  modules.JILISlot,
		108: modules.JILISlot,
		115: modules.JILISlot,
		106: modules.JILISlot,
		110: modules.JILISlot,
		134: modules.JILISlot,
		101: modules.JILISlot,
		87:  modules.JILISlot,
		130: modules.JILISlot,
		116: modules.JILISlot,
		137: modules.JILISlot,
		135: modules.JILISlot,
		153: modules.JILISlot,
		126: modules.JILISlot,
		144: modules.JILISlot,
		142: modules.JILISlot,
		146: modules.JILISlot,
		136: modules.JILISlot,
		145: modules.JILISlot,
		166: modules.JILISlot,
		164: modules.JILISlot,
		183: modules.JILISlot,
		181: modules.JILISlot,
		176: modules.JILISlot,
		223: modules.JILISlot,
		198: modules.JILISlot,
		225: modules.JILISlot,
		172: modules.JILISlot,
		230: modules.JILISlot,
		191: modules.JILISlot,
		193: modules.JILISlot,
		238: modules.JILISlot,
		209: modules.JILISlot,
		303: modules.JILISlot,
		239: modules.JILISlot,
		171: modules.JILISlot,
		214: modules.JILISlot,
		259: modules.JILISlot,
		226: modules.JILISlot,
		228: modules.JILISlot,
		208: modules.JILISlot,
		258: modules.JILISlot,
		252: modules.JILISlot,
		301: modules.JILISlot,
		300: modules.JILISlot,
		372: modules.JILISlot,
		374: modules.JILISlot,
		399: modules.JILISlot,
		299: modules.JILISlot,
		420: modules.JILISlot,
		263: modules.JILISlot,
		180: modules.JILISlot,
		403: modules.JILISlot,
		302: modules.JILISlot,
		240: modules.JILISlot,
		264: modules.JILISlot,
		400: modules.JILISlot,
		375: modules.JILISlot,
		224: modules.JILISlot,
		229: modules.JILISlot,
		232: modules.JILISlot,
		233: modules.JILISlot,
		235: modules.JILISlot,
		236: modules.JILISlot,
		254: modules.JILISlot,
		241: modules.JILISlot,
		242: modules.JILISlot,
		261: modules.JILISlot,
		407: modules.JILISlot,
		469: modules.JILISlot,
		272: modules.JILISlot,
		//棋牌
		61:  modules.JILIPoker,
		62:  modules.JILIPoker,
		63:  modules.JILIPoker,
		66:  modules.JILIPoker,
		118: modules.JILIPoker,
		111: modules.JILIPoker,
		112: modules.JILIPoker,
		113: modules.JILIPoker,
		123: modules.JILIPoker,
		124: modules.JILIPoker,
		152: modules.JILIPoker,
		125: modules.JILIPoker,
		179: modules.JILIPoker,
		197: modules.JILIPoker,
		200: modules.JILIPoker,
		182: modules.JILIPoker,
		204: modules.JILIPoker,
		114: modules.JILIPoker,
		297: modules.JILIPoker,
		262: modules.JILIPoker,
		389: modules.JILIPoker,
		439: modules.JILIPoker,
		397: modules.JILIPoker,
		440: modules.JILIPoker,
		427: modules.JILIPoker,
		305: modules.JILIPoker,
		72:  modules.JILIPoker,
		75:  modules.JILIPoker,
		79:  modules.JILIPoker,
		94:  modules.JILIPoker,
		127: modules.JILIPoker,
		159: modules.JILIPoker,
		160: modules.JILIPoker,
		161: modules.JILIPoker,
		163: modules.JILIPoker,
		199: modules.JILIPoker,
		211: modules.JILIPoker,
		219: modules.JILIPoker,
		220: modules.JILIPoker,
		221: modules.JILIPoker,
		132: modules.JILIPoker,
		231: modules.JILIPoker,
		253: modules.JILIPoker,
		404: modules.JILIPoker,
		//吉利彩票
		122: modules.JILIBingo,
		139: modules.JILIBingo,
		143: modules.JILIBingo,
		148: modules.JILIBingo,
		149: modules.JILIBingo,
		150: modules.JILIBingo,
		151: modules.JILIBingo,
		173: modules.JILIBingo,
		174: modules.JILIBingo,
		177: modules.JILIBingo,
		178: modules.JILIBingo,
		195: modules.JILIBingo,
		216: modules.JILIBingo,
		217: modules.JILIBingo,
	}
	jiliGameTypes = map[int64]string{
		//捕鱼
		1:   modules.GameTypeFish,
		20:  modules.GameTypeFish,
		42:  modules.GameTypeFish,
		32:  modules.GameTypeFish,
		60:  modules.GameTypeFish,
		74:  modules.GameTypeFish,
		71:  modules.GameTypeFish,
		82:  modules.GameTypeFish,
		119: modules.GameTypeFish,
		212: modules.GameTypeFish,
		289: modules.GameTypeFish,
		464: modules.GameTypeFish,
		//老虎机
		2:   modules.GameTypeSlot,
		4:   modules.GameTypeSlot,
		5:   modules.GameTypeSlot,
		6:   modules.GameTypeSlot,
		9:   modules.GameTypeSlot,
		10:  modules.GameTypeSlot,
		13:  modules.GameTypeSlot,
		14:  modules.GameTypeSlot,
		17:  modules.GameTypeSlot,
		21:  modules.GameTypeSlot,
		23:  modules.GameTypeSlot,
		26:  modules.GameTypeSlot,
		27:  modules.GameTypeSlot,
		30:  modules.GameTypeSlot,
		33:  modules.GameTypeSlot,
		35:  modules.GameTypeSlot,
		36:  modules.GameTypeSlot,
		37:  modules.GameTypeSlot,
		38:  modules.GameTypeSlot,
		40:  modules.GameTypeSlot,
		43:  modules.GameTypeSlot,
		44:  modules.GameTypeSlot,
		45:  modules.GameTypeSlot,
		46:  modules.GameTypeSlot,
		47:  modules.GameTypeSlot,
		48:  modules.GameTypeSlot,
		49:  modules.GameTypeSlot,
		51:  modules.GameTypeSlot,
		58:  modules.GameTypeSlot,
		16:  modules.GameTypeSlot,
		67:  modules.GameTypeSlot,
		77:  modules.GameTypeSlot,
		78:  modules.GameTypeSlot,
		85:  modules.GameTypeSlot,
		91:  modules.GameTypeSlot,
		100: modules.GameTypeSlot,
		102: modules.GameTypeSlot,
		103: modules.GameTypeSlot,
		109: modules.GameTypeSlot,
		92:  modules.GameTypeSlot,
		76:  modules.GameTypeSlot,
		108: modules.GameTypeSlot,
		115: modules.GameTypeSlot,
		106: modules.GameTypeSlot,
		110: modules.GameTypeSlot,
		134: modules.GameTypeSlot,
		101: modules.GameTypeSlot,
		87:  modules.GameTypeSlot,
		130: modules.GameTypeSlot,
		116: modules.GameTypeSlot,
		137: modules.GameTypeSlot,
		135: modules.GameTypeSlot,
		153: modules.GameTypeSlot,
		126: modules.GameTypeSlot,
		144: modules.GameTypeSlot,
		142: modules.GameTypeSlot,
		146: modules.GameTypeSlot,
		136: modules.GameTypeSlot,
		145: modules.GameTypeSlot,
		166: modules.GameTypeSlot,
		164: modules.GameTypeSlot,
		183: modules.GameTypeSlot,
		181: modules.GameTypeSlot,
		176: modules.GameTypeSlot,
		223: modules.GameTypeSlot,
		198: modules.GameTypeSlot,
		225: modules.GameTypeSlot,
		172: modules.GameTypeSlot,
		230: modules.GameTypeSlot,
		191: modules.GameTypeSlot,
		193: modules.GameTypeSlot,
		238: modules.GameTypeSlot,
		209: modules.GameTypeSlot,
		303: modules.GameTypeSlot,
		239: modules.GameTypeSlot,
		171: modules.GameTypeSlot,
		214: modules.GameTypeSlot,
		259: modules.GameTypeSlot,
		226: modules.GameTypeSlot,
		228: modules.GameTypeSlot,
		208: modules.GameTypeSlot,
		258: modules.GameTypeSlot,
		252: modules.GameTypeSlot,
		301: modules.GameTypeSlot,
		300: modules.GameTypeSlot,
		372: modules.GameTypeSlot,
		374: modules.GameTypeSlot,
		399: modules.GameTypeSlot,
		299: modules.GameTypeSlot,
		420: modules.GameTypeSlot,
		263: modules.GameTypeSlot,
		180: modules.GameTypeSlot,
		403: modules.GameTypeSlot,
		302: modules.GameTypeSlot,
		240: modules.GameTypeSlot,
		264: modules.GameTypeSlot,
		400: modules.GameTypeSlot,
		375: modules.GameTypeSlot,
		224: modules.GameTypeSlot,
		229: modules.GameTypeSlot,
		232: modules.GameTypeSlot,
		233: modules.GameTypeSlot,
		235: modules.GameTypeSlot,
		236: modules.GameTypeSlot,
		254: modules.GameTypeSlot,
		241: modules.GameTypeSlot,
		242: modules.GameTypeSlot,
		261: modules.GameTypeSlot,
		407: modules.GameTypeSlot,
		469: modules.GameTypeSlot,
		272: modules.GameTypeSlot,
		//棋牌
		61:  modules.GameTypeTable,
		62:  modules.GameTypeTable,
		63:  modules.GameTypeTable,
		66:  modules.GameTypeTable,
		118: modules.GameTypeTable,
		111: modules.GameTypeTable,
		112: modules.GameTypeTable,
		113: modules.GameTypeTable,
		123: modules.GameTypeTable,
		124: modules.GameTypeTable,
		152: modules.GameTypeTable,
		125: modules.GameTypeTable,
		197: modules.GameTypeTable,
		200: modules.GameTypeTable,
		182: modules.GameTypeTable,
		204: modules.GameTypeTable,
		114: modules.GameTypeTable,
		297: modules.GameTypeTable,
		262: modules.GameTypeTable,
		389: modules.GameTypeTable,
		439: modules.GameTypeTable,
		397: modules.GameTypeTable,
		440: modules.GameTypeTable,
		427: modules.GameTypeTable,
		305: modules.GameTypeTable,
		72:  modules.GameTypeTable,
		75:  modules.GameTypeTable,
		79:  modules.GameTypeTable,
		94:  modules.GameTypeTable,
		127: modules.GameTypeTable,
		159: modules.GameTypeTable,
		160: modules.GameTypeTable,
		161: modules.GameTypeTable,
		163: modules.GameTypeTable,
		199: modules.GameTypeTable,
		211: modules.GameTypeTable,
		219: modules.GameTypeTable,
		220: modules.GameTypeTable,
		221: modules.GameTypeTable,
		132: modules.GameTypeTable,
		231: modules.GameTypeTable,
		253: modules.GameTypeTable,
		179: modules.GameTypeTable,
		404: modules.GameTypeTable,
		//彩票
		122: modules.GameTypeLottery,
		139: modules.GameTypeLottery,
		143: modules.GameTypeLottery,
		148: modules.GameTypeLottery,
		149: modules.GameTypeLottery,
		150: modules.GameTypeLottery,
		151: modules.GameTypeLottery,
		173: modules.GameTypeLottery,
		174: modules.GameTypeLottery,
		177: modules.GameTypeLottery,
		178: modules.GameTypeLottery,
		195: modules.GameTypeLottery,
		216: modules.GameTypeLottery,
		217: modules.GameTypeLottery,
	}
	jiliGameNames = map[int64]string{
		//捕鱼
		1:   "Royal Fishing",
		20:  "Bombing Fishing",
		42:  "Dinosaur Tycoon",
		32:  "Jackpot Fishing",
		60:  "Dragon Fortune",
		74:  "Mega Fishing",
		71:  "Boom Legend",
		82:  "Happy Fishing",
		119: "All-star Fishing",
		212: "Dinosaur Tycoon II",
		289: "Ocean King Jackpot",
		464: "Fortune King Jackpot",
		//老虎机",
		2: "Chin Shi Huang",
		4: "God Of Martial",
		5: "Hot Chilli",
		6: "Fortune Tree",
		9: "War Of Dragons",
		//10:  "",
		13:  "Lucky Ball",
		14:  "Hyper Burst",
		17:  "Shanghai Beauty",
		21:  "Fa Fa Fa",
		23:  "Candy Baby",
		26:  "Hawaii Beauty",
		27:  "SevenSevenSeven",
		30:  "Bubble Beauty",
		33:  "FortunePig",
		35:  "Crazy777",
		36:  "Bao boon chin",
		37:  "Night City",
		38:  "Fengshen",
		40:  "Crazy FaFaFa",
		43:  "XiYangYang",
		44:  "DiamondParty",
		45:  "Golden Bank",
		46:  "Dragon Treasure",
		47:  "Charge Buffalo",
		48:  "Lucky Goldbricks",
		49:  "Super Ace",
		51:  "Money Coming",
		58:  "Golden Queen",
		16:  "Jungle King",
		77:  "Boxing King",
		78:  "Secret Treasure",
		85:  "Pharaoh Treasure",
		91:  "Lucky Coming",
		100: "Super Rich",
		102: "Roma X",
		103: "Golden Empire",
		109: "Fortune Gems",
		92:  "Crazy Hunter",
		76:  "Party Night",
		108: "Magic Lamp",
		115: "Agent Ace",
		106: "TWINWINS",
		110: "Ali Baba",
		134: "Mega Ace",
		101: "Medusa",
		87:  "Book of Gold",
		130: "Thor X",
		116: "Happy Taxi",
		137: "Gold Rush",
		135: "Mayan Empire",
		153: "Crazy Pusher",
		126: "Bone Fortune",
		144: "JILI CAISHEN",
		142: "Bonus Hunter",
		146: "World Cup",
		136: "Samba",
		145: "Neko Fortune",
		166: "Wild Racer",
		164: "Pirate Queen",
		183: "Golden Joker",
		181: "Wild Ace",
		176: "Master Tiger",
		223: "Fortune Gems 2",
		198: "Sweet Land",
		225: "Cricket King 18",
		172: "Elf Bingo",
		230: "Cricket Sah 75",
		191: "Golden Temple",
		193: "Devil Fire",
		238: "Bangla Beauty",
		209: "Aztec Priestess",
		303: "Fortune Monkey",
		239: "Dabanggg",
		171: "Sin City",
		214: "King Arthur",
		259: "Charge Buffalo Ascent",
		226: "Witches Night",
		228: "Arena Fighter",
		208: "Trial of Phoenix",
		258: "Devil Fire 2",
		252: "Zeus",
		301: "Jackpot Joker",
		300: "Fortune Gems 3",
		299: "Potion Wizard",
		420: "Crazy Hunter 2",
		263: "The Pig House",
		180: "Legacy of Egypt",
		403: "Super Ace Deluxe",
		302: "Money Coming Expand Bets",
		240: "Party Star",
		264: "Egypt's Glow",
		400: "3 Lucky Piggy",
		375: "Poseidon",
		372: "3 Pot Dragons",
		379: "Money Pot",
		324: "Nightfall Hunting",
		376: "Shōgun",
		421: "Lucky Jaguar",
		374: "Lucky Doggy",
		378: "Golden Bank 2",
		422: "Fruity Wheel",
		377: "Safari Mystery",
		307: "Treasure Quest",
		392: "Coin Tree",
		485: "3 Coin Wild Horse",
		517: "Roma X Deluxe",
		409: "Super Ace Joker",
		523: "Fortune Coins",
		460: "3 Charge Buffalo",
		224: "Go Rush",
		229: "Mines",
		232: "Tower",
		233: "HILO",
		235: "Limbo",
		236: "Wheel",
		254: "Mines Gold",
		241: "Keno",
		242: "Plinko",
		261: "Crash Bonus",
		407: "Crash Goal",
		469: "Crash Cricket",
		272: "Keno Bonus Number",
		//棋牌",
		61:  "龙虎竞猜",
		62:  "骰子竞猜",
		63:  "扑克竞猜",
		66:  "数字竞猜",
		118: "大小竞猜",
		111: "Number King",
		112: "Journey West M",
		113: "Poker King",
		123: "Dragon & Tiger",
		122: "iRich Bingo",
		124: "7up7down",
		152: "Baccarat",
		139: "Fortune Bingo",
		125: "Sic Bo",
		151: "Super Bingo",
		148: "Bingo Carnaval",
		179: "Win Drop",
		150: "Lucky Bingo",
		174: "Jackpot Bingo",
		197: "Color Game",
		178: "Go Goal Bingo",
		149: "Calaca Bingo",
		200: "PAPPU",
		173: "West Hunter Bingo",
		177: "Bingo Adventure",
		182: "Golden Land",
		216: "Candyland Bingo",
		204: "Color Prediction",
		217: "Magic Lamp Bingo",
		195: "Pearls of Bingo",
		114: "European Roulette",
		297: "Jogo do Bicho",
		262: "Speed Baccarat",
		389: "Fish Prawn Crab",
		439: "Super Ace Scratch",
		397: "Jhandi Munda",
		440: "Boxing Extravaganza",
		427: "Thai Hilo",
		305: "Super E-Sabong",
		72:  "TeenPatti",
		75:  "AK47",
		79:  "Andar Bahar",
		94:  "Rummy",
		127: "Callbreak",
		143: "Bonus Bingo",
		159: "TeenPatti Joker",
		160: "Callbreak Quick",
		161: "TeenPatti 20-20",
		163: "Ludo Quick",
		199: "Tongits Go",
		211: "Pusoy Go",
		219: "Blackjack",
		220: "Blackjack Lucky Ladies",
		221: "MINI FLUSH",
		132: "Pool Rummy",
		231: "Caribbean Stud Poker",
		253: "Video Poker",
		404: "Ultimate Texas Hold'em",
		542: "Super Ace 2",
	}
)

type JILILoginRsp struct {
	ErrorCode int    `json:"ErrorCode"`
	Message   string `json:"Message"`
	Data      string `json:"Data"`
}

type JILIAuthReq struct {
	ReqId string `json:"reqId"`
	Token string `json:"token"`
}

type JILIAuthRsp struct {
	ErrorCode int     `json:"errorCode"`
	Message   string  `json:"message"`
	Username  string  `json:"username"`
	Currency  string  `json:"currency"`
	Balance   float64 `json:"balance"`
	Token     string  `json:"token"`
}

type JILIBetReq struct {
	ReqId         string        `json:"reqId"`
	Token         string        `json:"token"`
	Currency      string        `json:"currency"`
	Game          int64         `json:"game"`
	Round         int64         `json:"round"`
	TransactionId int64         `json:"transactionId"`
	WagersTime    int64         `json:"wagersTime"`
	BetAmount     float64       `json:"betAmount"`
	WinLoseAmount float64       `json:"winloseAmount"`
	FreeSpinData  *FreeSpinData `json:"freeSpinData"`
}

type FreeSpinData struct {
	ReferenceId string  `json:"referenceId"`
	Remain      int64   `json:"remain"`
	OriginalBet float64 `json:"originalBet"`
	Deduct      int64   `json:"deduct"`
}

type JILIBetRsp struct {
	ErrorCode int     `json:"errorCode"`
	Message   string  `json:"message"`
	Username  string  `json:"username"`
	Currency  string  `json:"currency"`
	Balance   float64 `json:"balance"`
	TxId      int64   `json:"txId"`
	Token     string  `json:"token"`
}

type JILICancelBetReq struct {
	ReqId         string  `json:"reqId"`
	Token         string  `json:"token"`
	UserId        string  `json:"userId"`
	Currency      string  `json:"currency"`
	Game          int64   `json:"game"`
	Round         int64   `json:"round"`
	BetAmount     float64 `json:"betAmount"`
	WinLoseAmount float64 `json:"winloseAmount"`
}

type JILICancelBetRsp struct {
	ErrorCode int     `json:"errorCode"`
	Message   string  `json:"message"`
	Username  string  `json:"username"`
	Currency  string  `json:"currency"`
	Balance   float64 `json:"balance"`
	TxId      int64   `json:"txId"`
}

type JILISessionBetReq struct {
	ReqId         string        `json:"reqId"`
	Token         string        `json:"token"`
	Currency      string        `json:"currency"`
	Game          int64         `json:"game"`
	Round         int64         `json:"round"`
	Offline       bool          `json:"offline"`
	WagersTime    int64         `json:"wagersTime"`
	BetAmount     float64       `json:"betAmount"`
	WinLoseAmount float64       `json:"winloseAmount"`
	SessionId     int64         `json:"sessionId"`
	Ty            int           `json:"type"`
	Turnover      float64       `json:"turnover"`
	Preserve      float64       `json:"preserve"`
	FreeSpinData  *FreeSpinData `json:"freeSpinData"`
}

type JILISessionBetRsp struct {
	ErrorCode int     `json:"errorCode"`
	Message   string  `json:"message"`
	Username  string  `json:"username"`
	Currency  string  `json:"currency"`
	Balance   float64 `json:"balance"`
	TxId      int64   `json:"txId"`
	Token     string  `json:"token"`
}

type JILICancelSessionBetReq struct {
	ReqId         string  `json:"reqId"`
	Token         string  `json:"token"`
	UserId        string  `json:"userId"`
	Currency      string  `json:"currency"`
	Game          int64   `json:"game"`
	Round         int64   `json:"round"`
	BetAmount     float64 `json:"betAmount"`
	WinLoseAmount float64 `json:"winloseAmount"`
	SessionId     int64   `json:"sessionId"`
	Ty            int     `json:"type"`
	Preserve      float64 `json:"preserve"`
}

type JILICancelSessionBetRsp struct {
	ErrorCode int     `json:"errorCode"`
	Message   string  `json:"message"`
	Username  string  `json:"username"`
	Currency  string  `json:"currency"`
	Balance   float64 `json:"balance"`
	TxId      int64   `json:"txId"`
}
