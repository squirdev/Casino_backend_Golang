package controller

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	"game/platform"
	"game/utils"
	"github.com/levi380/contrib/helper"
	"github.com/valyala/fasthttp"
	"strings"
)

type WalletController struct{}

func (that *WalletController) Launch(ctx *fasthttp.RequestCtx) {

	param := map[string]string{}
	code := string(ctx.QueryArgs().Peek("code"))
	//id := string(ctx.QueryArgs().Peek("id"))
	d := string(ctx.Request.Header.Peek("d"))
	tongue := string(ctx.Request.Header.Peek("lang"))

	mb, err := utils.MemberCache(ctx)
	if err != nil {
		ctx.Logger().Printf("WalletController.Launch.MemberCache.ERR %v\n", err)
		text := errors.New("access token expired")
		helper.Echo(ctx, false, text.Error())
		return
	}

	// https://alibaba-international.atlassian.net/browse/PROD-93
	//fmt.Printf("Launch %#v\n", mb)
	//if mb.Tester == 2 {
	//	ctx.Logger().Printf("WalletController.MemberCache.mb.Tester == 2\n")
	//	text := errors.New("user not exist")
	//	helper.Echo(ctx, false, text.Error())
	//	return
	//}

	rule, err := modules.FetchMemberState(ctx, utils.MerchantDB, utils.MerchantRedis, mb)
	if err != nil {
		ctx.Logger().Printf("WalletController.Launch.FetchMemberState.ERR %s %v", mb.Uid, err)
		helper.Echo(ctx, false, "kyc not approved")
		return
	}

	if rule.ProhibitGame {
		ctx.Logger().Printf("WalletController.Launch.HitProhibitGame %s", mb.Uid)
		helper.Echo(ctx, false, "prohibit game")
		return
	}

	//if utils.Prefix != "fbt" {
	//	{
	//		bytes, statusCode, err := helper.HttpDoTimeout(nil, "GET", "https://www.cloudflare.com/cdn-cgi/trace", map[string]string{}, time.Second*5)
	//		ctx.Logger().Printf("WalletController.Launch.bytes[v1]=%v, statusCode=%v, err=%v\n", strings.ReplaceAll(strings.ReplaceAll(string(bytes), "\n", ";"), "\r", ";"), statusCode, err)
	//	}
	//	{
	//		statusCode, bytes, err := utils.HttpGetWithPushLog("wallet", "wallet", "https://www.cloudflare.com/cdn-cgi/trace")
	//		ctx.Logger().Printf("WalletController.Launch.bytes[v2]=%v, statusCode=%v, err=%v\n", strings.ReplaceAll(strings.ReplaceAll(string(bytes), "\n", ";"), "\r", ";"), statusCode, err)
	//	}
	//}

	//游戏上线检测
	g, err := utils.GameFindOne(code)
	if err != nil {
		ctx.Logger().Printf("WalletController.Launch.GameFindOne.ERR %s %v\n", code, err)
		helper.Echo(ctx, false, errors.New("invalid code"))
		return
	}

	switch g.Maintained {
	case "2", "3":
		ctx.Logger().Printf("WalletController.Launch.GameMaintained %s %s \n", code, g.Maintained)
		helper.Echo(ctx, false, "game is under maintenance.")
		return
	}

	marshal, _ := helper.JsonMarshal(g)
	param["game_detail"] = string(marshal)
	code = g.Code
	host := string(ctx.Host())

	//场馆原始id
	param["host"] = host   //请求域名
	param["lang"] = tongue //语言
	param["uid"] = mb.Uid
	{
		//uid变更规则：
		//1761062400000
		//2025年10月22日0点之后注册的用户，用uid作为玩家id
		//之前的用户保持不变
		playername := mb.Uid
		if g.PlatformName == "rtg" {
			playername = strings.ReplaceAll(mb.Username, "filbet_", "rtg_")
		}
		if utils.Prefix == "fbt" || utils.Prefix == "fat" {
			if mb.CreatedAt < 1761062400000 {
				playername = mb.Phone
			}
		}
		param["phone"] = playername
	}
	param["deviceType"] = modules.DeviceTypes[d]
	param["code"] = code
	param["tester"] = fmt.Sprintf("%d", mb.Tester) // 0 正式用户  1 测试用户
	param["gamecode"] = strings.TrimSpace(g.GameId)
	param["backurl"] = ""
	param["username"] = mb.Username
	param["id"] = helper.GenId()
	param["ip"] = helper.FromRequest(ctx)
	ms := utils.UTCUnixMilli(ctx)
	param["ms"] = fmt.Sprintf("%d", ms)
	s := utils.UTCUnix(ctx)
	param["s"] = fmt.Sprintf("%d", s)
	param["token"] = string(ctx.Request.Header.Peek("t"))
	param["game_id"] = g.Id

	fctx := &fasthttp.RequestCtx{}
	fctx.Request.Header.Set("db", utils.Prefix)

	//单一钱包
	game, ok := platform.SWS[g.PlatformName]
	if !ok {
		ctx.Logger().Printf("WalletController.Launch.g.Id=%v,pid=%v\n", g.Id, g.PlatformName)
		text := errors.New("platform id error")
		helper.Echo(ctx, false, text.Error())
		return
	}

	node := utils.GetGameNode(mb.Uid)
	//读取etcd的配置信息
	plat, err := utils.MemberPlatformFindOne(mb.Phone, g.PlatformId, node)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		fmt.Println("MemberPlatformFindOne error", err.Error())
		helper.Echo(ctx, false, err.Error())
		return
	}

	if errors.Is(err, sql.ErrNoRows) || plat.Phone == "" {
		password := helper.RandStr(6)
		param["password"] = password
		err := game.Reg(ctx, param)
		if err != nil {
			fmt.Println("Reg error", err.Error())
			//注册失败
			helper.Echo(ctx, false, err.Error())
			return
		}

		mp := modules.MemberPlatform{
			ID:        helper.GenId(),
			Node:      node,
			Phone:     mb.Phone,
			Pid:       g.PlatformId,
			Password:  password,
			State:     1,
			CreatedAt: fmt.Sprintf("%d", ms),
		}
		//平台注册成功后，需要新增到数据
		err = utils.MemberPlatformInsert(mp)
		if err != nil {
			fmt.Println("MemberPlatformInsert Error", err.Error())
			//注册失败
			helper.Echo(ctx, false, err.Error())
			return
		}
	} else {
		param["password"] = plat.Password
	}
	{
		jsonMarshal, _ := helper.JsonMarshal(param)
		ctx.Logger().Printf("WalletController.Launch.param=%v", string(jsonMarshal))
	}
	content, err := game.Launch(ctx, param)
	if err != nil {
		ctx.Logger().Printf("WalletController.Launch.err=%v\n", err)
		utils.TgSend("Launch.err=%v, %v, %v, %v, %v, %v", err, mb.Phone, g.PlatformName, g.EnName, g.Id, host)
		//登录失败
		helper.Echo(ctx, false,
			errors.New("load error"))
		return
	}

	//登录成功后，设置登录域名
	if host != "" {
		utils.SetLoginDomain(mb.Uid,
			modules.DomainGetByReq(ctx))
	}

	err = utils.GameHistoryAdd(mb.Uid, g.Id)
	if err != nil {
		fmt.Println("utils.GameHistoryAdd", err.Error())
	}

	helper.Echo(ctx, true, content)
}
