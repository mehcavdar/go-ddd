package http

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

const (
	orderBaseURL    string = "/orders"
	productBaseURL  string = "/products"
	version         string = "v1"
	campaignBaseUrl string = "/campaigns"
)

func (s *Server) useRoutes() {
	v1 := s.echo.Group("/api/" + version)

	v1.GET(orderBaseURL, s.queryController.getOrders)
	v1.GET(orderBaseURL+"/:id", s.queryController.getOrder)

	v1.POST(orderBaseURL, s.commandController.create)

	v1.PUT(orderBaseURL+"/pay"+"/:id", s.commandController.pay)
	v1.PUT(orderBaseURL+"/ship"+"/:id", s.commandController.ship)
	v1.PUT(orderBaseURL+"/cancel"+"/:id", s.commandController.cancel)

	v1.GET(productBaseURL, s.queryProductController.getProducts)
	v1.GET(productBaseURL+"/:id", s.queryProductController.getProduct)

	v1.POST(productBaseURL, s.cmdProductController.create)

	v1.GET(campaignBaseUrl, s.queryCampaignController.getCampaigns)
	v1.GET(campaignBaseUrl+"/:id", s.queryCampaignController.getCampaign)

	v1.POST(campaignBaseUrl, s.cmdCamapignController.create)

}

func (s *Server) useHealth() {
	s.echo.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "Healthy")
	})
}
