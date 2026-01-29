package route

import (
	"fmt"
	"game/controller"
	"runtime/debug"
	"time"

	"github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
)

var (
	ApiTimeoutMsg = `{"status": "false","data":"服务器响应超时，请稍后重试"}`
	ApiTimeout    = time.Second * 30
	route         *router.Router
)

func apiServerPanic(ctx *fasthttp.RequestCtx, rcv interface{}) {

	err := rcv.(error)
	fmt.Println(err)
	debug.PrintStack()

	if r := recover(); r != nil {
		fmt.Println("recovered failed", r)
	}

	ctx.SetStatusCode(500)
	return
}

// SetupRouter 设置路由列表
func SetupRouter() *router.Router {

	route = router.New()
	route.PanicHandler = apiServerPanic

	walletCtl := new(controller.WalletController)

	gm := route.Group("/game")
	// 获取试玩链接
	groupGet(gm, "/trial", walletCtl.Launch)
	// 进入场馆
	groupGet(gm, "/launch", walletCtl.Launch)

	return route
}
func SetupPandaRouter() *router.Router {

	r := router.New()

	pgCtl := new(controller.PandaController)
	// balance
	post(r, "/balance", pgCtl.PandaGetBalance)
	//debit
	post(r, "/debit", pgCtl.PandaDebit)
	// /credit_n_settle
	post(r, "/credit_n_settle", pgCtl.PandaCreditAndSettle)
	// /error_notify
	post(r, "/error_notify", pgCtl.PandaErrorNotify)
	post(r, "/credit", pgCtl.PandaCredit)
	post(r, "/settle", pgCtl.PandaSettle)

	return r
}
func SetupPGRouter() *router.Router {

	r := router.New()

	pgCtl := new(controller.PGController)
	// /VerifySession
	post(r, "/VerifySession", pgCtl.VerifySession)
	// /Cash/Get
	post(r, "/Cash/Get", pgCtl.CashGet)
	// /Cash/TransferInOut
	post(r, "/Cash/TransferInOut", pgCtl.CashTransferInOut)
	// /Cash/Adjustment
	post(r, "/Cash/Adjustment", pgCtl.CashAdjustment)

	return r
}

func SetupEvoRouter() *router.Router {

	r := router.New()
	evoCtl := new(controller.EVOController)
	//EVO
	//EVO-check
	post(r, "/check", evoCtl.Check)
	//EVO-余额
	post(r, "/balance", evoCtl.Balance)
	//EVO-投注扣款
	post(r, "/debit", evoCtl.Debit)
	//EVO-派彩结算
	post(r, "/credit", evoCtl.Credit)
	//EVO-取消
	post(r, "/cancel", evoCtl.Cancel)
	//EVO-红利
	post(r, "/promo_payout", evoCtl.PromoPayout)
	//sid
	post(r, "/sid", evoCtl.SID)
	return r
}

func SetupPPRouter() *router.Router {

	pp := router.New()
	pp.PanicHandler = apiServerPanic
	ppCtl := new(controller.PPController)
	// 身份校验
	pp.POST("/auth", ppCtl.Authenticate)
	pp.POST("/authenticate", ppCtl.Authenticate)
	// 获取余额
	pp.POST("/balance", ppCtl.Balance)
	// 投注
	pp.POST("/bet", ppCtl.Bet)
	// 派彩
	pp.POST("/result", ppCtl.Result)
	// 免费旋转奖励派彩
	pp.POST("/bonus/win", ppCtl.BonusWin)
	pp.POST("/bonus-win", ppCtl.BonusWin)
	// 累积奖金赢奖派彩
	pp.POST("/jackpot/win", ppCtl.JackpotWin)
	pp.POST("/jackpot-win", ppCtl.JackpotWin)
	// 游戏回合结束
	pp.POST("/end/round", ppCtl.EndRound)
	pp.POST("/endround", ppCtl.EndRound)
	// 退款请求
	pp.POST("/refund", ppCtl.Refund)
	// 活动彩金派发
	pp.POST("/promo/win", ppCtl.PromoWin)
	pp.POST("/promo-win", ppCtl.PromoWin)
	// 场馆调整（只在真人游戏使用）
	pp.POST("/adjustment", ppCtl.Adjustment)
	return pp
}

func SetupJDBRouter() *router.Router {

	r := router.New()
	jdbCtl := new(controller.JDBController)
	post(r, "/", jdbCtl.JDB)
	post(r, "/callback", jdbCtl.JDB)
	return r
}

func SetupCQ9Router() *router.Router {

	r := router.New()
	cq9Ctl := new(controller.CQ9Controller)
	//確認該帳號是否為貴司玩家
	get(r, "/player/check/{name}", cq9Ctl.Check)
	//取得錢包餘額
	get(r, "/transaction/balance/{name}", cq9Ctl.Balance)
	//老虎機下注
	post(r, "/transaction/game/bet", cq9Ctl.Bet)
	//結束回合並統整該回合贏分
	post(r, "/transaction/game/endround", cq9Ctl.EndRound)
	//此API是為牌桌及漁機遊戲，轉出一定額度金額至牌桌或漁機遊戲而調用
	post(r, "/transaction/game/rollout", cq9Ctl.Rollout)
	//把玩家所有的錢領出，轉入漁機遊戲
	post(r, "/transaction/game/takeall", cq9Ctl.TakeAll)
	//牌桌/漁機一場遊戲結束，將金額轉入錢包
	post(r, "/transaction/game/rollin", cq9Ctl.Rollin)
	//針對完成的訂單做扣款
	post(r, "/transaction/game/debit", cq9Ctl.Debit)
	//針對完成的訂單做補款
	post(r, "/transaction/game/credit", cq9Ctl.Credit)
	//活動派彩
	post(r, "/transaction/user/payoff", cq9Ctl.Payoff)
	//退款 bet/rollout/takeall 的金額
	post(r, "/transaction/game/refund", cq9Ctl.Refund)

	return r
}

func SetupJILIRouter() *router.Router {

	r := router.New()
	taDaCtl := new(controller.JILIController)
	//校验
	post(r, "/auth", taDaCtl.Auth)
	//投注
	post(r, "/bet", taDaCtl.Bet)
	//取消
	post(r, "/cancelBet", taDaCtl.CancelBet)
	//棋牌下注
	post(r, "/sessionBet", taDaCtl.SessionBet)
	//取消棋牌下注
	post(r, "/cancelSessionBet", taDaCtl.CancelSessionBet)
	return r
}

func SetupGeminiRouter() *router.Router {

	r := router.New()
	faDaCtl := new(controller.GeminiController)
	//校验
	get(r, "/wallet/balance/{player}", faDaCtl.Balance)
	//投注
	post(r, "/wallet/bet", faDaCtl.Bet)
	//取消
	post(r, "/wallet/cancel", faDaCtl.CancelBet)
	//派彩
	post(r, "/wallet/settle", faDaCtl.Settle)
	//检查
	get(r, "/wallet/check/{apiid}", faDaCtl.Check)
	//彩金
	post(r, "/wallet/jackpot", faDaCtl.Jackpot)
	//游戏停止下注
	post(r, "/wallet/table_status", faDaCtl.TableStatus)
	//重新派彩
	post(r, "/wallet/resettle", faDaCtl.ReSettle)

	return r
}

func SetupFaChaiRouter() *router.Router {

	r := router.New()
	fcCtl := new(controller.FCController)
	// 获取余额
	post(r, "/getBalance", fcCtl.GetBalance)
	// 通用投注
	post(r, "/betInfo", fcCtl.BetNInfo)
	// 取消通用投注
	post(r, "/cancelBetInfo", fcCtl.CancelBetNInfo)
	// 特定投注
	post(r, "/bet", fcCtl.Bet)
	// 特定派彩色
	post(r, "/settle", fcCtl.Settle)
	// 特定取消投注
	post(r, "/cancelBet", fcCtl.CancelBet)
	// 活动派彩
	post(r, "/eventSettle", fcCtl.EventSettle)
	// 活动派彩
	post(r, "/activity", fcCtl.EventSettle)
	// 免费环节派彩
	post(r, "/FreeSpinBetInfo", fcCtl.FreeSpinBetNInfo)
	return r
}

func SetYgrRouter() *router.Router {
	r := router.New()
	ygrCtr := new(controller.YGRController)
	//取得測試token
	get(r, "/token/createGuestConnectToken", ygrCtr.CreateGuestToken)
	//驗證token
	post(r, "/token/authorizationConnectToken", ygrCtr.AuthorizationToken)
	//取得token額度
	get(r, "/token/getConnectTokenAmount", ygrCtr.GetTokenAmount)
	//刪除Token
	post(r, "/token/delConnectToken", ygrCtr.DelToken)
	//寫入遊戲賽果
	post(r, "/transaction/addGameResult", ygrCtr.AddGameResult)
	return r
}

func SetupYellowbatRouter() *router.Router {
	r := router.New()
	yellobetCtl := new(controller.YellowBatController)
	post(r, "/", yellobetCtl.Yellowbet)
	post(r, "/callback", yellobetCtl.Yellowbet)
	return r
}

func SetupSexyRouter() *router.Router {
	r := router.New()
	sexyCtl := new(controller.SexyController)
	post(r, "/", sexyCtl.Sexy)
	return r
}

func SetupHabaneroRouter() *router.Router {
	r := router.New()
	habaneroCtl := new(controller.HabaneroController)
	post(r, "/auth", habaneroCtl.Auth)
	post(r, "/tx", habaneroCtl.Transaction)
	post(r, "/query", habaneroCtl.Query)
	post(r, "/altcredit", habaneroCtl.AlternateFunds)
	return r
}

func SetupBngRouter() *router.Router {
	r := router.New()
	bngCtl := new(controller.BNGController)
	post(r, "/", bngCtl.Bng)
	post(r, "/callback", bngCtl.Bng)
	return r
}

func SetupTpgRouter() *router.Router {
	r := router.New()
	ctrl := new(controller.TPGController)
	post(r, "/", ctrl.Tpg)
	post(r, "/sharewalletapi", ctrl.Tpg)
	return r
}

func SetupRtgRouter() *router.Router {
	r := router.New()
	ctrl := new(controller.RtgController)
	get(r, "/account/getbalance/membercode/{memberCode}", ctrl.GetBalance)
	post(r, "/account/placeBet", ctrl.PlaceBet)
	post(r, "/account/cancelBet", ctrl.CancelBet)
	post(r, "/account/settlement", ctrl.Settlement)
	return r
}

func SetFunkyRouter() *router.Router {
	r := router.New()
	ctrl := new(controller.FunkyController)
	post(r, "/Funky/User/GetBalance", ctrl.GetBalance)
	post(r, "/Funky/Bet/PlaceBet", ctrl.PlaceBet)
	post(r, "/Funky/Bet/SettleBet", ctrl.SettleBet)
	post(r, "/Funky/Bet/CancelBet", ctrl.CancelBet)
	post(r, "/Funky/Bet/CheckBet", ctrl.CheckBet)
	return r
}

func SetWERouter() *router.Router {
	r := router.New()
	ctrl := new(controller.WEController)
	post(r, "/validate", ctrl.Validate)
	post(r, "/balance", ctrl.Balance)
	post(r, "/debit", ctrl.Debit)
	post(r, "/credit", ctrl.Credit)
	post(r, "/rollback", ctrl.Rollback)
	post(r, "/resettlement", ctrl.Resettlement)
	post(r, "/netcheck", ctrl.Netcheck)
	return r
}

func SetupHacksawRouter() *router.Router {
	r := router.New()
	hacksawCtl := new(controller.HacksawController)
	post(r, "/", hacksawCtl.Action)
	post(r, "/callback", hacksawCtl.Action)
	return r
}

func SetBetbyRouter() *router.Router {
	r := router.New()
	ctrl := new(controller.BetbyController)
	get(r, "/ping", ctrl.Ping)
	post(r, "/bet/make", ctrl.BetMake)
	post(r, "/bet/commit", ctrl.BetCommit)
	post(r, "/bet/settlement", ctrl.BetSettlement)
	post(r, "/bet/refund", ctrl.BetRefund)
	post(r, "/bet/win", ctrl.BetWin)
	post(r, "/bet/lost", ctrl.BetLost)
	post(r, "/bet/discard", ctrl.BetDiscard)
	post(r, "/bet/rollback", ctrl.BetRollback)
	post(r, "/player/segment", ctrl.PlayerSegment)
	return r
}

func SetPlaytechRouter() *router.Router {
	r := router.New()
	ctrl := new(controller.PlaytechController)
	post(r, "/authenticate", ctrl.Authenticate)
	post(r, "/bet", ctrl.Bet)
	post(r, "/gameroundresult", ctrl.Gameroundresult)
	post(r, "/getbalance", ctrl.Getbalance)
	post(r, "/healthcheck", ctrl.Healthcheck)
	post(r, "/keepalive", ctrl.Keepalive)
	post(r, "/logout", ctrl.Logout)
	post(r, "/notifybonusevent", ctrl.NotifyBonusEvent)
	post(r, "/transferfunds", ctrl.Transferfunds)
	return r
}

func SetUURouter() *router.Router {
	r := router.New()
	ctrl := new(controller.UUController)
	post(r, "/GetBalance", ctrl.Balance)
	post(r, "/Bet", ctrl.Bet)
	post(r, "/GameResult", ctrl.GameResult)
	post(r, "/Rollback", ctrl.Rollback)
	post(r, "/CashBonus", ctrl.CashBonus)
	post(r, "/Jackpot", ctrl.Jackpot)
	post(r, "/BuyIn", ctrl.BuyIn)
	post(r, "/BuyOut", ctrl.Buyout)
	post(r, "/UpdateGameResult", ctrl.UpdateGameResult)
	return r
}

func SetPlaystarRouter() *router.Router {
	r := router.New()
	ctrl := new(controller.PlaystarController)
	get(r, "/authenticate", ctrl.Authenticate)
	get(r, "/bet", ctrl.Bet)
	get(r, "/result", ctrl.Result)
	get(r, "/getbalance", ctrl.Getbalance)
	get(r, "/logout", ctrl.Logout)
	get(r, "/refund", ctrl.Refund)
	get(r, "/bonusaward", ctrl.Bonus)
	return r
}

func SetupGalaxsysRouter() *router.Router {
	r := router.New()
	galaxsysCtl := new(controller.GalaxsysController)

	// Other interfaces - POST请求，通过JSON body
	post(r, "/authenticate", galaxsysCtl.Authenticate) // 用户认证
	post(r, "/getbalance", galaxsysCtl.GetBalance)     // 获取余额
	post(r, "/bet", galaxsysCtl.Bet)                   // 投注
	post(r, "/result", galaxsysCtl.Result)             // 结果
	post(r, "/betandresult", galaxsysCtl.BetAndResult) // 投注和结果
	post(r, "/cancel", galaxsysCtl.Cancel)             // 取消
	post(r, "/promowin", galaxsysCtl.PromoWin)         // 促销获胜
	return r
}

func SetFastspinRouter() *router.Router {
	r := router.New()
	ctrl := new(controller.FastspinController)
	post(r, "/", ctrl.GameAction)
	post(r, "/getBalance", ctrl.Getbalance)
	post(r, "/transfer", ctrl.GameTransfer)
	return r
}

func SetOPRouter() *router.Router {
	r := router.New()
	ctrl := new(controller.OPController)
	post(r, "/", ctrl.Action)
	return r
}

// groupGet is a shortcut for router.GET(path string, handle fasthttp.RequestHandler)
func groupGet(g *router.Group, path string, handle fasthttp.RequestHandler) {
	g.GET(path, fasthttp.TimeoutHandler(handle, ApiTimeout, ApiTimeoutMsg))
}

// groupPost is a shortcut for router.POST(path string, handle fasthttp.RequestHandler)
func groupPost(g *router.Group, path string, handle fasthttp.RequestHandler) {
	g.POST(path, fasthttp.TimeoutHandler(handle, ApiTimeout, ApiTimeoutMsg))
}

// get is a shortcut for router.GET(path string, handle fasthttp.RequestHandler)
func get(g *router.Router, path string, handle fasthttp.RequestHandler) {
	g.GET(path, fasthttp.TimeoutHandler(handle, ApiTimeout, ApiTimeoutMsg))
}

// post is a shortcut for router.POST(path string, handle fasthttp.RequestHandler)
func post(g *router.Router, path string, handle fasthttp.RequestHandler) {
	g.POST(path, fasthttp.TimeoutHandler(handle, ApiTimeout, ApiTimeoutMsg))
}
