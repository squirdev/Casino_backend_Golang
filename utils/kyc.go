package utils

import (
	"game/modules"

	"github.com/valyala/fasthttp"
)

func CheckKycStatus(fctx *fasthttp.RequestCtx, uid string) bool {
	rule, err := modules.MemberRuleByKycStatus(fctx, MerchantDB, MerchantRedis, uid)
	if err != nil {
		return false
	}
	return rule.Game
}
