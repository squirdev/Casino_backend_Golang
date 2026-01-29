package main

import (
	"fmt"
	"game/middleware"
	"game/pull"
	route "game/router"
	"game/summary"
	"game/utils"
	"log"
	"os"
	"path/filepath"

	"github.com/valyala/fasthttp"
	_ "go.uber.org/automaxprocs"
)

func WEBInit() {

	app := route.SetupRouter()
	srv := &fasthttp.Server{
		Handler:            middleware.Use(app.Handler),
		ReadTimeout:        route.ApiTimeout,
		WriteTimeout:       route.ApiTimeout,
		Name:               "game",
		MaxRequestBodySize: 51 * 1024 * 1024,
	}
	fmt.Printf("game %s running %s\r\n", os.Args[3], utils.GamePort)
	if err := srv.ListenAndServe(utils.GamePort); err != nil {
		log.Fatalf("Error in ListenAndServe: %s", err)
	}
}

func main() {

	argc := len(os.Args)
	if argc < 4 {
		fmt.Printf("%s <etcds> <cfgPath>  <http|callback|pull>\r\n", os.Args[0])
		return
	}

	b := utils.BuildInfo{
		Program:        filepath.Base(os.Args[0]),
		GitReversion:   gitReversion,
		BuildTime:      buildTime,
		BuildGoVersion: buildGoVersion,
	}

	fmt.Printf("gitReversion = %s\r\nbuildGoVersion = %s\r\nbuildTime = %s\r\n", gitReversion, buildGoVersion, buildTime)

	switch os.Args[3] {
	case "http":
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		WEBInit()
	case "callback":
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		Venue()
	case "pull":
		//场馆拉单
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		plat, ok := pull.Pull[os.Args[4]]
		if ok {
			fmt.Println(plat.PullOrder(os.Args[5:]))
		}
	case "pull-job":
		//场馆拉单
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		pull.OrderPullServ(os.Args[4:]...)
	case "summary":
		//场馆汇总
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		plat, ok := summary.Dispatch[os.Args[4]]
		if ok {
			fmt.Println(plat.Execute(os.Args[5:]))
		}
		return
	case "report":
		//定时任务 - 使用Asynq分布式调度
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		summary.RunCronReport()
		return
	case "test":
		utils.Parse(b, os.Args[1], ETCDName, ETCDPass, os.Args[2], os.Args[3])
		switch utils.Prefix {
		case "fat":
		default:
			fmt.Println("test not allowed")
			return
		}
		utils.RunStressTestSuit()
		return
	default:
		return
	}

}
