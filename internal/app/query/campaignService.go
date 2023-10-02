package query

import (
	"context"

	"github.com/mehcavdar/go-ddd/internal/domain"
)

type CampaignQueryStore interface {
	GetAll(context.Context) ([]*domain.Campaign, error)
	Get(ctx context.Context, id string) (*domain.Campaign, error)
}

type ServiceCampaign struct {
	store CampaignQueryStore
}

func NewCampaignQueryService(store CampaignQueryStore) *ServiceCampaign {
	return &ServiceCampaign{store}
}

func (s *ServiceCampaign) GetCampaigns(ctx context.Context) *GetCampaignsDto {
	campaings, err := s.store.GetAll(ctx)
	if err != nil {
		return nil
	}
	cViews := mapToCampiagnsAll(campaings)

	result := &GetCampaignsDto{cViews}

	return result
}

func (s *ServiceCampaign) GetCampaign(ctx context.Context, id string) *GetCampaignDto {
	cmg, err := s.store.Get(ctx, id)
	if err != nil {
		return nil
	}
	cView := mapCampaignTo(cmg)

	result := &GetCampaignDto{cView}
	return result
}
