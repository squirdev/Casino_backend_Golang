package utils

import (
	"github.com/shopspring/decimal"
)

// 娱乐城及小游戏icon
var CasinoIcon = map[string]string{
	"1":  "/games/e-gmae.webp",       // 娱乐城默认图标
	"2":  "/games/plinko.webp",       // 弹球
	"3":  "/games/mines.webp",        // 扫雷
	"4":  "/games/limbo.webp",        // 炫舞
	"5":  "/games/hilo.webp",         // 希洛
	"6":  "/games/dice.webp",         // 骰子
	"7":  "/games/crash.webp",        // 碰碰车
	"8":  "/games/blackjack.webp",    // 纸牌
	"9":  "/games/dragon-tower.webp", // 龙塔
	"10": "/games/keno.webp",         // keno
	"11": "/games/wheel.webp",        // wheel
}

// 体育icon
var SportsIcon = map[string]string{
	"0":  "/games/MultipleBets",     // 复式投注
	"1":  "/games/soccerBall.png",   // 足球
	"2":  "/games/basketball.png",   // 篮球
	"3":  "/games/basketball.png",   // 网球
	"6":  "/games/tennisBalls",      // 田径
	"7":  "/games/shuttlecock",      // 羽毛球
	"8":  "/games/soccer",           // 棒球
	"11": "/games/launchAttack",     // 拳击
	"13": "/games/cricket",          // 板球
	"15": "/games/airTicket",        // 飞镖
	"18": "/games/plinko.webp",      // 草地曲棍球
	"19": "/games/GaelicSoccer",     // 美式足球
	"21": "/games/golf",             // 高尔夫球
	"23": "/games/teamHandball",     // 手球
	"25": "/games/iceHockey",        // 冰上曲棍球
	"29": "/games/aurace",           // 赛车运动
	"31": "/games/AmericanFootball", // 橄榄球
	"32": "/games/plinko.webp",      // 帆船
	"34": "/games/plinko.webp",      // 斯诺克 / 英式台球
	"36": "/games/ping-pong",        // 乒乓球
	"39": "/games/plinko.webp",      // 虚拟足球
	"40": "/games/badminton",        // 排球
	"41": "/games/polo",             // 水球
	"43": "/games/plinko.webp",      // 虚拟篮球
	"44": "/games/plinko.webp",      // 虚拟世界杯
	"45": "/games/plinko.webp",      // 娱乐投注
	"46": "/games/plinko.webp",      // 虚拟国家杯
	"47": "/games/plinko.webp",      // 虚拟足球英格兰联赛
	"49": "/games/plinko.webp",      // 虚拟足球西班牙友谊赛
	"51": "/games/plinko.webp",      // 金融投注
	"52": "/games/plinko.webp",      // 虚拟足球西班牙联赛
	"53": "/games/plinko.webp",      // 虚拟足球意大利联赛
	"56": "/games/cricket",          // 专业板球
	"57": "/games/plinko.webp",      // 赛马
	"58": "/games/plinko.webp",      // 赛狗
	"59": "/games/cricket",          // 网络板球
}

func BetLogBFAdd(bf string) bool {
	return MerchantRedis.BFAdd(Ctx, "gmr:bf", bf).Val()
}

func FactorCount(b, p decimal.Decimal) decimal.Decimal {
	// 投注、输赢
	// 乘数 投注+输赢）/投注 (投注为0时，乘数为0)
	if !b.IsZero() {
		return b.Add(p).Div(b).Round(2)
	}

	return decimal.Zero
}
