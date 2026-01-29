package platform

type OPLaunchReq struct {
	Action        int    `json:"action"`        // 动作码，例如 27
	Ts            int64  `json:"ts"`            // Unix 时间戳，当前系统时间
	Parent        string `json:"parent"`        // 代理账号
	UID           string `json:"uid"`           // 玩家账号，只能包含 a-z、0-9，最多 70 个字符
	GType         string `json:"gType"`         // 游戏类型
	MType         string `json:"mType"`         // 游戏代码（填入则不需要填写 jackpotTypeId）
	JackpotTypeID int    `json:"jackpotTypeId"` // 彩金类型编号（填入则不需要填写 mType）
	// 可选
	Name                    string   `json:"name,omitempty"`                    // 玩家名称，只能包含 A-Z、a-z、0-9，最多 70 个字符
	Lang                    string   `json:"lang,omitempty"`                    // 语言
	LobbyURL                string   `json:"lobbyURL,omitempty"`                // 返回页面 URL
	JackpotGroup            string   `json:"jackpotGroup,omitempty"`            // 游戏内彩金群组（未填则使用默认群组）
	IsRedirectAllowed       bool     `json:"isRedirectAllowed,omitempty"`       // 是否允许游戏内跳转
	CampaignInvitationCodes []string `json:"campaignInvitationCodes,omitempty"` // 活动邀请码列表
}
type OPLaunchResp struct {
	Status  string `json:"status"`   // 状态码
	ErrText string `json:"err_text"` // 错误信息
	Path    string `json:"path"`     // 游戏链接
}

type OPCommonReq struct {
	Action int `json:"action"`
}

type OPCommonResp struct {
	Status  string  `json:"status"`   // 状态码 0000: 成功
	ErrText string  `json:"err_text"` // 错误信息，当 status != "0000" 时返回
	Balance float64 `json:"balance"`  // 玩家当前余额
}

type OPBetReq struct {
	Action               int     `json:"action"`               // 动作码 (例: 1)
	Ts                   int64   `json:"ts"`                   // 当前系统时间 (Unix 时间戳)
	TransferID           int64   `json:"transferId"`           // 交易序号 (唯一值)
	UID                  string  `json:"uid"`                  // 玩家账号
	GameSeqNo            int64   `json:"gameSeqNo"`            // 游戏序号 (依游戏类型唯一值)
	GType                int     `json:"gType"`                // 游戏类型
	MType                int     `json:"mType"`                // 游戏代码
	GameDate             string  `json:"gameDate"`             // 游戏开始时间 (DateTime 格式，具体格式需参考对接文档)
	Currency             string  `json:"currency"`             // 币别 (参照附录货币代码)
	Bet                  float64 `json:"bet"`                  // 押注金额
	JackpotContribute    float64 `json:"jackpotContribute"`    // 彩金贡献值
	IsJoinMysteryJackpot bool    `json:"isJoinMysteryJackpot"` // 是否参与神秘彩金
}

type OPRollbackReq struct {
	Action     int    `json:"action"`     // 动作码 (例: 2)
	Ts         int64  `json:"ts"`         // 当前系统时间 (Unix 时间戳)
	TransferID int64  `json:"transferId"` // 交易序号 (唯一值)
	UID        string `json:"uid"`        // 玩家账号
	MType      int    `json:"mType"`      // 游戏代码
}

type OPBalanceReq struct {
	Action   int    `json:"action"`   // 动作码 (例: 3)
	Ts       int64  `json:"ts"`       // 当前系统时间 (Unix 时间戳)
	UID      string `json:"uid"`      // 玩家账号
	Currency string `json:"currency"` // 币别，参照附录货币代码
}

type OPGameResultReq struct {
	Action               int     `json:"action"`               // 动作码 (例: 4)
	Ts                   int64   `json:"ts"`                   // 当前系统时间 (Unix 时间戳)
	TransferID           int64   `json:"transferId"`           // 交易序号 (唯一值)
	GameSeqNo            int64   `json:"gameSeqNo"`            // 游戏序号 (依游戏类型唯一值)
	UID                  string  `json:"uid"`                  // 玩家账号
	GType                int     `json:"gType"`                // 游戏类型
	MType                int     `json:"mType"`                // 游戏代码
	GameDate             string  `json:"gameDate"`             // 游戏开始时间 (DateTime)
	ReportDate           string  `json:"reportDate"`           // 帐务时间 (DateTime)
	Currency             string  `json:"currency"`             // 币别，参照附录货币代码
	Bet                  float64 `json:"bet"`                  // 押注金额
	Win                  float64 `json:"win"`                  // 游戏赢分 (包含彩金赢分)
	NetWin               float64 `json:"netWin"`               // 总输赢
	HasFreeGame          int     `json:"hasFreeGame"`          // 免费游戏 (0=否, 1=是)
	HasBonusGame         int     `json:"hasBonusGame"`         // 奖金游戏 (0=否, 1=是)
	IsJoinMysteryJackpot bool    `json:"isJoinMysteryJackpot"` // 是否参与神秘彩金
	LastModifyTime       string  `json:"lastModifyTime"`       // 最后修改时间 (DateTime)
	JackpotWin           float64 `json:"jackpotWin"`           // 彩金赢分
	JackpotContribute    float64 `json:"jackpotContribute"`    // 彩金贡献值
}

type OPCashBonusReq struct {
	Action                    int     `json:"action"`                    // 动作码 (例: 11)
	Ts                        int64   `json:"ts"`                        // 当前系统时间 (Unix 时间戳)
	TransferID                int64   `json:"transferId"`                // 交易序号 (唯一值)
	CampaignName              string  `json:"campaignName"`              // 活动名称
	CampaignInvitationCode    string  `json:"campaignInvitationCode"`    // 活动邀请码
	CampaignStartTime         string  `json:"campaignStartTime"`         // 活动起始时间 (DateTime)
	CampaignEndTime           string  `json:"campaignEndTime"`           // 活动结束时间 (DateTime)
	SubCampaignName           string  `json:"subCampaignName"`           // 子活动名称
	SubCampaignCycleStartTime string  `json:"subCampaignCycleStartTime"` // 子活动周期起始时间 (DateTime)
	SubCampaignCycleEndTime   string  `json:"subCampaignCycleEndTime"`   // 子活动周期结束时间 (DateTime)
	UID                       string  `json:"uid"`                       // 玩家账号
	Currency                  string  `json:"currency"`                  // 币别
	AwardAmount               float64 `json:"awardAmount"`               // 获奖金额
	AwardTime                 string  `json:"awardTime"`                 // 获奖时间 (DateTime)
	PayoutTime                string  `json:"payoutTime"`                // 派彩时间 (DateTime)
}
