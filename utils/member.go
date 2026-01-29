package utils

import (
	"errors"
	"fmt"
	"game/modules"
	"strconv"
	"strings"

	b "github.com/levi380/contrib/borm"
	"github.com/shopspring/decimal"
	"github.com/valyala/fasthttp"
)

func MemberUpdateCache(uid string, createdAt int64) error {
	key := fmt.Sprintf("lt:%s", uid)
	return MerchantRedis.Set(Ctx, key, createdAt, 0).Err()
}

func MemberCache(fctx *fasthttp.RequestCtx) (modules.Member, error) {

	m := modules.Member{}
	uid := string(fctx.UserValue("token").([]byte))
	if uid == "" {
		return m, errors.New("record not exist")
	}

	t := b.Table(MerchantDB, "fb_members").Debug()
	n, err := t.Where(b.Eq("uid", uid)).Limit(1).Select(&m)
	if err != nil {
		return m, err
	}

	if n == 0 {
		return m, errors.New("record not exist")
	}

	return m, nil
}

func MemberFindOne(phone string) (modules.Member, error) {
	m := modules.Member{}
	t := b.Table(MerchantDB, "fb_members")
	conds := []any{}
	if strings.HasPrefix(phone, "filbet_") {
		conds = append(conds, b.Eq("username", phone))
	} else if strings.HasPrefix(phone, "rtg_") {
		phone = strings.ReplaceAll(phone, "rtg_", "filbet_")
		conds = append(conds, b.Eq("username", phone))
	} else if len(phone) > 11 {
		conds = append(conds, b.Eq("uid", phone))
	} else {
		conds = append(conds, b.Eq("phone", phone))
	}
	n, err := t.Where(conds...).Limit(1).Select(&m)
	if err != nil {
		return m, err
	}

	if n == 0 {
		return m, errors.New("record not exist")
	}

	return m, nil
}

func MemberFindOneByUID(uid string) (modules.Member, error) {

	m := modules.Member{}
	t := b.Table(MerchantDB, "fb_members")
	n, err := t.Where(b.Eq("uid", uid)).Debug().Limit(1).Select(&m)
	if err != nil {
		return m, err
	}

	if n == 0 {
		return m, errors.New("record not exist")
	}

	return m, nil
}

// MemberBalance 获取会员总余额
func MemberBalance(suid string) (decimal.Decimal, error) {

	var (
		mb      modules.MemberBalance
		balance decimal.Decimal
		uid, _  = strconv.ParseUint(suid, 10, 64)
	)

	t := b.Table(MerchantDB, "fb_members_balance").Debug()
	n, err := t.Fields("total_balance").Where(b.Eq("uid", uid)).Limit(1).MasterSelect(&mb)
	if err != nil {
		fmt.Println(err.Error())
		return balance, err
	}

	if n == 0 {
		return balance, errors.New("user not exist")
	}

	return decimal.NewFromString(mb.TotalBalance)
}
