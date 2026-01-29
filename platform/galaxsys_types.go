package platform

import (
	"fmt"
	"game/utils"

	"github.com/valyala/fasthttp"
)

var GalaxsysSlot = "334"

// GalaxsysGameLaunchParams Game Launch API 请求参数
type GalaxsysGameLaunchParams struct {
	GID string `json:"gid"` // 游戏ID
	PLM string `json:"plm"` // 平台模式：1=真实模式，2=演示模式
	TKN string `json:"tkn"` // 玩家会话令牌
	D   string `json:"d"`   // 设备标识（可选）
	DVT string `json:"dvt"` // 设备类型：1=桌面，2=移动
	LNG string `json:"lng"` // 语言：zh-CN=简体中文，en-US=英语
	OID string `json:"oid"` // 运营商ID
	HMU string `json:"hmu"` // 主页URL
	DPU string `json:"dpu"` // 存款页面URL（可选）
	LOU string `json:"lou"` // 登出页面URL（可选）
	THM string `json:"thm"` // 主题设置（可选）
}

// GalaxsysAuthenticateRequest 用户认证请求
type GalaxsysAuthenticateRequest struct {
	TKN  string `json:"tkn"`  // 玩家会话令牌
	PRID int    `json:"prid"` // 游戏提供商ID
}

// GalaxsysAuthenticateResponse 用户认证响应
type GalaxsysAuthenticateResponse struct {
	Err int     `json:"err"` // 响应代码 (1=成功)
	Msg string  `json:"msg"` // 消息
	TKN string  `json:"tkn"` // 新令牌 (required)
	PID string  `json:"pid"` // 玩家ID (required)
	CID string  `json:"cid"` // 货币标识符 (required)
	BLN float64 `json:"bln"` // 玩家余额 (required)
	ISR bool    `json:"isr"` // 布尔值 (required)
}

// GalaxsysGetBalanceRequest 获取余额请求
type GalaxsysGetBalanceRequest struct {
	TKN string `json:"tkn"` // 玩家会话令牌
}

// GalaxsysGetBalanceResponse 获取余额响应
type GalaxsysGetBalanceResponse struct {
	Code    int     `json:"code"`    // 响应代码 (1=成功)
	Msg     string  `json:"msg"`     // 消息
	Balance float64 `json:"balance"` // 余额
}

// GalaxsysBetRequest 投注请求
type GalaxsysBetRequest struct {
	TKN    string  `json:"tkn"`    // 玩家会话令牌
	Amount float64 `json:"amount"` // 投注金额
	GameID string  `json:"gameid"` // 游戏ID
	Round  string  `json:"round"`  // 游戏轮次
}

// GalaxsysBetResponse 投注响应
type GalaxsysBetResponse struct {
	Code    int     `json:"code"`    // 响应代码 (1=成功)
	Msg     string  `json:"msg"`     // 消息
	Balance float64 `json:"balance"` // 余额
}

// GalaxsysResultRequest 结果请求
type GalaxsysResultRequest struct {
	TKN    string  `json:"tkn"`    // 玩家会话令牌
	Amount float64 `json:"amount"` // 结果金额
	GameID string  `json:"gameid"` // 游戏ID
	Round  string  `json:"round"`  // 游戏轮次
}

// GalaxsysResultResponse 结果响应
type GalaxsysResultResponse struct {
	Code    int     `json:"code"`    // 响应代码 (1=成功)
	Msg     string  `json:"msg"`     // 消息
	Balance float64 `json:"balance"` // 余额
}

// GalaxsysBetAndResultRequest 投注和结果请求
type GalaxsysBetAndResultRequest struct {
	TKN       string  `json:"tkn"`       // 玩家会话令牌
	BetAmount float64 `json:"betamount"` // 投注金额
	WinAmount float64 `json:"winamount"` // 获胜金额
	GameID    string  `json:"gameid"`    // 游戏ID
	Round     string  `json:"round"`     // 游戏轮次
}

// GalaxsysBetAndResultResponse 投注和结果响应
type GalaxsysBetAndResultResponse struct {
	Code    int     `json:"code"`    // 响应代码 (1=成功)
	Msg     string  `json:"msg"`     // 消息
	Balance float64 `json:"balance"` // 余额
}

// GalaxsysCancelRequest 取消请求
type GalaxsysCancelRequest struct {
	TKN    string  `json:"tkn"`    // 玩家会话令牌
	Amount float64 `json:"amount"` // 取消金额
	GameID string  `json:"gameid"` // 游戏ID
	Round  string  `json:"round"`  // 游戏轮次
}

// GalaxsysCancelResponse 取消响应
type GalaxsysCancelResponse struct {
	Code    int     `json:"code"`    // 响应代码 (1=成功)
	Msg     string  `json:"msg"`     // 消息
	Balance float64 `json:"balance"` // 余额
}

// GalaxsysPromoWinRequest 促销获胜请求
type GalaxsysPromoWinRequest struct {
	TKN    string  `json:"tkn"`    // 玩家会话令牌
	Amount float64 `json:"amount"` // 促销金额
	GameID string  `json:"gameid"` // 游戏ID
	Round  string  `json:"round"`  // 游戏轮次
}

// GalaxsysPromoWinResponse 促销获胜响应
type GalaxsysPromoWinResponse struct {
	Code    int     `json:"code"`    // 响应代码 (1=成功)
	Msg     string  `json:"msg"`     // 消息
	Balance float64 `json:"balance"` // 余额
}

// GalaxsysErrorResponse 错误响应
type GalaxsysErrorResponse struct {
	Err int    `json:"err"` // 错误代码 (required in error cases)
	Msg string `json:"msg"` // 错误消息
}

// single_galaxsys_t GALAXSYS平台实现
type single_galaxsys_t struct{}

// Reg 注册方法（实现SingleWallet接口）
func (s single_galaxsys_t) Reg(ctx *fasthttp.RequestCtx, args map[string]string) error {
	return nil
}

// Launch 启动方法（实现SingleWallet接口）
func (s single_galaxsys_t) Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	// 从参数中获取必要信息
	gameCode := args["gamecode"]
	phone := args["phone"]
	deviceType := args["deviceType"]
	lang := args["lang"]
	host := args["host"]

	// 构建token
	token := utils.Prefix + "_" + phone

	// 从配置中获取参数
	oid := utils.PlatConfig.GALAXSYS.OperatorID
	launchURL := utils.PlatConfig.GALAXSYS.LaunchURL

	// 构建游戏启动URL
	gameLaunchURL := fmt.Sprintf("%s/Games/Launch/V5?gid=%s&plm=1&tkn=%s&dvt=%s&lng=%s&oid=%s&hmu=%s", launchURL, gameCode, token, deviceType, lang, oid, host)
	ctx.Logger().Printf("%v\n", gameLaunchURL)
	return gameLaunchURL, nil
}

// Trial 试玩方法（实现SingleWallet接口）
func (s single_galaxsys_t) Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error) {
	// 从参数中获取必要信息
	gameCode := args["gamecode"]
	deviceType := args["deviceType"]
	lang := args["lang"]
	host := args["host"]

	// 试玩模式使用固定的token
	token := "demo_user"

	// 从配置中获取参数
	oid := utils.PlatConfig.GALAXSYS.OperatorID
	launchURL := utils.PlatConfig.GALAXSYS.LaunchURL

	// 构建试玩游戏启动URL（plm=2表示演示模式）
	gameLaunchURL := fmt.Sprintf("%s/Games/Launch/V5?gid=%s&plm=2&tkn=%s&dvt=%s&lng=%s&oid=%s&hmu=%s",
		launchURL, gameCode, token, deviceType, lang, oid, host)

	return gameLaunchURL, nil
}
