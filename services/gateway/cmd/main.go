package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/rob/micro_two/pkg/config"
	"github.com/rob/micro_two/pkg/logger"
	"github.com/rob/micro_two/services/gateway/internal/client"
	"github.com/rob/micro_two/services/gateway/internal/handler"
)

func main() {
	// Load config
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Printf("Failed to load config: %v", err)
	}

	// Init logger
	logger.InitLogger(cfg.LogLevel)

	// Init clients
	clients, err := client.NewClients(cfg.UserServiceUrl, cfg.ProductServiceUrl, cfg.OrderServiceUrl)
	if err != nil {
		log.Fatalf("Failed to create clients: %v", err)
	}

	// Init Gin
	r := gin.Default()
	h := handler.NewHandler(clients)
	h.RegisterRoutes(r)

	log.Printf("Gateway listening on %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
