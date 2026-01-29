package utils

import "github.com/shopspring/decimal"

var (
	uatPrefixs = map[string]bool{
		"uat": true,
		"tst": true,
	}
	uatAccounts = map[string]bool{
		"9888888050": true, // 测试
		"9888888060": true, // 测试
		"9888888056": true, // 测试
		"9888888059": true, // 测试
		"9113000000": true, // 测试
		"9131000000": true, // 测试
		"9220000000": true, // 产品
		"9220000001": true, // 产品
		"9220000002": true, // 产品
		"9220000003": true, // 产品
		"9220000004": true, // 产品
		"9220000005": true, // 产品
		"9220000006": true, // 产品
		"9220000007": true, // 产品
		"9220000008": true, // 产品
		"9220000009": true, // 产品
		"9220000010": true, // 产品
	}
	ten = decimal.NewFromInt(50)
)

// uat环境账号检测
func checkoutBetAmount(prefix, phone string, amount decimal.Decimal) bool {

	if _, ok := uatPrefixs[prefix]; ok {
		if _, ok1 := uatAccounts[phone]; !ok1 {
			TgSend("betLimit,%v,%v", phone, amount.String())
			return false
		}

		if amount.GreaterThan(ten) {
			TgSend("betLimit,%v,%v", phone, amount.String())
			return false
		}
	}

	return true
}
