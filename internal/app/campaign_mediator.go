package app

import (
	"fmt"
	"time"

	"github.com/eyazici90/go-mediator/mediator"
	"github.com/mehcavdar/go-ddd/internal/app/behavior"
	"github.com/mehcavdar/go-ddd/internal/app/command"
	"github.com/mehcavdar/go-ddd/internal/app/event"
)

type CampaignStore interface {
	command.CampaignCreator
	//command.OrderGetter
	//command.OrderUpdater
}

func NewCampaignMediator(store CampaignStore,
	ep event.Publisher,
	timeout time.Duration) (*mediator.Mediator, error) {
	m, err := mediator.New(
		// Behaviors
		mediator.WithBehaviourFunc(behavior.Measure),
		mediator.WithBehaviourFunc(behavior.Validate),
		mediator.WithBehaviour(behavior.NewCancellator(timeout)),
		// Handlers
		mediator.WithHandler(command.CreateCampaign{}, command.NewCreateCampaignHandler(store)),

		//mediator.WithHandler(command.CancelOrder{}, command.NewCancelOrderHandler(store, store)),
		//mediator.WithHandler(command.PayOrder{}, command.NewPayOrderHandler(store, store)),
		//mediator.WithHandler(command.ShipOrder{}, command.NewShipOrderHandler(store, store, ep)),
	)
	if err != nil {
		return nil, fmt.Errorf("create mediator: %w", err)
	}
	return m, nil
}
