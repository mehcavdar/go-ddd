package http

import (
	"context"
	"github.com/eyazici90/go-mediator/mediator"
	"github.com/labstack/echo/v4"
	"github.com/mehcavdar/go-ddd/internal/app"
	"github.com/mehcavdar/go-ddd/internal/app/command"
	"github.com/mehcavdar/go-ddd/internal/app/event"
	"github.com/mehcavdar/go-ddd/internal/domain"
	"net/http"
	"time"
)

type CampaignCommandController struct {
	sender *mediator.Mediator
}

func NewCampaignCommandController(r app.CampaignStore,
	e event.Publisher,
	timeout time.Duration) (CampaignCommandController, error) {
	m, err := app.NewCampaignMediator(r, e, timeout)
	if err != nil {
		return CampaignCommandController{}, err
	}
	return CampaignCommandController{
		sender: m,
	}, nil
}

// CreateOrder godoc
// @Summary Create an order
// @Description Create a new order
// @Tags order
// @Accept json
// @Produce json
// @Success 201 {object} string
// @Router /orders [post]
func (o CampaignCommandController) create(c echo.Context) error {
	var campaigns domain.Campaign
	//id := c.Param("id")

	if err := c.Bind(&campaigns); err != nil {
		//return c.JSON(http.StatusBadRequest, responses.UserResponse{Status: http.StatusBadRequest, Message: "error", Data: &echo.Map{"data": err.Error()}})
	}

	return handle(c,
		http.StatusCreated,
		func(ctx context.Context) error {
			return o.sender.Send(ctx, command.CreateCampaign{Campaign: campaigns})
		})
}

// PayOrder godoc
// @Summary Pay order
// @Description Pay the order
// @Tags order
// @Accept json
// @Produce json
// @Success 202 {object} string
// @Param id path string true "id"
// @Router /orders/pay/{id} [put]
func (o CampaignCommandController) pay2(c echo.Context) error {
	id := c.Param("id")

	return handle(c, http.StatusAccepted, func(ctx context.Context) error {
		return o.sender.Send(ctx, command.PayOrder{OrderID: id})
	})
}

// CancelOrder godoc
// @Summary Cancel order
// @Description Cancel the order
// @Tags order
// @Accept json
// @Produce json
// @Success 202 {object} string
// @Param id path string true "id"
// @Router /orders/cancel/{id} [put]
func (o CampaignCommandController) cancel3(c echo.Context) error {
	id := c.Param("id")

	return handle(c, http.StatusAccepted, func(ctx context.Context) error {
		return o.sender.Send(ctx, command.CancelOrder{OrderID: id})
	})
}

// ShipOrder godoc
// @Summary Ship order
// @Description ship the order
// @Tags order
// @Accept json
// @Produce json
// @Success 202 {object} string
// @Param id path string true "id"
// @Router /orders/ship/{id} [put]
func (o CampaignCommandController) ship4(c echo.Context) error {
	id := c.Param("id")

	return handle(c, http.StatusAccepted, func(ctx context.Context) error {
		return o.sender.Send(ctx, command.ShipOrder{OrderID: id})
	})
}
