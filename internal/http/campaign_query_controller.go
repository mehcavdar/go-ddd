package http

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/mehcavdar/go-ddd/internal/app/query"
)

type QueryCampaignService interface {
	GetCampaigns(ctx context.Context) *query.GetCampaignsDto
	GetCampaign(ctx context.Context, id string) *query.GetCampaignDto
}

type CampaignQueryController struct {
	campaignService QueryCampaignService
}

func NewCampaignQueryController(s QueryCampaignService) CampaignQueryController {
	return CampaignQueryController{
		campaignService: s,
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
func (o CampaignQueryController) getCampaigns(c echo.Context) error {
	return handleR(c, http.StatusOK, func(ctx context.Context) (interface{}, error) {
		return o.campaignService.GetCampaigns(ctx), nil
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
func (o CampaignQueryController) getCampaign(c echo.Context) error {
	id := c.Param("id")

	return handleR(c, http.StatusOK, func(ctx context.Context) (interface{}, error) {
		return o.campaignService.GetCampaign(ctx, id), nil
	})
}
