package utils

import (
	"context"
	"fmt"
	"game/modules"
	b "github.com/levi380/contrib/borm"
	"strconv"
	"strings"
)

// GetGameNode 获取游戏线路
func GetGameNode(uid string) int {

	if uid == "" {
		return modules.GameNodeB
	}

	key := "m:game_node:" + uid
	val := MerchantRedis.HGet(Ctx, key, "node").Val()
	if val == "" {
		return modules.GameNodeB
	}

	node, _ := strconv.Atoi(val)
	if node == 0 || (node != modules.GameNodeB && node != modules.GameNodeA) {
		return modules.GameNodeB
	}

	return node
}

func GetOrderGameNode(venueName, uid, venueGameId string) int {

	ck, _ := isExemptionMember(uid)
	if ck {
		fmt.Println("GetOrderGameNode.HitExemption", uid, venueName, venueGameId)
		return modules.GameNodeB
	}

	//1、游戏不合规直接响应线路A
	game, err := CacheGameFindOne(venueName, venueGameId)
	if err != nil {
		fmt.Println("HitGetPullOrderGameNode.GameFindOne.Err", venueName, venueGameId, err)
	}

	if game.Compliance != 1 {
		fmt.Println("GetOrderGameNode.CacheGameFindOne.NotCompliance", venueName, venueGameId)
		return modules.GameNodeA
	}

	if _, ok := NodeBDispatch[venueName]; !ok {
		return modules.GameNodeB
	}

	return GetGameNode(uid)
}

func GetPullOrderGameNode(uid, venueName string, node int) int {

	ck, _ := isExemptionMember(uid)
	if ck {
		fmt.Println("GetPullOrderGameNode.HitExemption", uid, venueName, node)
		return modules.GameNodeB
	}

	if _, ok := NodeBDispatch[venueName]; !ok {
		return modules.GameNodeB
	}

	return node
}

// GetPlatConfig 场馆配置获取,以及当前真实的node
func GetPlatConfig(uid, venueName, venueGameId string) (PlatCfg_t, int) {

	ck, _ := isExemptionMember(uid)
	if ck {
		fmt.Println("GetPlatConfig.HitExemption", uid, venueName, venueGameId)
		return SubPlatConfig, modules.GameNodeB
	}

	//1、游戏不合规直接响应线路A
	game, err := CacheGameFindOne(venueName, venueGameId)
	if err != nil {
		fmt.Println("HitGetPlatConfig.GameFindOne.Err", venueName, venueGameId, err)
	}

	if game.Compliance != 1 {
		return PlatConfig, modules.GameNodeA
	}

	node := GetGameNode(uid)
	if node == modules.GameNodeA {
		return PlatConfig, modules.GameNodeA
	}

	if _, ok := NodeBDispatch[venueName]; ok {
		return SubPlatConfig, modules.GameNodeB
	}

	return PlatConfig, modules.GameNodeA
}

func GetPlatConfigByNode(node int) PlatCfg_t {
	if node == modules.GameNodeB {
		return SubPlatConfig
	}

	return PlatConfig
}

// GenVenuePlayerId 生成厂商玩家id
func GenVenuePlayerId(curNode int, argPhone string) string {

	playerId := Prefix + "_" + argPhone
	if curNode == modules.GameNodeB {
		playerId = fmt.Sprintf("%s%d_%s", Prefix, curNode, argPhone)
	}

	return playerId
}

// ParsePlayerId 解析厂商玩家id
func ParsePlayerId(token string) string {

	if len(token) < 4 {
		return ""
	}

	str := token[4:]
	if strings.HasPrefix(str, "_") {
		return str[1:]
	}

	return str
}

// GenSpecialVenuePlayerId 生成厂商玩家id(支持自定义分隔符)
func GenSpecialVenuePlayerId(curNode int, delimiter, argPhone string) string {

	playerId := Prefix + delimiter + argPhone
	if curNode == modules.GameNodeB {
		playerId = fmt.Sprintf("%s%d%s%s", Prefix, curNode, delimiter, argPhone)
	}

	return playerId
}

// ParseSpecialPlayerId 解析厂商玩家id(支持自定义分隔符)
func ParseSpecialPlayerId(token, delimiter string) string {

	if len(token) < 4 {
		return ""
	}

	str := token[4:]
	if strings.HasPrefix(str, delimiter) {
		return str[1:]
	}

	//兼容历史问题
	if strings.HasPrefix(str, strings.ToLower(delimiter)) {
		return str[1:]
	}

	return str
}

type MemberExemption struct {
	Uid      string `json:"uid" borm:"uid"`
	Username string `json:"username" borm:"username"`
}

// 判断是否豁免清单
func isExemptionMember(uid string) (bool, error) {

	ctx := context.Background()
	key := "exemption:members"
	if MerchantRedis.Exists(ctx, key).Val() == 1 {
		return MerchantRedis.SIsMember(ctx, key, uid).Val(), nil
	}

	// 构建redis数据
	var em []MemberExemption
	t := b.Table(MerchantDB, "fb_member_exemption")
	_, err := t.Where(b.Cond("1=1")).OrderBy("uid asc").Select(&em)
	if err != nil {
		return false, err
	}

	if len(em) == 0 {
		return false, nil
	}

	var exist bool
	pipe := MerchantRedis.Pipeline()
	for _, v := range em {
		if v.Uid == uid {
			exist = true
		}
		pipe.SAdd(ctx, key, v.Uid)
	}

	_, err = pipe.Exec(ctx)
	if err != nil {
		fmt.Println("isExemptionMember.Exec.ERR", uid, err)
	}

	return exist, nil
}
