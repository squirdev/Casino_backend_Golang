package platform

// PandaRsp API 响应结构体
type PandaRsp struct {
	Code int          `json:"code"`
	Msg  string       `json:"msg"`
	Data PandaRspData `json:"data"`
}

// PandaRspData 响应中的 data 字段
type PandaRspData struct {
	UserToken  string `json:"user_token"`
	GameURL    string `json:"game_url"`
	GameConfig string `json:"game_config"`
}

// PandaRspData 响应中的 data 字段
type PandaBalanceRsp struct {
	Code int                 `json:"code"`
	Msg  string              `json:"msg"`
	Data PandaBalanceRspData `json:"data"`
}

type PandaBalanceRspData struct {
	Balance PandaBalance `json:"balance"`
}

// PandaBalance 余额对象
type PandaBalance struct {
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
}

type PandaDebitParams struct {
	BizID    string `json:"biz_id"`   //交易号
	RoundID  string `json:"round_id"` //局号
	GameID   int    `json:"game_id"`
	GameCode string `json:"game_code"`
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
	Reason   string `json:"reason"`
	GameName string `json:"game_name"`
}

type PandaCreditAndSettleParams struct {
	BizID           string `json:"biz_id"`   //交易号
	RoundID         string `json:"round_id"` //局号
	GameID          int    `json:"game_id"`
	GameCode        string `json:"game_code"`
	UserID          string `json:"user_id"`
	Currency        string `json:"currency"`
	BetAmount       string `json:"bet_amount"`
	PayOut          string `json:"pay_out"`
	Multiplier      string `json:"multiplier"`
	StartTime       int    `json:"start_time"`
	EndTime         int    `json:"end_time"`
	Result          string `json:"result"`
	GameName        string `json:"game_name"`
	ActualBetAmount string `json:"actual_bet_amount"`
}

type PandaErrorNotifyReq struct {
	Method  string           `json:"method"`  // Operation type (e.g., "debit")
	Payload PandaPayloadData `json:"payload"` // Nested JSON payload
	ErrMsg  string           `json:"err_msg"` // Error message (e.g., "http status code error, code:404")
}

type PandaPayloadData struct {
	BizID    string `json:"biz_id"`    // Business ID (e.g., "gp0001930205169641025536-1-3")
	RoundID  string `json:"round_id"`  // Round ID (e.g., "1930205169641025536")
	GameID   int64  `json:"game_id"`   // Game ID (e.g., 1797709382267)
	UserID   string `json:"user_id"`   // User ID (e.g., "1")
	Currency string `json:"currency"`  // Currency code (e.g., "PHP")
	Amount   string `json:"amount"`    // Amount (e.g., "50")
	Reason   string `json:"reason"`    // Reason for transaction (e.g., "lose")
	GameName string `json:"game_name"` // Game name (e.g., "monopoly")
	GameCode string `json:"game_code"` // Game code (e.g., "gp_table_32")
}
