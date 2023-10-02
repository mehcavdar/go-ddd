package query

import (
	"github.com/mehcavdar/go-ddd/internal/domain"
)

func mapProductTo(o *domain.Products) ProductView {
	return ProductView{ProductCode: o.GetProductCode(), Status: int(o.GetStatus()), Price: uint64(o.GetPrice()),
		Stock: uint(o.GetStock()),
	}
}

func mapToProductsAll(products []*domain.Products) []ProductView {
	result := make([]ProductView, len(products))

	for i, o := range products {
		result[i] = mapProductTo(o)
	}
	return result
}
