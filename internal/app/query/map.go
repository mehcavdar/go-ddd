package query

import (
	"github.com/mehcavdar/go-ddd/internal/domain"
)

func mapTo(o *domain.Order) OrderView {
	return OrderView{ID: string(o.Id), Status: int(o.Status), ProductID: string(o.ProductID),
		CustomerID: string(o.CustomerID),
		Quantity:   uint(o.Quantity)}
}

func mapToAll(orders []*domain.Order) []OrderView {
	result := make([]OrderView, len(orders))

	for i, o := range orders {
		result[i] = mapTo(o)
	}
	return result
}
