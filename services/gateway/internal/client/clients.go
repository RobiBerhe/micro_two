package client

import (
	"fmt"

	orderpb "github.com/rob/micro_two/api/proto/order/v1"
	productpb "github.com/rob/micro_two/api/proto/product/v1"
	userpb "github.com/rob/micro_two/api/proto/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Clients struct {
	User    userpb.UserServiceClient
	Product productpb.ProductServiceClient
	Order   orderpb.OrderServiceClient
}

func NewClients(userUrl, productUrl, orderUrl string) (*Clients, error) {
	userConn, err := grpc.Dial(userUrl, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial user service: %w", err)
	}

	productConn, err := grpc.Dial(productUrl, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial product service: %w", err)
	}

	orderConn, err := grpc.Dial(orderUrl, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial order service: %w", err)
	}

	return &Clients{
		User:    userpb.NewUserServiceClient(userConn),
		Product: productpb.NewProductServiceClient(productConn),
		Order:   orderpb.NewOrderServiceClient(orderConn),
	}, nil
}
