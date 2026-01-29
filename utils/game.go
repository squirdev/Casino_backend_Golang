package utils

import (
	"context"
	"fmt"
	"game/modules"
	"github.com/levi380/contrib/helper"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/redis/go-redis/v9"
)

func GameFindOne(code string) (modules.Game, error) {

	game := modules.Game{}
	conds := []interface{}{
		b.Or(
			b.Eq("id", code),
			b.Eq("code", code),
		),
	}
	t := b.Table(MerchantDB, "fb_game_lists").Debug()
	n, err := t.Where(conds...).Limit(1).Select(&game)
	if err != nil {
		return game, fmt.Errorf("GameFindOne.fb_game_lists.%v,%v", code, err)
	}

	if n == 0 {
		return game, fmt.Errorf("GameFindOne.fb_game_lists.%v,n==0", code)
	}
	return game, nil
}

func CacheGameFindOne(platformName string, code string) (modules.Game, error) {

	game := modules.Game{}

	{
		gameCacheKey := fmt.Sprintf("game:game_id:%v:%v:%v", Prefix, platformName, code)
		gameCacheCmd := MerchantRedis.Get(Ctx, gameCacheKey)
		if gameCacheCmd.Err() == nil {
			gameCacheVal := gameCacheCmd.Val()
			if gameCacheVal != "" {
				err := helper.JsonUnmarshal([]byte(gameCacheVal), &game)
				if err == nil {
					return game, nil
				}
			}
		}
	}
	{
		gameCacheKey := fmt.Sprintf("game:id:%v:%v:%v", Prefix, platformName, code)
		gameCacheCmd := MerchantRedis.Get(Ctx, gameCacheKey)
		if gameCacheCmd.Err() == nil {
			gameCacheVal := gameCacheCmd.Val()
			if gameCacheVal != "" {
				err := helper.JsonUnmarshal([]byte(gameCacheVal), &game)
				if err == nil {
					return game, nil
				}
			}
		}
	}
	conds := []interface{}{
		b.Eq("platform_name", platformName),
		b.Or(
			b.Eq("code", code),
			b.Eq("game_id", code),
			b.Eq("id", code),
		),
	}
	t := b.Table(MerchantDB, "fb_game_lists").Debug()
	n, err := t.Where(conds...).Limit(1).Select(&game)
	if err != nil {
		return game, fmt.Errorf("CacheGameFindOne.fb_game_lists.%v,%v,%v", platformName, code, err)
	}

	if n == 0 {
		return game, fmt.Errorf("CacheGameFindOne.fb_game_lists.%v,%v,n==0", platformName, code)
	}
	{
		gameCacheKey := fmt.Sprintf("game:game_id:%v:%v:%v", Prefix, platformName, game.GameId)
		gameCacheValByte, err := helper.JsonMarshal(game)
		if err == nil {
			MerchantRedis.Set(Ctx, gameCacheKey, string(gameCacheValByte), 0)
		}
	}
	{
		gameCacheKey := fmt.Sprintf("game:id:%v:%v:%v", Prefix, platformName, game.Id)
		gameCacheValByte, err := helper.JsonMarshal(game)
		if err == nil {
			MerchantRedis.Set(Ctx, gameCacheKey, string(gameCacheValByte), 0)
		}
	}
	return game, nil
}

func GameHistoryAdd(uid, gameId string) error {

	ts := time.Now().Unix()
	key := fmt.Sprintf(modules.CacheGameHistory, Prefix, uid)
	cmd := MerchantRedis.ZAdd(Ctx, key, redis.Z{
		Member: gameId,
		Score:  float64(ts),
	})
	_, err := cmd.Result()
	if err != nil {
		fmt.Println("GameHistoryAdd.ZAdd.ERR", uid, gameId)
		return err
	}

	zRem := MerchantRedis.ZRem(Ctx, key, "")
	err = zRem.Err()
	if err != nil {
		fmt.Println("GameHistoryAdd.ZRem.ERR", uid, gameId, err)
	}

	if MerchantRedis.ZCard(Ctx, key).Val() > 10 {
		zRangeByScoreCmd := MerchantRedis.ZRangeByScore(Ctx, key, &redis.ZRangeBy{
			Min:    "-inf",
			Max:    "+inf",
			Offset: 0,
			Count:  1,
		})
		res := zRangeByScoreCmd.Val()
		if len(res) == 1 {
			MerchantRedis.ZRem(Ctx, key, res[0])
		}
	}

	return nil
}

func CheckGameOnline(id, code string) bool {

	game := modules.Game{}
	conds := []interface{}{
		b.Eq("id", id),
	}
	t := b.Table(MerchantDB, "fb_game_lists").Debug()
	n, err := t.Where(conds...).Limit(1).Select(&game)
	if err != nil {
		return false
	}

	if n == 0 {
		return false
	}

	return game.Online == "1" && game.Code == code
}

func GameFindOneByGameId(platformName, gameId string) (modules.Game, error) {

	game := modules.Game{}
	conds := []interface{}{
		b.Eq("platform_name", platformName),
		b.Eq("game_id", gameId),
	}
	t := b.Table(MerchantDB, "fb_game_lists").Debug()
	n, err := t.Where(conds...).Limit(1).Select(&game)
	if err != nil {
		return game, fmt.Errorf("GameFindOneByGameId.fb_game_lists.%v,%v,%v", platformName, gameId, err)
	}

	if n == 0 {
		return game, fmt.Errorf("GameFindOneByGameId.fb_game_lists.%v,%v,n==0", platformName, gameId)
	}
	return game, nil
}

func GameIsCompliance(game modules.Game) bool {
	return game.Compliance == 1
}

func GetGameByBillNo(venueName, billNo string) modules.Game {

	var game modules.Game

	key := getBetGameCodeCacheKey(venueName, billNo)
	gameId := MerchantRedis.Get(context.Background(), key).Val()
	if gameId != "" {
		game, _ = CacheGameFindOne(venueName, gameId)
	}

	return game
}

func SetBetGameCodeCache(venueName, billNo, gameCode string, duration time.Duration) {
	key := getBetGameCodeCacheKey(venueName, billNo)
	MerchantRedis.Set(context.Background(), key, gameCode, duration).Val()
}

func getBetGameCodeCacheKey(venueName, billNo string) string {
	return fmt.Sprintf("vendor:betId:%s:%s", venueName, billNo)
}
