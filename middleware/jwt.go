package middleware

import (
	"fmt"
	"github.com/levi380/contrib/session_cluster"

	"github.com/valyala/fasthttp"
)

var allows = map[string]bool{}

func CheckTokenMiddleware(ctx *fasthttp.RequestCtx) (string, bool) {

	path := string(ctx.Path())
	//d := string(ctx.Request.Header.Peek("d"))
	//fmt.Println(path)
	ctx.Logger().Printf("CheckTokenMiddleware.path=%v\n", path)
	if _, ok := allows[path]; ok {
		return "", true
	}

	key := string(ctx.Request.Header.Peek("t"))
	if len(key) == 0 {
		key = string(ctx.QueryArgs().Peek("t"))
	}
	data, err := session.Get(ctx)
	if err != nil {
		fmt.Println(key, err.Error())
		return "token", false
	}

	session.ExpireAt(ctx, 0)
	ctx.SetUserValue("token", data)
	return "", true
}
