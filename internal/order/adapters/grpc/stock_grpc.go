package grpc

import (
	"common/genproto/orderpb"
	"common/genproto/stockpb"
	"context"

	"github.com/sirupsen/logrus"
)

type StockGRPC struct {
	client stockpb.StockServiceClient
}

func NewStockGRPC(client stockpb.StockServiceClient) *StockGRPC {
	return &StockGRPC{client: client}
}
func (s StockGRPC) CheckIfItemInStock(ctx context.Context, items []*orderpb.ItemWithQuantity) (*stockpb.CheckIfItemsInStockResponse, error) {
	rsp, err := s.client.CheckIfItemsInStock(ctx, &stockpb.CheckIfItemInStockRequest{Items: items})
	logrus.Info("Stock_grpc response", rsp)
	return rsp, err
}

func (s StockGRPC) GetItems(ctx context.Context, itemIDs []string) ([]*orderpb.Item, error) {
	rsp, err := s.client.GetItems(ctx, &stockpb.GetItemsRequest{ItemIDs: itemIDs})
	if err != nil {
		return nil, err
	}
	return rsp.Items, nil
}
