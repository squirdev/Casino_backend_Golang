package platform

var bngGameName = map[string]string{
	"250": "Candy Boom",
	"318": "Coin UP: Hot Fire",
	"444": "Rocket Wins",
	"272": "Aztec Fire",
	"181": "Great Panda: Hold and Win",
	"283": "Rio Gems",
	"387": "Super Hot Chilli",
	"216": "Wolf Saga",
	"157": "Book of Sun Multichance",
	"285": "Goddess of Egypt",
	"359": "Gold Nuggets",
	"270": "Lotus Charm",
	"372": "3 Clover Pots",
	"175": "777 Gems ReSpin",
	"308": "Forest Spirit",
	"286": "Sunlight Princess",
	"276": "Green Chilli",
	"369": "Sky Pearls",
	"173": "Sun of Egypt: Hold and Win",
	"296": "Tiger Gems",
	"442": "3 African Drums",
	"187": "Aztec Sun",
	"287": "Boom! Boom! Gold!",
	"377": "Fishin' Bear",
	"242": "Tiger Jungle",
	"265": "Caishen Wealth",
	"436": "China Festival",
	"441": "Hawaii Riches",
	"262": "Sun of Egypt 3",
	"300": "Coin Volcano",
	"266": "Magic Apple 2",
	"183": "Moon Sisters",
	"384": "Golden Teapot",
	"269": "Eggs of Gold",
	"288": "Egypt Fire",
	"249": "Gold Express",
	"261": "Happy Fish",
	"228": "Hit the Gold!",
	"209": "Tiger Stone",
	"389": "777 Fruity Classic",
	"291": "Dragon Wealth",
	"301": "Grab the Gold!",
	"236": "3 Coins: Egypt",
	"305": "3 Hot Chillies",
	"312": "Green Chilli 2",
	"280": "Hit more Gold!",
	"357": "Olaf Viking",
	"400": "3 Pots of Egypt",
	"316": "Grab more Gold!",
	"212": "3 Coins",
	"274": "Big Heist",
	"302": "Lady Fortune",
	"292": "Maya Sun",
	"393": "Storm of Olympus",
	"197": "15 Dragon Pearls",
	"356": "Crystal Scarabs",
	"391": "Lucky Penny",
	"231": "Scarab Boost",
	"355": "African Spirit Sticky Wilds",
	"254": "Black Wolf",
	"396": "Hot Fire Fruits",
	"379": "Lamp of Wonder",
	"168": "Scarab Riches",
	"360": "Sun of Egypt 4 - Hold & Win",
	"200": "Thunder of Olympus",
	"376": "3 China Pots",
	"385": "Coin UP: Lightning",
	"151": "Dragon Pearls: Hold and Win",
	"217": "Super Rich God: Hold and Win",
	"178": "Tiger's Gold",
	"252": "Golden Dancing Lion",
	"437": "Lava Coins",
	"245": "Lord Fortune 2",
	"297": "More Magic Apple",
	"166": "Olympian Gods",
	"368": "3 Egypt Chests",
	"256": "Queen Of The Sun",
	"433": "3 Coin Volcano械s",
	"317": "Aztec Fire 2",
	"259": "Pearl Diver 2: Treasure Chest",
	"381": "Super Sticky Piggy",
	"233": "Wukong",
	"184": "Book of Sun: Choice",
	"395": "Fortune Globe",
	"237": "Wolf Night",
	"392": "Amazon Spirit",
	"190": "Buddha Fortune",
	"382": "Sky Coins",
	"202": "Sun of Egypt 2",
	"189": "Super Marble",
	"309": "Black Wolf 2",
	"244": "Book of Wizard",
	"315": "Little Farm",
	"313": "777 Coins",
	"370": "Lion Coins",
	"219": "Magic Apple",
	"201": "Scarab Temple",
	"278": "Sticky Piggy",
	"846": "Coin Volcano 2: Hold and Win",
	"581": "Pink Joker: Hold and Win",
	"660": "25 Cookies: Hit the Bonus",
}

// Login 请求结构
type BngLoginRequest struct {
	Name         string       `json:"name"`
	UID          string       `json:"uid"`  // [0-9a-zA-Z]{32}
	CAt          string       `json:"c_at"` // ISO-8601 datetime
	SentAt       string       `json:"sent_at"`
	Session      string       `json:"session"` // [0-9a-zA-Z]{32}
	Token        string       `json:"token"`
	GameID       string       `json:"game_id"`
	GameName     string       `json:"game_name"`
	ProviderID   string       `json:"provider_id"`
	ProviderName string       `json:"provider_name"`
	Args         BngLoginArgs `json:"args"`
}

// Login 请求参数
type BngLoginArgs struct {
	Platform string `json:"platform"` // "DESKTOP" 或 "MOBILE"
}

type BngBalanceRequest struct {
	Name         string    `json:"name"`
	UID          string    `json:"uid"`  // [0-9a-zA-Z]{32}
	CAt          string    `json:"c_at"` // ISO-8601 datetime
	SentAt       string    `json:"sent_at"`
	Session      string    `json:"session"` // [0-9a-zA-Z]{32}
	Token        string    `json:"token"`
	GameID       string    `json:"game_id"`
	GameName     string    `json:"game_name"`
	ProviderID   string    `json:"provider_id"`
	ProviderName string    `json:"provider_name"`
	Args         BngPlayer `json:"args"`
}

// Transaction 请求结构
type BngTransactionRequest struct {
	Name         string             `json:"name"`
	UID          string             `json:"uid"`  // [0-9a-zA-Z]{32}
	CAt          string             `json:"c_at"` // ISO-8601 datetime
	SentAt       string             `json:"sent_at"`
	Session      string             `json:"session"` // [0-9a-zA-Z]{32}
	Token        string             `json:"token"`
	GameID       string             `json:"game_id"`
	GameName     string             `json:"game_name"`
	ProviderID   string             `json:"provider_id"`
	ProviderName string             `json:"provider_name"`
	Args         BngTransactionArgs `json:"args"`
}

// Transaction 请求参数
type BngTransactionArgs struct {
	Bet           interface{}  `json:"bet"`
	Win           interface{}  `json:"win"`
	RoundStarted  bool         `json:"round_started"`
	RoundFinished bool         `json:"round_finished"`
	RoundID       int64        `json:"round_id"` // biginteger
	Bonus         BngBonusArgs `json:"bonus"`
	Player        BngPlayer    `json:"player"`
	Tag           string       `json:"tag"`
}

type BngRollbackRequest struct {
	Name         string          `json:"name"`
	UID          string          `json:"uid"`  // [0-9a-zA-Z]{32}
	CAt          string          `json:"c_at"` // ISO-8601 datetime
	SentAt       string          `json:"sent_at"`
	Session      string          `json:"session"` // [0-9a-zA-Z]{32}
	Token        string          `json:"token"`
	GameID       string          `json:"game_id"`
	GameName     string          `json:"game_name"`
	ProviderID   string          `json:"provider_id"`
	ProviderName string          `json:"provider_name"`
	Args         BngRollbackArgs `json:"args"`
}

type BngRollbackArgs struct {
	Uid           string      `json:"transaction_uid"`
	Bet           interface{} `json:"bet"`
	Win           interface{} `json:"win"`
	RoundStarted  bool        `json:"round_started"`
	RoundFinished bool        `json:"round_finished"`
	RoundID       int64       `json:"round_id"`
	Player        BngPlayer   `json:"player"`
	Tag           string      `json:"tag"`
}

// 奖励相关参数
type BngBonusArgs struct {
	Campaign   string `json:"campaign"`
	Source     string `json:"source"`   // "OPERATOR" 或 "PROVIDER"
	BonusID    int64  `json:"bonus_id"` // biginteger
	ExtBonusID string `json:"ext_bonus_id"`
	BonusType  string `json:"bonus_type"`
	Event      string `json:"event"`
	StartDate  string `json:"start_date"` // ISO-8601 或 null
	EndDate    string `json:"end_date"`
	TotalBet   string `json:"total_bet"` // decimal string 或 null
	TotalWin   string `json:"total_win"`
	PlayedBet  string `json:"played_bet"`
	PlayedWin  string `json:"played_win"`
	Status     string `json:"status"` // "STARTED" 或 "FINISHED"
}

type BngPlayer struct {
	ID       string `json:"id"`
	Currency string `json:"currency"` // ISO-4217
	Mode     string `json:"mode"`
	IsTest   bool   `json:"is_test"`
	Brand    string `json:"brand"`
}

// 通用响应结构
type BngResponse struct {
	UID     string      `json:"uid"`
	Balance BngBalance  `json:"balance,omitempty"`
	Tag     string      `json:"tag"`
	Player  BngPlayer   `json:"player,omitempty"`
	CAt     string      `json:"c_at"`
	SentAt  string      `json:"sent_at"`
	Error   interface{} `json:"error,omitempty"`
}

// 余额信息
type BngBalance struct {
	Value   string `json:"value"`   // decimal string
	Version int64  `json:"version"` // biginteger
}

const (
	BngErrorCodeAllowedExceed string = "GAME_NOT_ALLOWED"
	BngErrorCodeInvalidExceed string = "INVALID_TOKEN"
	BngErrorCodeExpiredExceed string = "EXPIRED_TOKEN"
	BngErrorCodeTimeExceed    string = "TIME_EXCEED"
	BngErrorCodeLossExceed    string = "LOSS_EXCEED"
	BngErrorCodeBetExceed     string = "BET_EXCEED"
	BngErrorCodeFundsExceed   string = "FUNDS_EXCEED"
	BngErrorCodeOtherExceed   string = "OTHER_EXCEED"
)

type BngError struct {
	Code string `json:"code"`
}
