package main

import (
	"fmt"
	"log"
	"net"

	pb "github.com/rob/micro_two/api/proto/product/v1"
	"github.com/rob/micro_two/pkg/config"
	"github.com/rob/micro_two/pkg/db"
	"github.com/rob/micro_two/pkg/logger"
	"github.com/rob/micro_two/services/product/internal/handler"
	"github.com/rob/micro_two/services/product/internal/repository"
	"github.com/rob/micro_two/services/product/internal/service"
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

	// Init layers
	repo := repository.NewPostgresProductRepository(database)
	svc := service.NewProductService(repo)
	h := handler.NewProductHandler(svc)

	// Start gRPC server
	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterProductServiceServer(s, h)

	fmt.Printf("Product Service listening on %s\n", cfg.Port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
