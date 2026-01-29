package utils

import (
	"context"
	"fmt"
	"time"
)

func SetLoginDomain(uid string, host string) {
	domainkey := fmt.Sprintf("game:user:domain:%s", uid)
	MerchantRedis.Set(context.Background(),
		domainkey,
		host,
		time.Hour*48).Result()
}

func GetLoginDomain(uid string) (string, error) {

	domainkey := fmt.Sprintf("game:user:domain:%s", uid)
	domain, err := MerchantRedis.Get(context.Background(), domainkey).Result()
	if err != nil {
		return "", err
	}
	return domain, nil
}
