package summary

import (
	"game/utils"
	b "github.com/levi380/contrib/borm"
)

func ReportSummaryUpdate(data ReportSummary) error {

	update := b.V{
		"system_bet":         data.SystemBet,
		"system_valid_bet":   data.SystemValidBet,
		"system_ggr":         data.SystemGgr,
		"system_count":       data.SystemCount,
		"provider_bet":       data.ProviderBet,
		"provider_valid_bet": data.ProviderValidBet,
		"provider_ggr":       data.ProviderGgr,
		"provider_count":     data.ProviderCount,
		"dif_count":          data.DifCount,
		"dif_bet":            data.DifBet,
		"dif_valid_bet":      data.DifValidBet,
		"dif_ggr":            data.DifGgr,
		"updated_at":         data.UpdatedAt,
		"start":              data.Start,
		"end":                data.End,
	}

	t := b.Table(utils.MerchantDB, "fb_report_summary").Debug()
	_, err := t.Insert(&data, b.OnDuplicateKeyUpdate(update))
	return err
}
