package handler

import (
	"context"

	pb "github.com/rob/micro_two/api/proto/order/v1"
	"github.com/rob/micro_two/services/order/internal/models"
	"github.com/rob/micro_two/services/order/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderHandler struct {
	pb.UnimplementedOrderServiceServer
	svc service.OrderService
}

func NewOrderHandler(svc service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	var items []models.OrderItem
	for _, item := range req.Items {
		items = append(items, models.OrderItem{
			ProductID: item.ProductId,
			Quantity:  item.Quantity,
		})
	}

	id, err := h.svc.CreateOrder(ctx, req.UserId, items)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create order: %v", err)
	}
	return &pb.CreateOrderResponse{OrderId: id}, nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	order, err := h.svc.GetOrder(ctx, req.OrderId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get order: %v", err)
	}
	if order == nil {
		return nil, status.Errorf(codes.NotFound, "order not found")
	}

	var pbItems []*pb.OrderItem
	for _, item := range order.Items {
		pbItems = append(pbItems, &pb.OrderItem{
			ProductId: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		})
	}

	return &pb.GetOrderResponse{
		Order: &pb.Order{
			Id:          order.ID,
			UserId:      order.UserID,
			Items:       pbItems,
			TotalAmount: order.TotalAmount,
			Status:      order.Status,
			CreatedAt:   order.CreatedAt.String(),
		},
	}, nil
}
