package middleware

import (
	"github.com/levi380/contrib/helper"
	"strconv"

	"github.com/valyala/fasthttp"
)

var (
	allow = map[string]bool{
		"zh_CN": true, //中文
		"en_US": true, //英语
		"vi_VN": true, //越南
		"pt_BR": true, //巴西
		"hi_IN": true, //印度
		"th_TH": true, //泰文
	}

	deviceTypes = map[string]bool{
		"24": true, //web
		"25": true, //h5
		"26": true, //android
		"27": true, //ios
	}
)

type middleware_t func(ctx *fasthttp.RequestCtx) (string, bool)

var MiddlewareList = []middleware_t{
	CorsMiddleware,
	//checkHeaderMiddleware,
	CheckTokenMiddleware,
}

func Use(next fasthttp.RequestHandler) fasthttp.RequestHandler {

	return fasthttp.RequestHandler(func(ctx *fasthttp.RequestCtx) {

		d := string(ctx.Request.Header.Peek("d"))
		tongue := string(ctx.Request.Header.Peek("lang"))
		if _, ok := allow[tongue]; !ok {
			helper.Echo(ctx, false, "lang")
			return
		}

		if _, ok := deviceTypes[d]; ok {
			intVar, err := strconv.Atoi(d)
			if err == nil {
				ctx.SetUserValue("d", intVar)
			}
		} else {
			helper.Echo(ctx, false, "d")
			return
		}

		for _, cb := range MiddlewareList {
			if body, ok := cb(ctx); !ok {
				helper.Echo(ctx, ok, body)
				return
			}
		}

		next(ctx)
	})
}
