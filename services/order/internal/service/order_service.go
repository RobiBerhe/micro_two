package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/rob/micro_two/services/order/internal/client"
	"github.com/rob/micro_two/services/order/internal/models"
	"github.com/rob/micro_two/services/order/internal/repository"
)

type OrderService interface {
	CreateOrder(ctx context.Context, userID string, items []models.OrderItem) (string, error)
	GetOrder(ctx context.Context, id string) (*models.Order, error)
}

type orderService struct {
	repo          repository.OrderRepository
	userClient    *client.UserClient
	productClient *client.ProductClient
}

func NewOrderService(repo repository.OrderRepository, userClient *client.UserClient, productClient *client.ProductClient) OrderService {
	return &orderService{
		repo:          repo,
		userClient:    userClient,
		productClient: productClient,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, userID string, items []models.OrderItem) (string, error) {
	// 1. Validate User
	_, err := s.userClient.GetUser(ctx, userID)
	if err != nil {
		return "", errors.New("invalid user")
	}

	// 2. Validate Products and Calculate Total
	var totalAmount float64
	for _, item := range items {
		product, err := s.productClient.GetProduct(ctx, item.ProductID)
		if err != nil {
			return "", errors.New("invalid product: " + item.ProductID)
		}
		if product.Product.Stock < item.Quantity {
			return "", errors.New("insufficient stock for product: " + item.ProductID)
		}
		totalAmount += product.Product.Price * float64(item.Quantity)
	}

	// 3. Decrease Stock (Naive Saga - if one fails, we should rollback others, but skipping for simplicity)
	// In a real system, use DTX or Saga pattern with compensation.
	for _, item := range items {
		err := s.productClient.DecreaseStock(ctx, item.ProductID, item.Quantity)
		if err != nil {
			// TODO: Rollback previous stock decreases
			return "", errors.New("failed to decrease stock for product: " + item.ProductID)
		}
	}

	// 4. Create Order
	id := uuid.New().String()
	order := &models.Order{
		ID:          id,
		UserID:      userID,
		Items:       items,
		TotalAmount: totalAmount,
		Status:      "CREATED",
		CreatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, order); err != nil {
		return "", err
	}

	return id, nil
}

func (s *orderService) GetOrder(ctx context.Context, id string) (*models.Order, error) {
	return s.repo.GetByID(ctx, id)
}
