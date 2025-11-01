package ports

import (
	"common/genproto/orderpb"
	"context"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"order/app"
	"order/app/command"
	"order/app/query"
	"order/convertor"
	domain "order/domain/order"
)

type GRPCServer struct {
	orderpb.UnimplementedOrderServiceServer
	app app.Application
}

func (G GRPCServer) CreatOrder(ctx context.Context, request *orderpb.CreatOrderRequest) (*emptypb.Empty, error) {
	_, err := G.app.Commands.CreatOrder.Handle(ctx, command.CreatOrder{
		CustomerID: request.CustomerID,
		Items:      convertor.NewItemWithQuantityConvertor().ProtosToEntities(request.Items),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}

func (G GRPCServer) GetOrder(ctx context.Context, request *orderpb.GetOrderRequest) (*orderpb.Order, error) {
	o, err := G.app.Queries.GetCustomerOrder.Handle(ctx, query.GetCustomerOrder{
		CustomerID: request.CustomerID,
		OrderID:    request.OrderID,
	})
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return convertor.NewOrderConvertor().EntityToProto(o), nil
}

func (G GRPCServer) UpdateOrder(ctx context.Context, request *orderpb.Order) (_ *emptypb.Empty, err error) {
	logrus.Infof("order_grpc||request_in||request=%+v", request)
	newOrder, err := domain.NewOrder(request.ID, request.CustomerID, request.Status, request.PaymentLink, convertor.NewItemConvertor().ProtosToEntities(request.Items))
	if err != nil {
		err = status.Error(codes.Internal, err.Error())
		return nil, err
	}
	_, err = G.app.Commands.UpdateOrder.Handle(ctx, command.UpdateOrder{
		Order: newOrder,
		UpdateFn: func(ctx context.Context, order *domain.Order) (*domain.Order, error) {
			return order, nil
		},
	})

	return nil, err
}

func (G GRPCServer) mustEmbedUnimplementedOrderServiceServer() {
	//TODO implement me
	panic("implement me")
}

func NewGRPCServer(app app.Application) *GRPCServer {
	return &GRPCServer{app: app}
}
