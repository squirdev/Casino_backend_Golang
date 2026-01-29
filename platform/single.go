package platform

//单一钱包，免转钱包

import (
	"context"
	"fmt"
	"game/modules"
	"game/utils"

	"github.com/levi380/contrib/helper"

	"github.com/valyala/fasthttp"
)

type SingleWallet interface {

	//场馆注册
	Reg(ctx *fasthttp.RequestCtx, args map[string]string) error

	//场馆启动
	Launch(ctx *fasthttp.RequestCtx, args map[string]string) (string, error)

	//场馆试玩启动
	Trial(ctx *fasthttp.RequestCtx, args map[string]string) (string, error)
}

var (
	evo       single_evo_t
	pg        single_pg_t
	pp        single_pp_t
	jdb       single_jdb_t
	cq9       single_cq9_t
	jili      single_jili_t
	fachai    single_fachai_t
	ygr       single_ygr_t
	yellowbat single_yellowbat_t
	sexy      single_sexy_t
	habanero  single_habanero_t
	bng       single_bng_t
	tpg       single_tgp_t
	rtg       single_rtg_t
	funky     single_funky_t
	we        single_we_t
	hacksaw   single_hacksaw_t
	gemini    single_gemini_t
	panda     single_panda_t
	uu        single_uu_t
	op        single_op_t
	playtech  single_playtech_t
	playstar  single_playstar_t
	fastspin  single_fastspin_t
	galaxsys  single_galaxsys_t
)

// 单一钱包
var (
	ctx = context.Background()
	SWS = map[string]SingleWallet{
		"evo":       evo,
		"btg":       evo,
		"netent":    evo,
		"nlc":       evo,
		"redtiger":  evo,
		"maxwin":    evo,
		"taparoo":   evo,
		"pp":        pp,
		"sexy":      sexy,
		"habanero":  habanero,
		"we":        we,
		"jdb":       jdb,
		"cq9":       cq9,
		"jili":      jili,
		"fachai":    fachai,
		"ygr":       ygr,
		"yellowbat": yellowbat,
		"tpg":       tpg,
		"rtg":       rtg,
		"pg":        pg,
		"funky":     funky,
		"fc":        fachai,
		"bng":       &bng,
		"playson":   &bng,
		"uu":        uu,
		"panda":     panda,
		"gemini":    gemini,
		"hacksaw":   hacksaw,
		"playtech":  playtech,
		"playstar":  playstar,
		"op":        op,
		"galaxsys":  galaxsys,
		"fastspin":  fastspin,
		//"kingmidas":   kingmidas,
		//"galaxsys":    galax,
		//"GamingPanda": panda,
		//"betby":       betby,

		//真人
		modules.EVO:      evo,      //EVO真人
		modules.PP:       pp,       //PP真
		modules.Sexy:     sexy,     //PP真
		modules.Habanero: habanero, //habanero 真人
		modules.WE:       we,       //we 真人
		//捕鱼
		modules.JDBFish:       jdb,       //JDB捕鱼
		modules.CQ9Fish:       cq9,       //CQ9捕鱼
		modules.JILIFish:      jili,      //吉利捕鱼
		modules.FCFish:        fachai,    //FC捕鱼
		modules.YGRFish:       ygr,       //ygr捕鱼
		modules.YellowbatFish: yellowbat, //yellowbet捕鱼
		modules.TPGFish:       tpg,       //tpg捕鱼
		modules.RTGSlot:       rtg,       //rtg捕鱼
		modules.WEFish:        we,        //we 捕鱼
		//老虎机
		modules.PG:            pg,        //PG老虎机
		modules.BTGSlot:       evo,       //EVO BTG老虎机
		modules.NetEntSlot:    evo,       //EVO NetEnt老虎机
		modules.NLCSlot:       evo,       //EVO NLC老虎机
		modules.RedTigerSlot:  evo,       //EVO RedTiger老虎机
		modules.PPSlot:        pp,        //PP老虎机
		modules.JDBSlot:       jdb,       //JDB老虎机
		modules.JDBSpribe:     jdb,       //JDBSpribe
		modules.CQ9Slot:       cq9,       //CQ9电子
		modules.JILISlot:      jili,      //吉利电子
		modules.FCSlot:        fachai,    //FC电子
		modules.YGRSlot:       ygr,       //ygr老虎机
		modules.YellowbatSlot: yellowbat, //yellowbet老虎机
		modules.HabaneroSlot:  habanero,  //habanero老虎机
		modules.BngSlot:       bng,       //bng老虎机
		modules.TPGSlot:       tpg,       //tpg老虎机
		modules.FunkySlot:     funky,     //funky老虎机
		modules.WESlot:        we,        //we 老虎机
		//棋牌
		modules.JILIPoker:      jili,      //吉利棋牌
		modules.YellowbatPoker: yellowbat, //yellowbet棋牌
		modules.TPGPoker:       tpg,       //tpg棋牌
		modules.RTGPoker:       rtg,       // rtg 棋牌
		//彩票
		modules.JILIBingo:      jili,      //吉利Bingo
		modules.YellowbatBingo: yellowbat, //yellowbet
		//体育
		modules.WESport: we, //we 体育
		//小游戏(mini)
		modules.WEMini: we, //we 小游戏
	}
)

func JsonResponse(ctx *fasthttp.RequestCtx, platform string, res interface{}) {

	content, _ := helper.JsonMarshal(res)
	ctx.Logger().Printf("JsonResponse.platform=%v, path=%v, req=%v, res=%v\n", platform, string(ctx.Path()), string(ctx.PostBody()), string(content))
	ctx.Response.Header.Set("Content-Type", "application/json; charset=UTF-8")
	ctx.SetBody(content)
	utils.PushCallbackLog(ctx, platform, string(content))
}

func XMLResponse(ctx *fasthttp.RequestCtx, platform string, res interface{}) {

	content, _ := helper.XMLMarshal(res)
	fmt.Println(platform, string(content))
	ctx.Response.Header.Set("Content-Type", "application/xml; charset=UTF-8")
	ctx.SetBody(content)
	utils.PushCallbackLog(ctx, platform, string(content))
}

// GalaxsysJsonResponse GALAXSYS专用响应函数，包含SecretKey验证和响应头设置
func GalaxsysJsonResponse(ctx *fasthttp.RequestCtx, res interface{}) {
	// 验证请求头中的SecretKey
	reqSecretKey := string(ctx.Request.Header.Peek("SecretKey"))
	expectedSecretKey := utils.PlatConfig.GALAXSYS.SecretKey

	if reqSecretKey != expectedSecretKey {
		ctx.Logger().Printf("GALAXSYS SecretKey validation failed. Expected: %s, Received: %s\n", expectedSecretKey, reqSecretKey)
		ctx.Response.SetStatusCode(fasthttp.StatusUnauthorized)
		ctx.SetBodyString("Unauthorized: Invalid SecretKey")
		return
	}

	// 设置响应内容
	content, _ := helper.JsonMarshal(res)
	ctx.Logger().Printf("GalaxsysJsonResponse.platform=GALAXSYS, path=%v, req=%v, res=%v\n", string(ctx.Path()), string(ctx.PostBody()), string(content))

	// 设置响应头
	ctx.Response.Header.Set("Content-Type", "application/json; charset=UTF-8")
	ctx.Response.Header.Set("SecretKey", expectedSecretKey) // 在响应头中返回SecretKey

	ctx.SetBody(content)
	utils.PushCallbackLog(ctx, "GALAXSYS", string(content))
}
