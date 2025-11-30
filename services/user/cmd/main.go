package main

import (
	"fmt"
	"log"
	"net"

	pb "github.com/rob/micro_two/api/proto/user/v1"
	"github.com/rob/micro_two/pkg/config"
	"github.com/rob/micro_two/pkg/db"
	"github.com/rob/micro_two/pkg/logger"
	"github.com/rob/micro_two/services/user/internal/handler"
	"github.com/rob/micro_two/services/user/internal/repository"
	"github.com/rob/micro_two/services/user/internal/service"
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
	repo := repository.NewPostgresUserRepository(database)
	svc := service.NewUserService(repo, "secret-key") // TODO: Move secret to config
	h := handler.NewUserHandler(svc)

	// Start gRPC server
	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, h)

	fmt.Printf("User Service listening on %s\n", cfg.Port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
