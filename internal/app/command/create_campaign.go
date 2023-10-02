package command

import (
	"context"
	"fmt"
	"github.com/eyazici90/go-mediator/mediator"
	"github.com/mehcavdar/go-ddd/internal/domain"
	"github.com/mehcavdar/go-ddd/pkg/aggregate"
	"time"
)

type CampaignCreator interface {
	Create(context.Context, *domain.Campaign) error
}

type CreateCampaign struct {
	Campaign domain.Campaign
}

func (CreateCampaign) Key() int { return createCommandKey }

type CreateCampaignHandler struct {
	creator CampaignCreator
}

func NewCreateCampaignHandler(creator CampaignCreator) CreateCampaignHandler {
	return CreateCampaignHandler{creator: creator}
}

func (h CreateCampaignHandler) Handle(ctx context.Context, msg mediator.Message) error {
	cmd, ok := msg.(CreateCampaign)
	if !ok {
		return ErrInvalidCommand
	}

	campaign, err := domain.NewCampaings(domain.ProductCode(cmd.Campaign.GetProductCode()),
		domain.CampaignCode(cmd.Campaign.GetCampaignCode()),
		domain.Duration(cmd.Campaign.GetDuration()),
		domain.PriceManipulationLimit(cmd.Campaign.GetPriceManipulationLimit()),
		domain.TargetSalesCount(cmd.Campaign.GetTargetSalesCount()),
		time.Now,
		domain.Submitted, aggregate.NewVersion())
	if err != nil {
		return fmt.Errorf("new order: %w", err)
	}

	return h.creator.Create(ctx, campaign)
}
