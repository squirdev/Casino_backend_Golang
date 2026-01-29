package main

import (
	"fmt"
	route "game/router"
	"game/utils"
	"log"
	"os"
	"time"

	"github.com/valyala/fasthttp"
)

var (
	callbackHosts = []string{
		"helloprogram.io",
		"9bo.io",
		"filbet.today",
		"filbet.bet",
		"filplay.com",
	}
)

type HostSwitch map[string]fasthttp.RequestHandler

func (hs HostSwitch) CheckHost(ctx *fasthttp.RequestCtx) {
	// Check if a http.Handler is registered for the given host.
	// If yes, use it to handle the request.
	start := time.Now()
	host := string(ctx.Request.Header.Peek("domain"))
	if handler := hs[host]; handler != nil {
		ctx.Logger().Printf("HostSwitch.CheckHost.path=%v\n", string(ctx.Path()))
		handler(ctx)
	} else {
		ctx.Logger().Printf("no handler for %v\n", host)
		// Handle host names for which no handler is registered
		ctx.Error("Forbidden", 403) // Or Redirect?
	}
	duration := time.Since(start)
	if duration > time.Second*5 {
		utils.TgSend("timeout: %v,%v", ctx.String(), duration.Seconds())
	}
	ctx.Logger().Printf("HostSwitch.CheckHost.host=%v, Method=%v,URI().Path()=%v, callabck.duration=%v(s)\n", host, string(ctx.Method()), string(ctx.Path()), duration.Seconds())
}

func Venue() {

	hs := make(HostSwitch)
	//pg
	pg := route.SetupPGRouter()
	//evo
	evo := route.SetupEvoRouter()
	//pp
	pp := route.SetupPPRouter()
	//JDB
	jdb := route.SetupJDBRouter()
	//CQ9
	cq9 := route.SetupCQ9Router()
	//jili
	jili := route.SetupJILIRouter()
	//gemini
	gemini := route.SetupGeminiRouter()
	//fc
	fc := route.SetupFaChaiRouter()
	//ygr
	ygr := route.SetYgrRouter()
	//sexy
	sexy := route.SetupSexyRouter()
	//yellowbat
	yellowbat := route.SetupYellowbatRouter()
	//habanero
	habanero := route.SetupHabaneroRouter()
	//bng
	bng := route.SetupBngRouter()
	//tpg
	tpg := route.SetupTpgRouter()
	//funky
	funky := route.SetFunkyRouter()
	//we
	we := route.SetWERouter()
	//rtg
	rtg := route.SetupRtgRouter()
	//hacksaw
	hacksaw := route.SetupHacksawRouter()
	//betby
	betby := route.SetBetbyRouter()
	//playtech
	playtech := route.SetPlaytechRouter()
	//uu
	uu := route.SetUURouter()
	//playstar
	playstar := route.SetPlaystarRouter()
	//galaxsys
	galaxsys := route.SetupGalaxsysRouter()
	//fastspin
	fastspin := route.SetFastspinRouter()
	//op
	op := route.SetOPRouter()

	//panda
	panda := route.SetupPandaRouter()

	for _, host := range callbackHosts {

		//pg
		pgHost := fmt.Sprintf("pg.ghs.%s", host)
		hs[pgHost] = pg.Handler
		pgHost = fmt.Sprintf("pg.%s", host)
		hs[pgHost] = pg.Handler

		//evo
		evoHost := fmt.Sprintf("evo.ghs.%s", host)
		hs[evoHost] = evo.Handler
		evoHost = fmt.Sprintf("evo.%s", host)
		hs[evoHost] = evo.Handler

		//pp
		ppHost := fmt.Sprintf("pp.ghs.%s", host)
		hs[ppHost] = pp.Handler
		ppHost = fmt.Sprintf("pp.%s", host)
		hs[ppHost] = pp.Handler

		//JDB
		jdbHost := fmt.Sprintf("jdb.ghs.%s", host)
		hs[jdbHost] = jdb.Handler
		jdbHost = fmt.Sprintf("jdb.%s", host)
		hs[jdbHost] = jdb.Handler

		//CQ(
		cq9Host := fmt.Sprintf("cq9.ghs.%s", host)
		hs[cq9Host] = cq9.Handler
		cq9Host = fmt.Sprintf("cq9.%s", host)
		hs[cq9Host] = cq9.Handler

		//JILI 对应回调地址： http://jili.fb.com
		jiliHost := fmt.Sprintf("jili.ghs.%s", host)
		hs[jiliHost] = jili.Handler
		jiliHost = fmt.Sprintf("jili.%s", host)
		hs[jiliHost] = jili.Handler
		jiliHost = fmt.Sprintf("jl.ghs.%s", host)
		hs[jiliHost] = jili.Handler
		jiliHost = fmt.Sprintf("jl.%s", host)
		hs[jiliHost] = jili.Handler

		//Gemini 对应回调地址：  https://api.fa123.com
		geminiHost := fmt.Sprintf("gem.ghs.%s", host)
		hs[geminiHost] = gemini.Handler
		geminiHost = fmt.Sprintf("gem.%s", host)
		hs[geminiHost] = gemini.Handler

		//FaChai
		fcHost := fmt.Sprintf("fc.ghs.%s", host)
		hs[fcHost] = fc.Handler
		fcHost = fmt.Sprintf("fc.%s", host)
		hs[fcHost] = fc.Handler

		//ygr
		ygrHost := fmt.Sprintf("ygr.ghs.%s", host)
		hs[ygrHost] = ygr.Handler
		ygrHost = fmt.Sprintf("ygr.%s", host)
		hs[ygrHost] = ygr.Handler

		//yellowbat
		yellowbatHost := fmt.Sprintf("yellowbat.ghs.%s", host)
		hs[yellowbatHost] = yellowbat.Handler
		yellowbatHost = fmt.Sprintf("yellowbat.%s", host)
		hs[yellowbatHost] = yellowbat.Handler

		//sexy
		sexyHost := fmt.Sprintf("sanatech.%s", host)
		hs[sexyHost] = sexy.Handler
		sexyHost = fmt.Sprintf("sexy.%s", host)
		hs[sexyHost] = sexy.Handler

		//habanero
		habaneroHost := fmt.Sprintf("habanero.ghs.%s", host)
		hs[habaneroHost] = habanero.Handler
		habaneroHost = fmt.Sprintf("habanero.%s", host)
		hs[habaneroHost] = habanero.Handler

		//bng
		bngHost := fmt.Sprintf("bng.ghs.%s", host)
		hs[bngHost] = bng.Handler
		bngHost = fmt.Sprintf("bng.%s", host)
		hs[bngHost] = bng.Handler

		//tpg
		tpgHost := fmt.Sprintf("tpg.ghs.%s", host)
		hs[tpgHost] = tpg.Handler
		tpgHost = fmt.Sprintf("tpg.%s", host)
		hs[tpgHost] = tpg.Handler

		//funky
		funkyHost := fmt.Sprintf("funky.ghs.%s", host)
		hs[funkyHost] = funky.Handler
		funkyHost = fmt.Sprintf("funky.%s", host)
		hs[funkyHost] = funky.Handler

		//we
		weHost := fmt.Sprintf("we.ghs.%s", host)
		hs[weHost] = we.Handler
		weHost = fmt.Sprintf("we.%s", host)
		hs[weHost] = we.Handler

		//rtg
		rtgHost := fmt.Sprintf("rtg.ghs.%s", host)
		hs[rtgHost] = rtg.Handler
		rtgHost = fmt.Sprintf("rtg.%s", host)
		hs[rtgHost] = rtg.Handler

		//panda
		pandaHost := fmt.Sprintf("panda.ghs.%s", host)
		hs[pandaHost] = panda.Handler
		pandaHost = fmt.Sprintf("panda.%s", host)
		hs[pandaHost] = panda.Handler

		//hacksaw
		hacksawHost := fmt.Sprintf("hacksaw.ghs.%s", host)
		hs[hacksawHost] = hacksaw.Handler
		hacksawHost = fmt.Sprintf("hacksaw.%s", host)
		hs[hacksawHost] = hacksaw.Handler

		//betby
		betbyHost := fmt.Sprintf("betby.ghs.%s", host)
		hs[betbyHost] = betby.Handler
		betbyHost = fmt.Sprintf("betby.%s", host)
		hs[betbyHost] = betby.Handler

		//playtech
		playtechHost := fmt.Sprintf("playtech.ghs.%s", host)
		hs[playtechHost] = playtech.Handler
		playtechHost = fmt.Sprintf("playtech.%s", host)
		hs[playtechHost] = playtech.Handler

		//uu
		uuHost := fmt.Sprintf("uuslot.ghs.%s", host)
		hs[uuHost] = uu.Handler
		uuHost = fmt.Sprintf("uuslot.%s", host)
		hs[uuHost] = uu.Handler

		//playstar
		playstarHost := fmt.Sprintf("playstar.ghs.%s", host)
		hs[playstarHost] = playstar.Handler
		playstarHost = fmt.Sprintf("playstar.%s", host)
		hs[playstarHost] = playstar.Handler

		//galaxsys
		galaxsysHost := fmt.Sprintf("galaxsys.ghs.%s", host)
		hs[galaxsysHost] = galaxsys.Handler
		galaxsysHost = fmt.Sprintf("galaxsys.%s", host)
		hs[galaxsysHost] = galaxsys.Handler

		//fastspin
		fastspinHost := fmt.Sprintf("fastspin.ghs.%s", host)
		hs[fastspinHost] = fastspin.Handler
		fastspinHost = fmt.Sprintf("fastspin.%s", host)
		hs[fastspinHost] = fastspin.Handler

		//op
		opHost := fmt.Sprintf("op.ghs.%s", host)
		hs[opHost] = op.Handler
		opHost = fmt.Sprintf("op.%s", host)
		hs[opHost] = op.Handler
	}

	fmt.Printf("game %s running %s\r\n", os.Args[3], utils.GameRpcPort)
	log.Fatal(fasthttp.ListenAndServe(utils.GameRpcPort, hs.CheckHost))
}
