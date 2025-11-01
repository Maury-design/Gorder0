package query

import (
	"common/genproto/orderpb"
	"common/genproto/stockpb"
	"context"
)

type StockService interface {
	CheckIfItemInStock(ctx context.Context, items []*orderpb.ItemWithQuantity) (*stockpb.CheckIfItemsInStockResponse, error)
	GetItems(ctx context.Context, itemIDs []string) ([]*orderpb.Item, error)
}
