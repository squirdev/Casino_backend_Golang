package platform

var UUSlot = "332"

type UULaunchResp struct {
	Status           int    `json:"Status"`           // 状态码，例如 200
	Description      string `json:"Description"`      // 描述，例如 "Success"
	ResponseDateTime string `json:"ResponseDateTime"` // 响应时间，UTC yyyy-MM-dd HH:mm:ss
	Url              string `json:"Url"`              // 玩家启动游戏的游戏网址
}

type UUBalanceReq struct {
	OperatorId      string `json:"OperatorId"`      // 运营商ID
	RequestDateTime string `json:"RequestDateTime"` // 请求时间(yyyy-MM-dd HH:mm:ss)
	Signature       string `json:"Signature"`       // 签名MD5 (FunctionName + RequestDateTime + OperatorId + SecretKey + PlayerId)
	PlayerId        string `json:"PlayerId"`        // 运营商系统中的玩家ID
	Currency        string `json:"Currency"`        // 币种
	AuthToken       string `json:"AuthToken"`       // AuthToken用于验证和验证玩家的游戏会话。
}

type UUBalanceResp struct {
	Status           int     `json:"Status"`           // 状态码，例如 200
	Description      string  `json:"Description"`      // 描述，例如 "Success"
	ResponseDateTime string  `json:"ResponseDateTime"` // 响应时间，UTC yyyy-MM-dd HH:mm:ss
	Balance          float64 `json:"Balance"`          // 玩家可用余额
}

type UUBetReq struct {
	OperatorId       string  `json:"OperatorId"`       // 运营商ID
	RequestDateTime  string  `json:"RequestDateTime"`  // UTC+0时间，yyyy-MM-dd HH:mm:ss，仅用于签名
	Signature        string  `json:"Signature"`        // MD5(FunctionName+BetId+RequestDateTime+OperatorId+SecretKey+PlayerId)
	PlayerId         string  `json:"PlayerId"`         // 玩家ID（运营商侧）
	Currency         string  `json:"Currency"`         // 货币代码，如 MYR、SGD
	RoundId          int     `json:"RoundId"`          // 回合ID（可多人共用）
	BetId            int     `json:"BetId"`            // 唯一下注交易ID
	GameCode         string  `json:"GameCode"`         // 游戏代码
	GameType         string  `json:"GameType"`         // 游戏类型，如 Slots/Arcade
	BetAmount        float64 `json:"BetAmount"`        // 下注金额，示例 12345678.1234（建议按字符串/Decimal处理）
	ExchangeRate     float64 `json:"ExchangeRate"`     // 汇率，示例 1.0000（建议按字符串/Decimal处理）
	TranDateTime     string  `json:"TranDateTime"`     // 实际交易UTC时间，yyyy-MM-dd HH:mm:ss
	AuthToken        string  `json:"AuthToken"`        // 会话令牌
	ProviderTimeZone string  `json:"ProviderTimeZone"` // 供应商时区
	ProviderTranDt   string  `json:"ProviderTranDt"`   // 供应商时区的交易时间，yyyy-MM-dd HH:mm:ss
}

type UUGameResultReq struct {
	OperatorId       string  `json:"OperatorId"`       // 运营商ID
	RequestDateTime  string  `json:"RequestDateTime"`  // UTC+0时间，yyyy-MM-dd HH:mm:ss，仅用于签名
	Signature        string  `json:"Signature"`        // MD5(FunctionName+ResultId+RequestDateTime+OperatorId+SecretKey+PlayerId)
	PlayerId         string  `json:"PlayerId"`         // 玩家ID（运营商系统）
	Currency         string  `json:"Currency"`         // 货币代码，如 MYR, SGD
	ResultId         int64   `json:"ResultId"`         // 唯一结果交易ID（用于确保唯一性 & 查询交易详情）
	BetId            int     `json:"BetId"`            // 唯一下注交易ID
	RoundId          int     `json:"RoundId"`          // 回合ID（可多人共享）
	GameCode         string  `json:"GameCode"`         // 游戏代码
	GameType         string  `json:"GameType"`         // 游戏类型，如 Slots, Arcade
	GameName         string  `json:"GameName"`         // 游戏名称（英文/描述）
	ResultType       int     `json:"ResultType"`       // 游戏结果类型
	BetAmount        float64 `json:"BetAmount"`        // 投注金额，示例：12345678.1234
	ValidBetAmount   float64 `json:"ValidBetAmount"`   // 有效投注金额
	Payout           float64 `json:"Payout"`           // 派彩金额，可为0
	WinLose          float64 `json:"WinLose"`          // 输赢金额（派彩-投注额，可为负）
	ExchangeRate     float64 `json:"ExchangeRate"`     // 汇率，例如 1.0000
	TranDateTime     string  `json:"TranDateTime"`     // 实际交易UTC时间 yyyy-MM-dd HH:mm:ss
	ProviderTimeZone string  `json:"ProviderTimeZone"` // 供应商时区
	ProviderTranDt   string  `json:"ProviderTranDt"`   // 供应商时区的交易时间
	RoundType        int     `json:"RoundType"`        // 轮次类型
}

type UURollbackReq struct {
	OperatorId       string  `json:"OperatorId"`       // 运营商ID
	RequestDateTime  string  `json:"RequestDateTime"`  // UTC+0时间 yyyy-MM-dd HH:mm:ss，仅用于签名
	Signature        string  `json:"Signature"`        // MD5(FunctionName+BetId+RequestDateTime+OperatorId+SecretKey+PlayerId)
	PlayerId         string  `json:"PlayerId"`         // 玩家ID（运营商系统）
	Currency         string  `json:"Currency"`         // 货币代码，如 MYR、SGD
	RoundId          int     `json:"RoundId"`          // 游戏回合ID（可多人共享）
	BetId            int     `json:"BetId"`            // 唯一下注交易ID（确保唯一性）
	GameCode         string  `json:"GameCode"`         // 游戏代码
	GameType         string  `json:"GameType"`         // 游戏类型（如 Slots、Arcade）
	BetAmount        float64 `json:"BetAmount"`        // 下注金额（用于更新余额，建议 decimal/string）
	ExchangeRate     float64 `json:"ExchangeRate"`     // 汇率，例如 1.0000
	TranDateTime     string  `json:"TranDateTime"`     // 实际交易UTC时间 yyyy-MM-dd HH:mm:ss
	RollbackType     int     `json:"RollbackType"`     // 回滚类型（参考枚举）
	ProviderTimeZone string  `json:"ProviderTimeZone"` // 供应商时区
	ProviderTranDt   string  `json:"ProviderTranDt"`   // 供应商时区的交易时间
}

type UUCashBonusReq struct {
	OperatorId       string  `json:"OperatorId"`       // 运营商ID
	RequestDateTime  string  `json:"RequestDateTime"`  // UTC+0时间 yyyy-MM-dd HH:mm:ss，仅用于签名
	Signature        string  `json:"Signature"`        // MD5(FunctionName+TranId+RequestDateTime+OperatorId+SecretKey+PlayerId)
	PlayerId         string  `json:"PlayerId"`         // 玩家ID（运营商系统）
	Currency         string  `json:"Currency"`         // 货币代码，如 MYR、SGD
	TranId           string  `json:"TranId"`           // 唯一下注交易ID（确保唯一性）
	BonusId          string  `json:"BonusId"`          // 奖金代码（区分不同奖金类型）
	BonusName        string  `json:"BonusName"`        // 奖金名称
	Payout           float64 `json:"Payout"`           // 奖金金额，例如 12345678.1234
	ExchangeRate     float64 `json:"ExchangeRate"`     // 汇率，例如 1.0000
	TranDateTime     string  `json:"TranDateTime"`     // 实际交易UTC时间 yyyy-MM-dd HH:mm:ss
	Result           string  `json:"Result"`           // 奖金结果的字符串表示
	ProviderTimeZone string  `json:"ProviderTimeZone"` // 供应商时区
	ProviderTranDt   string  `json:"ProviderTranDt"`   // 供应商时区的交易时间
}

type UUJackpotReq struct {
	OperatorId       string  `json:"OperatorId"`       // 运营商ID
	RequestDateTime  string  `json:"RequestDateTime"`  // UTC+0时间 yyyy-MM-dd HH:mm:ss，仅用于签名
	Signature        string  `json:"Signature"`        // MD5(FunctionName+SessionId+RequestDateTime+OperatorId+SecretKey+PlayerId)
	PlayerId         string  `json:"PlayerId"`         // 玩家ID（运营商系统）
	Currency         string  `json:"Currency"`         // 货币代码，如 MYR、SGD
	TranId           string  `json:"TranId"`           // 唯一下注交易ID（确保唯一性）
	JackpotId        int64   `json:"JackpotId"`        // 唯一的大奖代码代表不同的大奖类型
	Payout           float64 `json:"Payout"`           // 奖金金额，例如 12345678.1234
	ExchangeRate     float64 `json:"ExchangeRate"`     // 汇率
	TranDateTime     string  `json:"TranDateTime"`     // 实际交易UTC时间 yyyy-MM-dd HH:mm:ss
	Result           string  `json:"AuthToken"`        // 现金奖金结果的字符串表示
	ProviderTimeZone string  `json:"ProviderTimeZone"` // 供应商时区
	ProviderTranDt   string  `json:"ProviderTranDt"`   // 供应商时区的交易时间
}

type UUBuyInReq struct {
	OperatorId       string  `json:"OperatorId"`       // 运营商ID
	RequestDateTime  string  `json:"RequestDateTime"`  // UTC+0时间 yyyy-MM-dd HH:mm:ss，仅用于签名
	Signature        string  `json:"Signature"`        // MD5(FunctionName+SessionId+RequestDateTime+OperatorId+SecretKey+PlayerId)
	PlayerId         string  `json:"PlayerId"`         // 玩家ID（运营商系统）
	Currency         string  `json:"Currency"`         // 货币代码，如 MYR、SGD
	SessionId        int64   `json:"SessionId"`        // 唯一交易ID（供应商系统内的游戏轮次）
	GameCode         string  `json:"GameCode"`         // 游戏代码
	Amount           float64 `json:"Amount"`           // 购买金额（更新余额用）
	TranDateTime     string  `json:"TranDateTime"`     // 实际交易UTC时间 yyyy-MM-dd HH:mm:ss
	AuthToken        string  `json:"AuthToken"`        // 玩家会话认证令牌
	ProviderTimeZone string  `json:"ProviderTimeZone"` // 供应商时区
	ProviderTranDt   string  `json:"ProviderTranDt"`   // 供应商时区的交易时间
}

type UUBuyOutReq struct {
	OperatorId       string  `json:"OperatorId"`       // 操作员ID
	RequestDateTime  string  `json:"RequestDateTime"`  // UTC+0时间 yyyy-MM-dd HH:mm:ss，仅用于签名
	Signature        string  `json:"Signature"`        // MD5(FunctionName+TranId+RequestDateTime+OperatorId+SecretKey+PlayerId)
	PlayerId         string  `json:"PlayerId"`         // 玩家ID（运营商系统）
	Currency         string  `json:"Currency"`         // 货币代码，例如 MYR、SGD
	TranId           int64   `json:"TranId"`           // 结果交易ID（唯一值，用于防重复）
	SessionId        int64   `json:"SessionId"`        // 游戏轮次交易ID
	GameCode         string  `json:"GameCode"`         // 游戏代码
	Payout           float64 `json:"Payout"`           // 赔付金额，没有赔付时为0
	TranDateTime     string  `json:"TranDateTime"`     // 实际交易UTC时间 yyyy-MM-dd HH:mm:ss
	ProviderTimeZone string  `json:"ProviderTimeZone"` // 供应商时区
	ProviderTranDt   string  `json:"ProviderTranDt"`   // 供应商时区的交易时间
}

type UUCommonResp struct {
	Status           int     `json:"Status"`           // 状态码（参考运营商错误/状态码表）
	Description      string  `json:"Description"`      // 状态描述
	ResponseDateTime string  `json:"ResponseDateTime"` // UTC+0时间 yyyy-MM-dd HH:mm:ss，仅用于签名
	OldBalance       float64 `json:"OldBalance"`       // 派发前余额
	NewBalance       float64 `json:"NewBalance"`       // 派发后余额
}

type UUUpdateGameResultReq struct {
	OperatorId       string  `json:"OperatorId"`       // 操作员ID
	RequestDateTime  string  `json:"RequestDateTime"`  // UTC+0时间 yyyy-MM-dd HH:mm:ss，仅用于签名
	Signature        string  `json:"Signature"`        // MD5(FunctionName+ResultId+RequestDateTime+OperatorId+SecretKey+PlayerId)
	PlayerId         string  `json:"PlayerId"`         // 玩家ID（运营商系统）
	Currency         string  `json:"Currency"`         // 货币代码，例如 MYR、SGD
	ResultId         int64   `json:"ResultId"`         // 结果交易ID（唯一，保证不重复）
	SessionId        int64   `json:"SessionId"`        // 游戏轮次交易ID
	GameCode         string  `json:"GameCode"`         // 游戏代码
	TotalAmount      float64 `json:"TotalAmount"`      // 总下注金额
	TotalPayout      float64 `json:"TotalPayout"`      // 总赔付金额（没有赔付时为0）
	TranDateTime     string  `json:"TranDateTime"`     // 实际交易UTC时间 yyyy-MM-dd HH:mm:ss
	IsRoundEnd       bool    `json:"isRoundEnd"`       // 是否回合结束 (false=进行中, true=已完成)
	ProviderTimeZone string  `json:"ProviderTimeZone"` // 供应商时区
	ProviderTranDt   string  `json:"ProviderTranDt"`   // 供应商时区的交易时间
}

type UUUpdateGameResultResp struct {
	Status           int    `json:"Status"`           // 状态码（参考运营商错误/状态码表）
	Description      string `json:"Description"`      // 状态描述
	ResponseDateTime string `json:"ResponseDateTime"` // UTC+0时间 yyyy-MM-dd HH:mm:ss，仅用于签名
}
