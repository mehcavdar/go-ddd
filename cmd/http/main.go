package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/mehcavdar/go-ddd/internal/infra/mongo"
	"github.com/mehcavdar/go-ddd/pkg/must"
	"github.com/mehcavdar/go-ddd/pkg/simulate"
	"github.com/spf13/viper"
	echoSwagger "github.com/swaggo/echo-swagger"
	"io"
	nethttp "net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	_ "github.com/mehcavdar/go-ddd/docs"
	"github.com/mehcavdar/go-ddd/internal/app/query"
	http "github.com/mehcavdar/go-ddd/internal/http"
	"github.com/mehcavdar/go-ddd/internal/infra"
	"github.com/mehcavdar/go-ddd/pkg/shutdown"
)

// @title Order Application
// @description order context
// @version 1.0
// @host localhost:8080
// @BasePath /api/v1
func main() {

	var exitCode int

	defer func() {
		os.Exit(exitCode)
	}()

	cleanup, err := run(os.Stdout)
	defer cleanup()

	if err != nil {
		fmt.Printf("%v", err)
		exitCode = 1
		return
	}
	go simulate.ReadCommandFile("./cmd/example.txt")
	shutdown.Gracefully()

}

func run(w io.Writer) (func(), error) {
	server, err := buildServer(w)
	if err != nil {
		return nil, err
	}

	go func() {
		if err := server.Start(); err != nil && err != nethttp.ErrServerClosed {
			server.Fatal(errors.New("server could not be started"))
		}
	}()

	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(server.Config().Context.Timeout)*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			server.Fatal(err)
		}
	}, nil
}

func buildServer(w io.Writer) (*http.Server, error) {
	var cfg http.Config
	readConfig(&cfg)

	store, err := mongo.NewStore(cfg.MongoDB.URL, cfg.MongoDB.Database, 20*time.Second)

	if err != nil {
		fmt.Println(err)
	}

	///ORDER---ORDER---ORDER---ORDER---ORDER---ORDER---ORDER---ORDER---ORDER---ORDER---ORDER---
	//repository := inmem.NewOrderRepository()
	eventBus := infra.NewNoBus()
	repository := mongo.NewOrderRepository(store)
	service := query.NewOrderQueryService(repository)

	commandController, err := http.NewCommandController(repository, eventBus, time.Second*time.Duration(cfg.Context.Timeout))
	if err != nil {
		return nil, err
	}

	queryController := http.NewQueryController(service)
	//---------------------------------------------------------------------------------------------------
	////PRODUCT---PRODUCT---PRODUCT---PRODUCT---PRODUCT---PRODUCT---PRODUCT---PRODUCT---PRODUCT---PRODUCT--
	repositoryProduct := mongo.NewProductRepository(store)
	serviceProduct := query.NewProductQueryService(repositoryProduct)
	commandProductController, err := http.NewProductCommandController(repositoryProduct, eventBus, time.Second*time.Duration(cfg.Context.Timeout))
	if err != nil {
		return nil, err
	}
	queryProductController := http.NewProductQueryController(serviceProduct)
	//---------------------------------------------------------------------------------------------------
	////CAMPAİGN----CAMPAİGN----CAMPAİGN----CAMPAİGN----CAMPAİGN----CAMPAİGN----CAMPAİGN----CAMPAİGN----CAMPAİGN-

	//query.NewCampaignQueryService()
	repositoryCampaign := mongo.NewCampaignRepository(store)
	serviceCampaign := query.NewCampaignQueryService(repositoryCampaign)
	commandCampaignController, err := http.NewCampaignCommandController(repositoryCampaign, eventBus, time.Second*time.Duration(cfg.Context.Timeout))
	if err != nil {
		return nil, err
	}
	queryCampaignController := http.NewCampaignQueryController(serviceCampaign)

	///------------------------------------------------------------------------------------------
	e := echo.New()
	e.Logger.SetOutput(w)

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	return http.NewServer(cfg, e, commandController, queryController, commandProductController,
		queryProductController, commandCampaignController, queryCampaignController), nil

}

func readConfig(cfg *http.Config) {

	viper.SetConfigFile(`cmd/http//config.json`)

	must.NotFailF(viper.ReadInConfig)
	must.NotFail(viper.Unmarshal(cfg))
}
