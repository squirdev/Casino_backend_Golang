package utils

type Platform struct {
	Id           string `json:"id"`
	EnName       string `json:"en_name"`
	GameType     string `json:"game_type"`
	ZkState      string `json:"zk_state"`
	State        string `json:"state"`
	Maintained   string `json:"maintained"`
	MaintainedSt int    `json:"maintained_st"`
	MaintainedEt int    `json:"maintained_et"`
	Currency     string `json:"currency"`
	Lang         string `json:"lang"`
	Seq          int    `json:"seq"`
	Logo         string `json:"logo"`
	Nav          string `json:"nav"`
	CreatedAt    int    `json:"created_at"`
	UpdatedAt    int    `json:"updated_at"`
	UpdatedUid   string `json:"updated_uid"`
	UpdatedName  string `json:"updated_name"`
	ZhName       string `json:"zh_name"`
	PtName       string `json:"pt_name"`
	VnName       string `json:"vn_name"`
	ThName       string `json:"th_name"`
	GameNum      int    `json:"game_num"`
	Name         string `json:"name"`
	Rate         string `json:"rate"`
}

type GameRebate struct {
	Uid            string `json:"uid" borm:"uid" db:"uid"`                                        // 用户ID
	BillNo         string `json:"bill_no" borm:"bill_no" db:"bill_no"`                            // 平台唯一注单流水号
	BetTime        int64  `json:"bet_time" borm:"bet_time" db:"bet_time"`                         // 投注时间
	PlatformId     string `json:"platform_id" borm:"platform_id" db:"platform_id"`                // 接口平台 如 AG MG
	Username       string `json:"username" borm:"username" db:"username"`                         // 玩家账号
	GameClass      string `json:"game_class" borm:"game_class" db:"game_class"`                   // 游戏类型
	GameCode       string `json:"game_code" borm:"game_code" db:"game_code"`                      // 第三方游戏名称编码
	ValidBetAmount string `json:"valid_bet_amount" borm:"valid_bet_amount" db:"valid_bet_amount"` // 有效投注额度
	State          int    `json:"state" borm:"state" db:"state"`                                  // 结算状态 0:下注确认(未结算) 1:已结算 2:会员取消 3:无效
	SettleTime     int64  `json:"settle_time" borm:"settle_time" db:"settle_time"`                // 结算时间
	Prefix         string `json:"prefix" borm:"prefix" db:"prefix"`                               // 前缀
}
