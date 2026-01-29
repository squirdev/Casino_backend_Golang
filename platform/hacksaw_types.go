package platform

type HacksawLoginRsp struct {
	StatusCode    int    `json:"statusCode"`
	StatusMessage string `json:"statusMessage"`
	Url           string `json:"url"`
}

// 定义基础请求结构体
type HacksawBaseRequest struct {
	Action string `json:"action"`
}

type HacksawBaseResponse struct {
	StatusCode    int    `json:"statusCode"`
	StatusMessage string `json:"statusMessage"`
}

type HacksawAuthReq struct {
	Action string `json:"action"`
	Secret string `json:"secret"`
	Token  string `json:"token"`
	GameId int64  `json:"gameId"`
}

type HacksawAuthRsp struct {
	StatusCode       int    `json:"statusCode"`
	StatusMessage    string `json:"statusMessage"`
	ExternalPlayerId string `json:"externalPlayerId"`
	Name             string `json:"name"`
	AccountCurrency  string `json:"accountCurrency"`
	AccountBalance   int64  `json:"accountBalance"`
	//ExternalSessionId string `json:"externalSessionId"`
	//LanguageId        string `json:"languageId"`
	//CountryId         string `json:"countryId"`
	//BirthDate         string `json:"birthDate"`
	//RegistrationDate  string `json:"registrationDate"`
	//BrandId           string `json:"brandId"`
	//Gender            string `json:"gender"`
	//MaxBetLevel       int64  `json:"maxBetLevel"`
	//DefaultBetLevel   int64  `json:"defaultBetLevel"`
	//MinBetLevel       int64  `json:"minBetLevel"`
}

type HacksawBalanceReq struct {
	Action            string `json:"action"`
	Secret            string `json:"secret"`
	ExternalPlayerId  string `json:"externalPlayerId"`
	ExternalSessionId string `json:"externalSessionId"`
	GameId            int64  `json:"gameId"`
}

type HacksawBalanceRsp struct {
	StatusCode      int    `json:"statusCode"`
	StatusMessage   string `json:"statusMessage"`
	AccountCurrency string `json:"accountCurrency"`
	AccountBalance  int64  `json:"accountBalance"`
}

type HacksawBetReq struct {
	Action            string `json:"action"`
	Secret            string `json:"secret"`
	ExternalPlayerId  string `json:"externalPlayerId"`
	Amount            int64  `json:"amount"`
	Currency          string `json:"currency"`
	RoundId           int64  `json:"roundId"`
	GameId            int64  `json:"gameId"`
	GameSessionId     int64  `json:"gameSessionId"`
	ExternalSessionId string `json:"externalSessionId"`
	TransactionId     int64  `json:"transactionId"`
}

type HacksawBetRsp struct {
	StatusCode            int    `json:"statusCode"`
	StatusMessage         string `json:"statusMessage"`
	ExternalTransactionId string `json:"externalTransactionId"`
	AccountBalance        int64  `json:"accountBalance"`
}

type HacksawCancelBetReq struct {
	Action                  string              `json:"action"`
	Secret                  string              `json:"secret"`
	ExternalPlayerId        string              `json:"externalPlayerId"`
	Amount                  int64               `json:"amount"`
	Currency                string              `json:"currency"`
	RoundId                 int64               `json:"roundId"`
	GameId                  int64               `json:"gameId"`
	GameSessionId           int64               `json:"gameSessionId"`
	ExternalSessionId       string              `json:"externalSessionId"`
	TransactionId           int64               `json:"transactionId"`
	RolledBackTransactionId int64               `json:"rolledBackTransactionId"`
	Ended                   bool                `json:"ended"`
	FreeRoundData           FreeRoundDataCancel `json:"freeRoundData"`
}

type FreeRoundDataCancel struct {
	FreeRoundActivationId int64  `json:"freeRoundActivationId"`
	CampaignId            string `json:"campaignId"`
	OfferId               string `json:"offerId"`
	FreespinValue         int64  `json:"freespinValue"`
}

type HacksawCancelBetRsp struct {
	StatusCode            int    `json:"statusCode"`
	StatusMessage         string `json:"statusMessage"`
	ExternalTransactionId string `json:"externalTransactionId"`
	AccountBalance        int64  `json:"accountBalance"`
}

type HacksawSettleReq struct {
	Action            string              `json:"action"`
	Secret            string              `json:"secret"`
	ExternalPlayerId  string              `json:"externalPlayerId"`
	Amount            int64               `json:"amount"`
	Currency          string              `json:"currency"`
	RoundId           int64               `json:"roundId"`
	GameId            int64               `json:"gameId"`
	GameSessionId     int64               `json:"gameSessionId"`
	ExternalSessionId string              `json:"externalSessionId"`
	TransactionId     int64               `json:"transactionId"`
	BetTransactionId  int64               `json:"betTransactionId"`
	Ended             bool                `json:"ended"`
	JackpotAmount     int64               `json:"jackpotAmount"`
	Type              string              `json:"type"`
	FreeRoundData     FreeRoundDataSettle `json:"freeRoundData"`
}

type FreeRoundDataSettle struct {
	FreeRoundActivationId int64  `json:"freeRoundActivationId"`
	CampaignId            string `json:"campaignId"`
	OfferId               string `json:"offerId"`
	FreeRoundsRemaining   int64  `json:"freeRoundsRemaining"`
}

type HacksawSettleRsp struct {
	StatusCode            int    `json:"statusCode"`
	StatusMessage         string `json:"statusMessage"`
	ExternalTransactionId string `json:"externalTransactionId"`
	AccountBalance        int64  `json:"accountBalance"`
}

type HacksawPromoReq struct {
	Action           string `json:"action"`
	Secret           string `json:"secret"`
	ExternalPlayerId string `json:"externalPlayerId"`
	Amount           int64  `json:"amount"`
	Currency         string `json:"currency"`
	PromotionId      int64  `json:"promotionId"`
	PromoPayoutId    int64  `json:"promoPayoutId"`
	ExternalPromoId  string `json:"externalPromoId"`
}

type HacksawPromoRsp struct {
	StatusCode            int    `json:"statusCode"`
	StatusMessage         string `json:"statusMessage"`
	ExternalTransactionId string `json:"externalTransactionId"`
	AccountBalance        int64  `json:"accountBalance"`
}

type HacksawEndSessionReq struct {
	Action            string `json:"action"`
	Secret            string `json:"secret"`
	ExternalPlayerId  string `json:"externalPlayerId"`
	Currency          string `json:"currency"`
	GameId            int64  `json:"gameId"`
	GameSessionId     int64  `json:"gameSessionId"`
	ExternalSessionId string `json:"externalSessionId"`
}

type HacksawEndSessionRsp struct {
	StatusCode    int    `json:"statusCode"`
	StatusMessage string `json:"statusMessage"`
}
