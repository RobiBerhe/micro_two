package handler

import (
	"context"

	pb "github.com/rob/micro_two/api/proto/product/v1"
	"github.com/rob/micro_two/services/product/internal/models"
	"github.com/rob/micro_two/services/product/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProductHandler struct {
	pb.UnimplementedProductServiceServer
	svc service.ProductService
}

func NewProductHandler(svc service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.CreateProductResponse, error) {
	id, err := h.svc.CreateProduct(ctx, req.Name, req.Description, req.Price, req.Stock)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create product: %v", err)
	}
	return &pb.CreateProductResponse{Id: id}, nil
}

func (h *ProductHandler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	product, err := h.svc.GetProduct(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get product: %v", err)
	}
	if product == nil {
		return nil, status.Errorf(codes.NotFound, "product not found")
	}
	return &pb.GetProductResponse{Product: mapModelToProto(product)}, nil
}

func (h *ProductHandler) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	products, count, err := h.svc.ListProducts(ctx, req.Page, req.Limit)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list products: %v", err)
	}

	var pbProducts []*pb.Product
	for _, p := range products {
		pbProducts = append(pbProducts, mapModelToProto(p))
	}

	return &pb.ListProductsResponse{Products: pbProducts, TotalCount: count}, nil
}

func (h *ProductHandler) DecreaseStock(ctx context.Context, req *pb.DecreaseStockRequest) (*pb.DecreaseStockResponse, error) {
	err := h.svc.DecreaseStock(ctx, req.Id, req.Quantity)
	if err != nil {
		return &pb.DecreaseStockResponse{Success: false, Message: err.Error()}, nil
	}
	return &pb.DecreaseStockResponse{Success: true}, nil
}

func mapModelToProto(p *models.Product) *pb.Product {
	return &pb.Product{
		Id:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
	}
}
