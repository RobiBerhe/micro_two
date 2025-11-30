package main

import (
	"fmt"
	"log"
	"net"

	pb "github.com/rob/micro_two/api/proto/order/v1"
	"github.com/rob/micro_two/pkg/config"
	"github.com/rob/micro_two/pkg/db"
	"github.com/rob/micro_two/pkg/logger"
	"github.com/rob/micro_two/services/order/internal/client"
	"github.com/rob/micro_two/services/order/internal/handler"
	"github.com/rob/micro_two/services/order/internal/repository"
	"github.com/rob/micro_two/services/order/internal/service"
	"google.golang.org/grpc"
)

func main() {
	// Load config
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Printf("Failed to load config: %v", err)
	}

	// Init logger
	logger.InitLogger(cfg.LogLevel)

	// Connect to DB
	database, err := db.Connect(cfg.DBUrl)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer database.Close()

	// Init clients
	userClient, err := client.NewUserClient(cfg.UserServiceUrl)
	if err != nil {
		log.Fatalf("Failed to create user client: %v", err)
	}

	productClient, err := client.NewProductClient(cfg.ProductServiceUrl)
	if err != nil {
		log.Fatalf("Failed to create product client: %v", err)
	}

	// Init layers
	repo := repository.NewPostgresOrderRepository(database)
	svc := service.NewOrderService(repo, userClient, productClient)
	h := handler.NewOrderHandler(svc)

	// Start gRPC server
	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterOrderServiceServer(s, h)

	fmt.Printf("Order Service listening on %s\n", cfg.Port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
