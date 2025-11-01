package query

import (
	"common/decorator"
	"context"
	"github.com/sirupsen/logrus"
	domain "stock/domain/stock"
	"stock/entity"
)

type GetItems struct {
	ItemIDs []string
}

type GetItemsHandler decorator.QueryHandler[GetItems, []*entity.Item]

type getItemsHandler struct {
	stockRepo domain.Repository
}

func (g getItemsHandler) Handle(ctx context.Context, query GetItems) ([]*entity.Item, error) {
	items, err := g.stockRepo.GetItems(ctx, query.ItemIDs)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func NewGetItemsHandler(stockRepo domain.Repository, logger *logrus.Entry, metricClient decorator.MetricsClient) GetItemsHandler {
	if stockRepo == nil {
		panic("stockRepo is nil")
	}
	return decorator.ApplyQueryDecorators[GetItems, []*entity.Item](getItemsHandler{stockRepo: stockRepo}, logger, metricClient)
}
