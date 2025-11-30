package client

import (
	"context"
	"fmt"

	productpb "github.com/rob/micro_two/api/proto/product/v1"
	userpb "github.com/rob/micro_two/api/proto/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserClient struct {
	client userpb.UserServiceClient
}

func NewUserClient(url string) (*UserClient, error) {
	conn, err := grpc.Dial(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial user service: %w", err)
	}
	return &UserClient{client: userpb.NewUserServiceClient(conn)}, nil
}

func (c *UserClient) GetUser(ctx context.Context, id string) (*userpb.GetUserResponse, error) {
	return c.client.GetUser(ctx, &userpb.GetUserRequest{UserId: id})
}

type ProductClient struct {
	client productpb.ProductServiceClient
}

func NewProductClient(url string) (*ProductClient, error) {
	conn, err := grpc.Dial(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to dial product service: %w", err)
	}
	return &ProductClient{client: productpb.NewProductServiceClient(conn)}, nil
}

func (c *ProductClient) GetProduct(ctx context.Context, id string) (*productpb.GetProductResponse, error) {
	return c.client.GetProduct(ctx, &productpb.GetProductRequest{Id: id})
}

func (c *ProductClient) DecreaseStock(ctx context.Context, id string, quantity int32) error {
	res, err := c.client.DecreaseStock(ctx, &productpb.DecreaseStockRequest{Id: id, Quantity: quantity})
	if err != nil {
		return err
	}
	if !res.Success {
		return fmt.Errorf("failed to decrease stock: %s", res.Message)
	}
	return nil
}
