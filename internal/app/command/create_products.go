package command

import (
	"context"
	"fmt"
	"github.com/eyazici90/go-mediator/mediator"
	"github.com/mehcavdar/go-ddd/internal/domain"
	"github.com/mehcavdar/go-ddd/pkg/aggregate"
	"time"
)

type ProductCreator interface {
	Create(context.Context, *domain.Products) error
}

type CreateProduct struct {
	Products domain.Products
}

func (CreateProduct) Key() int { return createCommandKey }

type CreateProductHandler struct {
	creator ProductCreator
}

func NewCreateProductHandler(creator ProductCreator) CreateProductHandler {
	return CreateProductHandler{creator: creator}
}

func (h CreateProductHandler) Handle(ctx context.Context, msg mediator.Message) error {
	cmd, ok := msg.(CreateProduct)
	if !ok {
		return ErrInvalidCommand
	}
	product, err := domain.NewProducts(domain.ProductCode(cmd.Products.GetProductCode()),
		domain.Price(cmd.Products.GetPrice()),
		domain.Stock(cmd.Products.GetStock()),
		time.Now,
		domain.Submitted, aggregate.NewVersion())

	if err != nil {
		return fmt.Errorf("new order: %w", err)
	}

	return h.creator.Create(ctx, product)
}
