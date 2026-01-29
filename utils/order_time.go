package utils

import (
	"fmt"
	"strconv"
	"time"
)

func SetOrderTime(billNoHash uint64, createdAt int64, duration time.Duration) error {

	key := fmt.Sprintf("gameordertime:%v", billNoHash)
	err := MerchantRedis.Set(Ctx, key, createdAt, duration).Err()
	if err != nil {
		return err
	}
	return nil
}

func GetOrderTime(billNoHash uint64) (int64, error) {

	key := fmt.Sprintf("gameordertime:%v", billNoHash)
	createAtStr, err := MerchantRedis.Get(Ctx, key).Result()
	if err != nil {
		return 0, err
	}

	createdAt, err := strconv.Atoi(createAtStr)
	if err != nil {
		return 0, err
	}
	return int64(createdAt), nil
}

func DelOrderTime(billNoHash uint64) error {
	key := fmt.Sprintf("gameordertime:%v", billNoHash)
	err := MerchantRedis.Del(Ctx, key).Err()
	if err != nil {
		return err
	}
	return nil
}
