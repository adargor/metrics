package main

import (
	"log"
	"net/http"

	"github.com/adargor/metrics/config"
	"github.com/adargor/metrics/internal/handler"
	"github.com/adargor/metrics/internal/repository/inmemory"
	"github.com/adargor/metrics/internal/router"
	"github.com/adargor/metrics/internal/service"
)

func main() {
	cfg := config.NewConfig()

	var repo service.MetricsRepository

	if cfg.StorageType == "inmemory" {
		repo = inmemory.NewStorage()
	}

	service := service.NewMetricService(repo)
	metricsHandler := handler.NewMetricsHandler(service)
	r := router.Init(metricsHandler)
	log.Println("Server is running on port ", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatal("Failed to start server", err)
	}
}
