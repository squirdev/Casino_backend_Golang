package summary

import (
	"game/utils"
	b "github.com/levi380/contrib/borm"
	"github.com/shopspring/decimal"
	"time"
)

func GetSysOrderSummary(platformName string, start, end time.Time, node int) (ReportData, error) {

	resp := ReportData{}
	data := OrderSummary{}

	beginUnix := start.UnixMilli()
	endUnix := end.UnixMilli()

	conds := []any{
		b.Between("created_time", start.Format(time.DateTime), end.Format(time.DateTime)),
		b.Between("settle_time", beginUnix, endUnix),
		b.Eq("node", node),
		b.Eq("state", 1),
		b.Eq("platform_name", platformName),
		b.Eq("prefix", utils.Prefix),
	}

	t := b.Table(utils.OrderDoris, "tbl_game_record").Debug()
	_, err := t.Fields("SUM(bet_amount)", "SUM(valid_bet_amount)", "SUM(net_amount)", "COUNT(*)").
		Where(conds...).Select(&data)
	if err != nil {
		return resp, err
	}

	betAmount, _ := decimal.NewFromString(data.BetAmount)
	validBetAmount, _ := decimal.NewFromString(data.ValidBet)
	netAmount, _ := decimal.NewFromString(data.NetAmount)

	resp.BetAmount = betAmount
	resp.ValidBet = validBetAmount
	resp.NetAmount = netAmount
	resp.Payout = resp.BetAmount.Add(netAmount)
	resp.Count = data.Count

	return resp, nil
}
