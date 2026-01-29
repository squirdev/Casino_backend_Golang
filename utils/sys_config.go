package utils

import (
	"fmt"
	"game/modules"
	"strconv"
	"strings"
	"time"
)

func CheckCompliance(ts time.Time) bool {
	power, _ := modules.GetSysConfigByKey(MerchantRedis, "front_switch")
	if power != "1" {
		return false
	}

	openTime, _ := modules.GetSysConfigByKey(MerchantRedis, "expected_deadline")
	if openTime == "" {
		return true
	}

	rangeStr := strings.Split(openTime, ",")
	if len(rangeStr) != 2 {
		return true
	}
	start, err := strconv.ParseInt(rangeStr[0], 10, 64)
	if err != nil {
		fmt.Println("ComplSwitchOpenTimeParseERR1", rangeStr, err)
		return true
	}
	end, err := strconv.ParseInt(rangeStr[1], 10, 64)
	if err != nil {
		fmt.Println("ComplSwitchOpenTimeParseERR2", rangeStr, err)
		return true
	}

	now := time.Now().UnixMilli()
	if now >= start && now <= end {
		return true
	}

	return false
}
