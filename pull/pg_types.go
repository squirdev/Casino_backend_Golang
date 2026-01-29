package pull

import (
	"time"
)

var (
	pgLoc = time.FixedZone("UTC", 8*3600)
)

type pgErrorField struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type pgTransactions struct {
	Data  []pgTransaction `json:"data"`
	Error interface{}     `json:"error"`
}

type pgTransaction struct {
	BetID                        int64   `json:"betId"`
	ParentBetID                  int64   `json:"parentBetId"`
	PlayerName                   string  `json:"playerName"`
	Currency                     string  `json:"currency"`
	GameID                       int     `json:"gameId"`
	Platform                     int     `json:"platform"`
	BetType                      int     `json:"betType"`
	TransactionType              int     `json:"transactionType"`
	BetAmount                    float64 `json:"betAmount"`
	WinAmount                    float64 `json:"winAmount"`
	JackpotRtpContributionAmount float64 `json:"jackpotRtpContributionAmount"`
	JackpotContributionAmount    float64 `json:"jackpotContributionAmount"`
	JackpotWinAmount             float64 `json:"jackpotWinAmount"`
	BalanceBefore                float64 `json:"balanceBefore"`
	BalanceAfter                 float64 `json:"balanceAfter"`
	HandsStatus                  int     `json:"handsStatus"`
	RowVersion                   int64   `json:"rowVersion"`
	BetTime                      int64   `json:"betTime"`
	BetEndTime                   int64   `json:"betEndTime"`
	IsFeatureBuy                 bool    `json:"isFeatureBuy"`
}

// 游戏结果
type pgResults struct {
	BetID            string `json:"betId"`            // 交易单号
	BetAmount        string `json:"betAmount"`        // 投注
	WinAmount        string `json:"winAmount"`        // 盈利
	BalanceAfter     string `json:"balanceAfter"`     // 余额
	IsFeatureBuy     bool   `json:"isFeatureBuy"`     // True：奖金游戏 False：普通旋转
	BetSize          string `json:"betSize"`          // 投注大小
	BetMultiple      string `json:"BetMultiple"`      // 投注倍数
	GameImg          string `json:"gameImg"`          // 游戏图片
	WinningSituation string `json:"winningSituation"` // 赢奖情况
}

type pgUnfinishedTransactions struct {
	Data  []pgUnfinishedTransaction `json:"data"`
	Error interface{}               `json:"error"`
}

type pgUnfinishedTransaction struct {
	ParentBetId                  int64   `json:"parentBetId"`
	GameId                       int     `json:"gameId"`
	TransactionType              int     `json:"transactionType"`
	Platform                     int     `json:"platform"`
	Currency                     string  `json:"currency"`
	BetAmount                    float64 `json:"betAmount"`
	WinAmount                    float64 `json:"winAmount"`
	JackpotRtpContributionAmount float64 `json:"jackpotRtpContributionAmount"`
	JackpotContributionAmount    float64 `json:"jackpotContributionAmount"`
	BalanceBefore                float64 `json:"balanceBefore"`
	BalanceAfter                 float64 `json:"balanceAfter"`
	HandStartTime                int64   `json:"handStartTime"`
	HandEndTime                  int64   `json:"handEndTime"`
}

// 获取玩家未完成的投注的請求參數
type pgUserUnfinishedReq struct {
	OperatorToken string `json:"operator_token"`
	SecretKey     string `json:"secret_key"`
	PlayerName    string `json:"player_name"`
	FromTime      string `json:"from_time"`
	ToTime        string `json:"to_time"`
	GameIds       string `json:"game_ids"`
	Timezone      int    `json:"time_zone"`
}

var gameEnNameMap = map[string]string{
	"1368367": "Alchemy Gold",
	"1":       "Honey Trap Of Diao Chan",
	"2":       "Gem Saviour",
	"3":       "Fortune Gods",
	"6":       "Medusa The Quest Of Perseus",
	"7":       "Medusa The Curse Of Athena",
	"17":      "Wizdom Wonders",
	"18":      "Hood Vs Wolf",
	"20":      "Reel Love",
	"24":      "Win Win Won",
	"25":      "Plushie Frenzy",
	"26":      "Tree Of Fortune",
	"28":      "Hotpot",
	"29":      "Dragon Legend",
	"31":      "Baccarat Deluxe",
	"33":      "Hip Hop Panda",
	"34":      "Legend Of Hou Yi",
	"35":      "Mr Hallowwin",
	"36":      "Prosperity Lion",
	"37":      "Santas Gift Rush",
	"38":      "Gem Saviour Sword",
	"39":      "Piggy Gold",
	"40":      "Jungle Delight",
	"41":      "Symbols Of Egypt",
	"42":      "Ganesha Gold",
	"43":      "Three Monkeys",
	"44":      "Emperors Favour",
	"48":      "Double Fortune",
	"50":      "Journey To The Wealth",
	"53":      "The Great Icescape",
	"54":      "Captains Bounty",
	"57":      "Dragon Hatch",
	"58":      "Vampires Charm",
	"59":      "Ninja Vs Samurai",
	"60":      "Leprechaun Riches",
	"61":      "Flirting Scholar",
	"62":      "Gem Saviour Conquest",
	"63":      "Dragon Tiger Luck",
	"64":      "Muay Thai Champion",
	"65":      "Mahjong Ways",
	"67":      "Shaolin Soccer",
	"68":      "Fortune Mouse",
	"69":      "Bikini Paradise",
	"70":      "Candy Burst",
	"71":      "Cai Shen Wins",
	"73":      "Egypts Book Of Mystery",
	"74":      "Mahjong Ways",
	"75":      "Ganesha Fortune",
	"79":      "Dreams Of Macau",
	"80":      "Circus Delight",
	"82":      "Phoenix Rises",
	"83":      "Wild Fireworks",
	"84":      "Queen Of Bounty",
	"85":      "Genies Wishes",
	"86":      "Galactic Gems",
	"87":      "Treasures Of Aztec",
	"88":      "Jewels Of Prosperity",
	"89":      "Lucky Neko",
	"90":      "Secrets Of Cleopatra",
	"91":      "Guardians Of Ice Fire",
	"92":      "Thai River Wonders",
	"93":      "Opera Dynasty",
	"94":      "Bali Vacation",
	"95":      "Majestic Treasures",
	"97":      "Jack Frosts Winter",
	"98":      "Fortune Ox",
	"100":     "Candy Bonanza",
	"101":     "Rise Of Apollo",
	"102":     "Mermaid Riches",
	"103":     "Crypto Gold",
	"104":     "Wild Bandito",
	"105":     "Heist Stakes",
	"106":     "Ways Of The Qilin",
	"107":     "Legendary Monkey King",
	"108":     "Buffalo Win",
	"109":     "Sushi Oishi",
	"110":     "Jurassic Kingdom",
	"111":     "Groundhog Harvest",
	"112":     "Oriental Prosperity",
	"113":     "Raider Janes Crypt Of Fortune",
	"114":     "Emoji Riches",
	"115":     "Supermarket Spree",
	"116":     "Farm Invaders",
	"117":     "Cocktail Nights",
	"118":     "Mask Carnival",
	"119":     "Spirited Wonders",
	"120":     "The Queens Banquet",
	"121":     "Destiny Of Sun Moon",
	"122":     "Garuda Gems",
	"123":     "Rooster Rumble",
	"124":     "Battleground Royale",
	"125":     "Butterfly Blossom",
	"126":     "Fortune Tiger",
	"127":     "Speed Winner",
	"128":     "Legend Of Perseus",
	"129":     "Win Win Fish Prawn Crab",
	"130":     "Lucky Piggy",
	"132":     "Wild Coaster",
	"135":     "Wild Bounty Showdown",
	"1312883": "Prosperity Fortune Tree",
	"1338274": "Totem Wonders",
	"1340277": "Asgardian Rising",
	"1372643": "Diner Delights",
	"1381200": "Hawaiian Tiki",
	"1397455": "Fruity Candy",
	"1402846": "Midas Fortune",
	"1418544": "Bakery Bonanza",
	"1420892": "Rave Party Fever",
	"1432733": "Mystical Spirits",
	"1448762": "Songkran Splash",
	"1451122": "Dragon Hatch",
	"1473388": "Cruise Royale",
	"1489936": "Ultimate Striker",
	"1492288": "Pinata Wins",
	"1508783": "Wild Ape",
	"1513328": "Super Golf Drive",
	"1529867": "Ninja Raccoon Frenzy",
	"1543462": "Fortune Rabbit",
	"1555350": "Forge Of Wealth",
	"1568554": "Wild Heist Cashout",
	"1572362": "Gladiators Glory",
	"1580541": "Mafia Mayhem",
	"1594259": "Safari Wilds",
	"1601012": "Lucky Clover Lady",
	"1615454": "Werewolfs Hunt",
	"1623475": "Anubis Wrath",
	"1635221": "Zombie Outbreak",
	"1648578": "Shark Bounty",
	"1655268": "Tsar Treasures",
	"1666445": "Chocolate Deluxe",
	"1671262": "Gemstones Gold",
	"1682240": "Cash Mania",
	"1695365": "Fortune Dragon",
	"1702123": "Geishas Revenge",
	"1717688": "Mystic Potion",
	"1727711": "Three Crazy Piggies",
	"1738001": "Chicky Run",
	"1747549": "Wings Of Iguazu",
	"1755623": "Museum Mystery",
	"1760238": "Yakuza Honor",
	"1778752": "Futebol Fever",
	"1786529": "Rio Fantasia",
	"1815268": "Oishi Delights",
	"1799745": "Mr. Treasure`s Fortune",
	"1879752": "Fortune Snake",
	"1850016": "Incan Wonders",
}
