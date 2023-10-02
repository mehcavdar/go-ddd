package query

import (
	"github.com/mehcavdar/go-ddd/internal/domain"
)

func mapCampaignTo(o *domain.Campaign) CampaignView {
	return CampaignView{CampaignCode: string(o.GetCampaignCode()), ProductCode: o.GetProductCode(),
		Duration: uint(o.GetDuration()), PriceManipulationLimit: uint(o.GetPriceManipulationLimit()),
		TargetSalesCount: uint(o.GetTargetSalesCount())}
}

func mapToCampiagnsAll(campaigns []*domain.Campaign) []CampaignView {
	result := make([]CampaignView, len(campaigns))

	for i, o := range campaigns {
		result[i] = mapCampaignTo(o)
	}
	return result
}
