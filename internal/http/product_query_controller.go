package http

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/mehcavdar/go-ddd/internal/app/query"
)

type QueryProductService interface {
	GetProducts(ctx context.Context) *query.GetProductsDto
	GetProduct(ctx context.Context, id string) *query.GetProductDto
}

type ProductQueryController struct {
	productService QueryProductService
}

func NewProductQueryController(s QueryProductService) ProductQueryController {
	return ProductQueryController{
		productService: s,
	}
}

// GetOrder godoc
// @Summary Get orders
// @Description Get all orders
// @Tags order
// @Accept json
// @Produce json
// @Success 200 {object} query.GetOrdersDto
// @Router /orders [get]
func (o ProductQueryController) getProducts(c echo.Context) error {
	return handleR(c, http.StatusOK, func(ctx context.Context) (interface{}, error) {
		return o.productService.GetProducts(ctx), nil
	})
}

// GetOrder godoc
// @Summary Get order
// @Description Get order
// @Tags order
// @Accept json
// @Produce json
// @Success 200 {object} query.GetOrderDto
// @Param id path string true "id"
// @Router /orders/{id} [get]
func (o ProductQueryController) getProduct(c echo.Context) error {
	id := c.Param("id")

	return handleR(c, http.StatusOK, func(ctx context.Context) (interface{}, error) {
		return o.productService.GetProduct(ctx, id), nil
	})
}
