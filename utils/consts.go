package utils

import (
	"game/modules"
	"time"

	"github.com/shopspring/decimal"
)

const (
	TransferIn  = "1"
	TransferOut = "2"
)

var (
	LockTimeout  = 20 * time.Second
	ShareWallets = map[string]string{
		modules.JDBSlot:   modules.JDBFish,
		modules.JDBSpribe: modules.JDBFish,
		modules.FCSlot:    modules.FCFish,
	}
	GameMap     = map[string]modules.Game{}
	One         = decimal.NewFromInt(1)
	Five        = decimal.NewFromInt(5)
	Hundred     = decimal.NewFromInt(100)
	Thousand    = decimal.NewFromInt(1000)
	TenThousand = decimal.NewFromInt(10000)
	Million     = decimal.NewFromInt(1000000)
)

const (
	OrderStateRunning   = 1 //待结算
	OrderStateSettled   = 2 //已结算
	OrderStateCancelled = 3 //已取消
	OrderStateResettled = 4 //已重新结算
)

// GameIdMap 合併所有來自不同供應商的遊戲ID映射
var GameIdMap = mergeMaps(
	pgGameIdMap,
	jiliGameIdMap,
	cq9GameIdMap,
	evoGameIdMap,
	jdbGameIdMap,
	ppGameIdMap,
	fcGameIdMap,
	ygrGameIdMap,
	yellowbetGameIdMap,
	sexyGameIdMap,
	habaneroGameIdMap,
	bngGameIdMap,
	tpgGameIdMap,
	RtgGameIdMap,
	funkyGameIdMap,
	weGameIdMap,
	geminiGameIdMap,
	hacksawGameIdMap,
	betbyGameIdMap,
	playtechGameIdMap,
	uuGameIdMap,
	playstarGameIdMap,
	galaxsysGameIdMap,
	fastspinGameIdMap,
)

// PlatformMap 合併所有來自不同供應商的平台映射
var PlatformMap = mergeMaps(
	pgPlatformMap,
	jiliPlatformMap,
	cq9PlatformMap,
	evoPlatformMap,
	jdbPlatformMap,
	ppPlatformMap,
	fcPlatformMap,
	ygrPlatformMap,
	yellowbetPlatformMap,
	sexyPlatformMap,
	habaneroPlatformMap,
	bngPlatformMap,
	tpgPlatformMap,
	rtgPlatformMap,
	funkyPlatformMap,
	wePlatformMap,
	geminiPlatformMap,
	hacksawPlatformMap,
	betbyPlatformMap,
	playtechPlatformMap,
	uuPlatformMap,
	playstarPlatformMap,
	galaxsysPlatformMap,
	fastspinPlatformMap,
)

var NodeBDispatch = map[string]bool{
	"cq9":       true,
	"jili":      true,
	"fc":        true,
	"yellowbat": true,
	"tpg":       true,
	"habanero":  true,
	"jdb":       true,
	"pg":        true,
	"pp":        true,
	"ygr":       true,
	"bng":       true,
	//"evo":       true,
	"uu":       true,
	"playstar": true,
	"op":       true,
	"panda":    true,
	"hacksaw":  true,
	"gemini":   true,
	"fastspin": true,
	"playtech": true,
	"funky":    true,
}

// 定義一個輔助函數來合併多個map
func mergeMaps(maps ...map[string]string) map[string]string {
	result := make(map[string]string)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}
