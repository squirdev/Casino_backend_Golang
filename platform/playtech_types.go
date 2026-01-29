package platform

import (
	"time"
)

var (
	PT_INVALID_REQUEST_PAYLOAD     = "INVALID_REQUEST_PAYLOAD"     //此代码表示服务无法反序列化请求。
	PT_INTERNAL_ERROR              = "INTERNAL_ERROR"              //内部服务错误。
	PT_CONSTRAINT_VIOLATION        = "CONSTRAINT_VIOLATION"        //请求的验证期间发生错误。
	PT_ERR_PLAYER_NOT_FOUND        = "ERR_PLAYER_NOT_FOUND"        //找不到玩家（不应重试）。
	PT_ERR_AUTHENTICATION_FAILED   = "ERR_AUTHENTICATION_FAILED"   //认证失败。玩家令牌无效/已过期（不应重试）。
	PT_ERR_REGULATORY_GENERAL      = "ERR_REGULATORY_GENERAL"      // 与监管相关的拒绝的通用错误代码（不应重试）。
	PT_ERR_INSUFFICIENT_FUNDS      = "ERR_INSUFFICIENT_FUNDS"      // 餘額不足
	PT_ERR_TRANSACTION_DECLINED    = "ERR_TRANSACTION_DECLINED"    // 交易因某原因被拒絕，將不會重試
	PT_ERR_REGULATORY_REALITYCHECK = "ERR_REGULATORY_REALITYCHECK" //玩家實境檢查已過期
)

func PlaytechFormatTimestamp(timestamp int64) string {
	// 将时间戳转换为 time.Time（假设是 Unix 时间戳，单位：秒）
	t := time.Unix(timestamp, 0)

	// 设置为 GMT 时区
	gmtLoc, _ := time.LoadLocation("GMT")
	t = t.In(gmtLoc)

	// 格式化时间
	// 2006-01-02 15:04:05.000 是 Go 的固定参考时间，用于格式化
	formattedTime := t.Format("2006-01-02 15:04:05.000")

	return formattedTime
}

type PlaytechErrorRsp struct {
	RequestId string        `json:"requestId"`
	Error     PlaytechError `json:"error"`
}

type PlaytechError struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type PlaytechPlayerData struct {
	CurrencyCode              string `json:"currencyCode"`
	CountryCode               string `json:"countryCode"`
	AccountVerificationStatus string `json:"accountVerificationStatus"`
	ExternalId                string `json:"externalId"`
}

type PlaytechLoginRsp struct {
	Code      int               `json:"code"`
	Message   string            `json:"message"`
	Data      PlaytechLoginData `json:"data"`
	Timestamp string            `json:"timestamp"`
}

type PlaytechFreeSpinConfig struct {
	TplCode string `json:"tpl_code"`
}

type PlaytechFreeSpinRsp struct {
	Code      int                  `json:"code"`
	Message   string               `json:"message"`
	Data      PlaytechFreeSpinData `json:"data"`
	Timestamp string               `json:"timestamp"`
}

type PlaytechFreeSpinData struct {
	RequestId         string            `json:"requestId"`
	BonusInstanceCode int               `json:"bonusInstanceCode"`
	Error             map[string]string `json:"error,omitempty"`
}

type PlaytechLoginData struct {
	Url string `json:"url"`
}

type PlaytechAuthReq struct {
	RequestId     string `json:"requestId"`
	Username      string `json:"username"`
	ExternalToken string `json:"externalToken"`
	//SubBrand      int64  `json:"subBrand"`
}

type PlaytechAuthRsp struct {
	RequestId     string `json:"requestId"`
	Username      string `json:"username"`
	ExternalToken string `json:"externalToken"`
	CurrencyCode  string `json:"currencyCode"`
	CountryCode   string `json:"countryCode"`
	//SubBrand      string             `json:"subBrand"`
	//PlayerMessage string             `json:"playerMessage"`
	//LoginDate     string             `json:"loginDate"`
	//Regulation    string             `json:"regulation"`
	//Error         PlaytechError      `json:"error"`
	//PlayerData    PlaytechPlayerData `json:"playerData"`
}

type PlaytechBalanceReq struct {
	RequestId     string `json:"requestId"`
	Username      string `json:"username"`
	ExternalToken string `json:"externalToken"`
}

type PlaytechBalanceRsp struct {
	RequestId string          `json:"requestId"`
	Balance   PlaytechBalance `json:"balance"`
}

type PlaytechBalance struct {
	Real      string `json:"real"`
	Timestamp string `json:"timestamp"`
}

type PlaytechNobodyRsp struct {
}

type PlaytechKeepaliveReq struct {
	RequestId     string `json:"requestId"`
	Username      string `json:"username"`
	ExternalToken string `json:"externalToken"`
	//TimeFromLastAction int64  `json:"timeFromLastAction"`
}

type PlaytechKeepaliveRsp struct {
	RequestId string `json:"requestId"`
}

type PlaytechLogoutReq struct {
	RequestId     string `json:"requestId"`
	Username      string `json:"username"`
	ExternalToken string `json:"externalToken"`
}

type PlaytechLogoutRsp struct {
	RequestId string `json:"requestId"`
}

type PlaytechFundChange struct {
	Type   string `json:"type"`   //REAL: 真钱余额。 BONUS: 奖池余额。
	Amount string `json:"amount"` //decimalPrecision: 22 decimalScale: 2
}

type PlaytechBetDetails struct {
	TableCoverage int64  `json:"tableCoverage"` //桌面覆盖率，表示所有下注覆盖的位置百分比
	BetType       string `json:"betType"`       //MAIN_BET: 主要下注。 SIDE_BET: 边注
}

type PlaytechLiveTableDetails struct {
	DealerName  string `json:"dealerName"`  //真人游戏桌上荷官的姓名
	LaunchAlias string `json:"launchAlias"` //前进行的真人游戏的直接启动URL中使用的别名
	TableId     string `json:"tableId"`     //唯一的桌子标识符
	TableName   string `json:"tableName"`   //真人游戏桌的名称
}

type PlaytechBonusChange struct {
	RemoteBonusCode   string                    `json:"remoteBonusCode"`   //标识运营方的奖金实例
	BonusInstanceCode string                    `json:"bonusInstanceCode"` //Playtech 方的奖金实例的唯一标识符
	FreeSpinChange    PlaytechFreeSpinChange    `json:"freeSpinChange"`    //关于变化的免费旋转的信息
	GoldenChipsChange PlaytechGoldenChipsChange `json:"goldenChipsChange"` //关于变化的黄金筹码的信息
	BonusTemplateId   string                    `json:"bonusTemplateId"`   //奖金模板的代码
	RemoteFreeSpin    string                    `json:"remoteFreeSpin"`
}

type PlaytechFreeSpinChange struct {
	Count int64  `json:"count"`
	Value string `json:"value"`
}
type PlaytechGoldenChipsChange struct {
	Count int64  `json:"count"`
	Value string `json:"value"`
}

type PlaytechGameMetadata struct {
	GameVersion string `json:"gameVersion"` //特定登入周期中使用的游戏版本
	PayTableId  string `json:"payTableId"`  //游戏支付表标识符
}

type PlaytechJackpotContribution struct {
	Amount         string                           `json:"amount"`    //特定登入周期中使用的游戏版本
	JackpotId      string                           `json:"jackpotId"` //游戏支付表标识符
	SubJackpotInfo []PlaytechSubJackpotContribution `json:"subJackpotInfo"`
}

type PlaytechSubJackpotContribution struct {
	Amount    string `json:"amount"`    //贡献给子奖池奖金的金额
	JackpotId string `json:"jackpotId"` //子奖池网络ID
}

type PlaytechBetReq struct {
	RequestId            string                        `json:"requestId"`
	Username             string                        `json:"username"`
	ExternalToken        string                        `json:"externalToken"`
	GameRoundCode        string                        `json:"gameRoundCode"`
	TransactionCode      string                        `json:"transactionCode"`
	TransactionDate      string                        `json:"transactionDate"`
	Amount               string                        `json:"amount"`
	InternalFundChanges  []PlaytechFundChange          `json:"internalFundChanges"`
	GameCodeName         string                        `json:"gameCodeName"`
	BetDetails           PlaytechBetDetails            `json:"betDetails"`
	LiveTableDetails     *PlaytechLiveTableDetails     `json:"liveTableDetails"`
	BonusChanges         []PlaytechBonusChange         `json:"bonusChanges"`
	GameMetadata         PlaytechGameMetadata          `json:"gameMetadata"`
	JackpotContributions []PlaytechJackpotContribution `json:"jackpotContributions"`
}

type PlaytechBetRsp struct {
	RequestId               string          `json:"requestId"`
	ExternalTransactionCode string          `json:"externalTransactionCode"`
	ExternalTransactionDate string          `json:"externalTransactionDate"`
	Balance                 PlaytechBalance `json:"balance"`
}

type PlaytechPay struct {
	TransactionCode        string               `json:"transactionCode"`
	TransactionDate        string               `json:"transactionDate"`
	Amount                 string               `json:"amount"`
	Type                   string               `json:"type"` //WIN: 玩家赢钱 REFUND: 退款给玩家
	BetType                string               `json:"betType"`
	InternalFundChanges    []PlaytechFundChange `json:"internalFundChanges"`
	RelatedTransactionCode string               `json:"relatedTransactionCode"`
}

type PlaytechJackpot struct {
	ContributionAmount   string                        `json:"contributionAmount"`   //
	WinAmount            string                        `json:"winAmount"`            //
	JackpotId            string                        `json:"jackpotId"`            //
	JackpotContributions []PlaytechJackpotContribution `json:"jackpotContributions"` //
}

type PlaytechGameRoundClose struct {
	Date             string                     `json:"date"`             //
	RngGeneratorId   string                     `json:"rngGeneratorId"`   //
	RngSoftwareId    string                     `json:"rngSoftwareId"`    //
	GameRoundSummary []PlaytechGameRoundSummary `json:"gameRoundSummary"` //
}

type PlaytechGameRoundSummary struct {
	BaseBetAmount        string `json:"baseBetAmount"`        //
	BaseWinAmount        string `json:"baseWinAmount"`        //
	BonusRoundCount      int64  `json:"bonusRoundCount"`      //
	BonusRoundWinAmount  string `json:"bonusRoundWinAmount"`  //
	GambleRoundCount     int64  `json:"gambleRoundCount"`     //
	GambleRoundBetAmount string `json:"gambleRoundBetAmount"` //
	GambleRoundWinAmount string `json:"gambleRoundWinAmount"` //
}

type PlaytechGameroundresultReq struct {
	RequestId        string                    `json:"requestId"`
	Username         string                    `json:"username"`
	ExternalToken    string                    `json:"externalToken"`
	GameRoundCode    string                    `json:"gameRoundCode"`
	GameCodeName     string                    `json:"gameCodeName"`
	GameHistoryUrl   string                    `json:"gameHistoryUrl"`
	Pay              PlaytechPay               `json:"pay"`
	Jackpot          PlaytechJackpot           `json:"jackpot"`
	GameRoundClose   PlaytechGameRoundClose    `json:"gameRoundClose"`
	LiveTableDetails *PlaytechLiveTableDetails `json:"liveTableDetails"`
}

type PlaytechGameroundresultRsp struct {
	RequestId               string          `json:"requestId"`
	ExternalTransactionCode string          `json:"externalTransactionCode"`
	ExternalTransactionDate string          `json:"externalTransactionDate"`
	Balance                 PlaytechBalance `json:"balance"`
}

type PlaytechNotifyBonusEventReq struct {
	RequestId          string                    `json:"requestId"`
	Username           string                    `json:"username"`
	RemoteBonusCode    string                    `json:"remoteBonusCode"`
	BonusInstanceCode  string                    `json:"bonusInstanceCode"`
	ResultingStatus    string                    `json:"resultingStatus"` //ACCEPTED：事件结果导致奖金进入接受状态。 REMOVED：事件结果导致奖金进入移除状态。
	Date               string                    `json:"date"`
	BonusBalanceChange string                    `json:"bonusBalanceChange"`
	FreeSpinsChange    int64                     `json:"freeSpinsChange"`
	GoldenChipsChange  PlaytechGoldenChipsChange `json:"goldenChipsChange"`
	BonusTemplateId    string                    `json:"bonusTemplateId"`
	FreeSpinValue      string                    `json:"freeSpinValue"`
}

type PlaytechNotifyBonusEventRsp struct {
	RequestId string `json:"requestId"`
}

type PlaytechBonusInfo struct {
	RemoteBonusCode   string `json:"remoteBonusCode"`   //
	BonusInstanceCode string `json:"bonusInstanceCode"` //
	BonusTemplateId   string `json:"bonusTemplateId"`   //
	BonusType         string `json:"bonusType"`         //FREESPIN: 免费旋转奖金 GOLDENCHIP: 黄金筹码奖金 PREWAGER: 预赌奖金 AFTERWAGER: 赌注奖金 CASH: 现金奖金 FREESPIN2: 免费旋转奖金2 POKER: 扑克奖金
}

type PlaytechTransferfundsReq struct {
	RequestId         string            `json:"requestId"`
	Username          string            `json:"username"`
	TransactionCode   string            `json:"transactionCode"`
	TransactionDate   string            `json:"transactionDate"`
	Amount            string            `json:"amount"`
	BonusInstanceCode string            `json:"bonusInstanceCode"`
	BonusTemplateId   string            `json:"bonusTemplateId"`
	Type              string            `json:"type"` //BONUS：所有与奖金相关的资金。附加信息在专用bonusInfo对象中提供
	BonusInfo         PlaytechBonusInfo `json:"bonusInfo"`
}

type PlaytechTransferfundsRsp struct {
	RequestId               string          `json:"requestId"`
	ExternalTransactionCode string          `json:"externalTransactionCode"`
	ExternalTransactionDate string          `json:"externalTransactionDate"`
	Balance                 PlaytechBalance `json:"balance"`
}
