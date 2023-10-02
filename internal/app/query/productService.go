package query

import (
	"context"

	"github.com/mehcavdar/go-ddd/internal/domain"
)

type ProductQueryStore interface {
	GetAll(context.Context) ([]*domain.Products, error)
	Get(ctx context.Context, id string) (*domain.Products, error)
}

type ServiceProduct struct {
	store ProductQueryStore
}

func NewProductQueryService(store ProductQueryStore) *ServiceProduct {
	return &ServiceProduct{store}
}

func (s *ServiceProduct) GetProducts(ctx context.Context) *GetProductsDto {
	products, err := s.store.GetAll(ctx)
	if err != nil {
		return nil
	}
	oViews := mapToProductsAll(products)

	result := &GetProductsDto{oViews}

	return result
}

func (s *ServiceProduct) GetProduct(ctx context.Context, id string) *GetProductDto {
	prd, err := s.store.Get(ctx, id)
	if err != nil {
		return nil
	}
	pView := mapProductTo(prd)

	result := &GetProductDto{pView}
	return result
}
