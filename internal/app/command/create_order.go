package command

import (
	"context"
	"fmt"
	"github.com/eyazici90/go-mediator/mediator"
	"github.com/mehcavdar/go-ddd/internal/domain"
	"github.com/mehcavdar/go-ddd/pkg/aggregate"
	"time"
)

type OrderCreator interface {
	Create(context.Context, *domain.Order) error
}

type CreateOrder struct {
	Orders domain.Order
}

func (CreateOrder) Key() int { return createCommandKey }

type CreateOrderHandler struct {
	creator OrderCreator
}

func NewCreateOrderHandler(creator OrderCreator) CreateOrderHandler {
	return CreateOrderHandler{creator: creator}
}

func (h CreateOrderHandler) Handle(ctx context.Context, msg mediator.Message) error {
	cmd, ok := msg.(CreateOrder)
	if !ok {
		return ErrInvalidCommand
	}

	order, err := domain.NewOrder(domain.OrderID(cmd.Orders.Id), domain.NewCustomerID(),
		domain.ProductID(cmd.Orders.ProductID),
		domain.Quantity(cmd.Orders.Quantity),
		time.Now,
		domain.Submitted,
		aggregate.NewVersion())
	if err != nil {
		return fmt.Errorf("new order: %w", err)
	}

	return h.creator.Create(ctx, order)
}
