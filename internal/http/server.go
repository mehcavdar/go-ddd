package http

import (
	"context"

	"github.com/labstack/echo/v4"
)

type Config struct {
	Servers Servers `json:"servers"`
	MongoDB MongoDB `json:"mongoDb"`
	Context Context `json:"context"`
}
type Servers struct {
	Port    string `json:"port"`
	Timeout int    `json:"timeout"`
}

type MongoDB struct {
	URL      string `json:"url"`
	Database string `json:"database"`
}
type Context struct {
	Timeout int `json:"timeout"`
}

type Server struct {
	cfg                     Config
	echo                    *echo.Echo
	commandController       CommandController
	queryController         OrderQueryController
	cmdProductController    ProductCommandController
	queryProductController  ProductQueryController
	cmdCamapignController   CampaignCommandController
	queryCampaignController CampaignQueryController
}

func NewServer(cfg Config,
	e *echo.Echo,
	cmdController CommandController,
	queryController OrderQueryController,
	cmdProductController ProductCommandController,
	queryProductController ProductQueryController,
	cmdCampaignController CampaignCommandController,
	queryCampaignController CampaignQueryController,

) *Server {
	server := Server{
		cfg:                     cfg,
		echo:                    e,
		commandController:       cmdController,
		queryController:         queryController,
		cmdProductController:    cmdProductController,
		queryProductController:  queryProductController,
		cmdCamapignController:   cmdCampaignController,
		queryCampaignController: queryCampaignController,
	}

	server.useHealth()
	server.useRoutes()
	server.useMiddlewares()

	return &server
}

func (s *Server) Start() error {
	port := s.cfg.Servers.Port
	return s.echo.Start(port)
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.echo.Shutdown(ctx)
}

func (s *Server) Fatal(err error) { s.echo.Logger.Fatal(err) }

func (s *Server) Config() Config { return s.cfg }
