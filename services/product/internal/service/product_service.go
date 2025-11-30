package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/rob/micro_two/services/product/internal/models"
	"github.com/rob/micro_two/services/product/internal/repository"
)

type ProductService interface {
	CreateProduct(ctx context.Context, name, description string, price float64, stock int32) (string, error)
	GetProduct(ctx context.Context, id string) (*models.Product, error)
	ListProducts(ctx context.Context, page, limit int32) ([]*models.Product, int32, error)
	DecreaseStock(ctx context.Context, id string, quantity int32) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) CreateProduct(ctx context.Context, name, description string, price float64, stock int32) (string, error) {
	id := uuid.New().String()
	product := &models.Product{
		ID:          id,
		Name:        name,
		Description: description,
		Price:       price,
		Stock:       stock,
	}
	if err := s.repo.Create(ctx, product); err != nil {
		return "", err
	}
	return id, nil
}

func (s *productService) GetProduct(ctx context.Context, id string) (*models.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *productService) ListProducts(ctx context.Context, page, limit int32) ([]*models.Product, int32, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit
	products, count, err := s.repo.List(ctx, int(limit), int(offset))
	if err != nil {
		return nil, 0, err
	}
	return products, int32(count), nil
}

func (s *productService) DecreaseStock(ctx context.Context, id string, quantity int32) error {
	return s.repo.UpdateStock(ctx, id, int(quantity))
}
