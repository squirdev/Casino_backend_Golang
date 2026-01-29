package utils

import (
	"database/sql"
	"errors"
	"fmt"
	"game/modules"
	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
)

func PlatformRedis(pid string) (Platform, error) {

	plat := Platform{}
	key := fmt.Sprintf("plats:%s", pid)
	cmd := MerchantRedis.Do(Ctx, "JSON.GET", key, ".")
	fmt.Println(cmd.String())
	res, err := cmd.Text()
	if errors.Is(err, redis.Nil) || err != nil {
		return plat, err
	}

	err = helper.JsonUnmarshal([]byte(res), &plat)
	if err != nil {
		return plat, err
	}

	return plat, nil
}

func MemberPlatformFindOne(phone, pid string, node int) (modules.MemberPlatform, error) {

	if spid, ok := ShareWallets[pid]; ok {
		pid = spid
	}

	mp := modules.MemberPlatform{}
	conds := []interface{}{
		b.Eq("phone", phone),
		b.Eq("pid", pid),
		b.Eq("node", node),
	}
	t := b.Table(MerchantDB, "fb_member_platform").Debug()
	n, err := t.Where(conds...).Limit(1).Select(&mp)
	if err != nil {
		fmt.Println("MemberPlatformFindOne", err.Error())
		return mp, err
	}

	if n == 0 {
		return mp, sql.ErrNoRows
	}

	return mp, nil
}

func MemberPlatformInsert(data modules.MemberPlatform) error {

	if spid, ok := ShareWallets[data.Pid]; ok {
		data.Pid = spid
	}

	t := b.Table(MerchantDB, "fb_member_platform").Debug()
	_, err := t.Insert(&data)
	if err != nil {
		fmt.Println("MemberPlatformInsert", err.Error())
		return err
	}

	return nil
}
