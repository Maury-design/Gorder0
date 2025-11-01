package query

import (
	"common/decorator"
	"common/handler/redis"
	"context"
	"github.com/pkg/errors"
	domain "stock/domain/stock"
	"stock/entity"
	"stock/infrastructure/integration"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

const (
	redisLockPrefix = "check_stock"
)

type CheckIfItemsInStock struct {
	Items []*entity.ItemWithQuantity
}

type CheckIfItemsInStockHandler decorator.QueryHandler[CheckIfItemsInStock, []*entity.Item]

type checkIfItemsInStockHandler struct {
	stockRepo domain.Repository
	stripeAPI *integration.StripeAPI
}

func (c checkIfItemsInStockHandler) Handle(ctx context.Context, query CheckIfItemsInStock) ([]*entity.Item, error) {
	if err := lock(ctx, getLockKey(query)); err != nil {
		return nil, errors.Wrap(err, "[(c checkIfItemsInStockHandler) Handle.lock] redis lock failed")
	}
	defer func() {
		if err := unlock(ctx, getLockKey(query)); err != nil {
			logrus.Warnf("redis unlock fail.err:=%v", err)
		}
	}()
	var res []*entity.Item
	var newItems []*entity.ItemWithQuantity
	for _, item := range query.Items {
		priceID, err := c.stripeAPI.GetPriceByProductID(ctx, item.ID)
		if err != nil || priceID == "" {
			return nil, err
		}
		res = append(res, &entity.Item{
			ID:       item.ID,
			Quantity: item.Quantity,
			PriceID:  priceID,
		})
		newItems = append(newItems, &entity.ItemWithQuantity{
			ID:       item.ID,
			Quantity: item.Quantity,
		})
	}
	if err := c.checkStock(ctx, query.Items); err != nil {
		return nil, err
	}
	return res, nil
}

func getLockKey(query CheckIfItemsInStock) string {
	var ids []string
	for _, item := range query.Items {
		ids = append(ids, item.ID)
	}
	return redisLockPrefix + strings.Join(ids, "_")
}

func unlock(ctx context.Context, key string) interface{} {
	return redis.Del(ctx, key, redis.LocalClient())
}

func lock(ctx context.Context, key string) error {
	return redis.SetNX(ctx, redis.LocalClient(), key, "1", 5*time.Minute)
}

func (c checkIfItemsInStockHandler) checkStock(ctx context.Context, query []*entity.ItemWithQuantity) error {
	var ids []string
	for _, item := range query {
		ids = append(ids, item.ID)
	}
	records, err := c.stockRepo.GetStock(ctx, ids)
	if err != nil {
		return err
	}
	idQuantityMap := make(map[string]int32)
	for _, r := range records {
		idQuantityMap[r.ID] += r.Quantity
	}
	ok := true
	var failedOn []string
	for _, item := range query {
		if item.Quantity > idQuantityMap[item.ID] {
			ok = false
			failedOn = append(failedOn, item.ID)
		}
	}
	if !ok {
		return &domain.ExceedStockError{ProductID: failedOn}
	}
	return c.stockRepo.UpdateStock(ctx, query, func(
		ctx context.Context, existing []*entity.ItemWithQuantity, query []*entity.ItemWithQuantity) ([]*entity.ItemWithQuantity, error) {
		var newItems []*entity.ItemWithQuantity
		for _, e := range existing {
			for _, q := range query {
				if e.ID == q.ID {
					newItems = append(newItems, &entity.ItemWithQuantity{
						ID:       e.ID,
						Quantity: e.Quantity - q.Quantity,
					})
				}
			}
		}
		return newItems, nil
	})
}

func NewCheckIfItemsInStockHandler(stockRepo domain.Repository, stripeAPI *integration.StripeAPI, logger *logrus.Entry, metricClient decorator.MetricsClient) CheckIfItemsInStockHandler {
	if stockRepo == nil {
		panic("stockRepo is nil")
	}
	if stripeAPI == nil {
		panic("stripeAPI is nil")
	}
	return decorator.ApplyQueryDecorators[CheckIfItemsInStock, []*entity.Item](checkIfItemsInStockHandler{stockRepo: stockRepo, stripeAPI: stripeAPI}, logger, metricClient)
}

var stub = map[string]string{
	"1": "price_1R0H07LujdV9wVKePcYUXGoH",
	"2": "price_1R1N3uLujdV9wVKewoqSWAcI",
}
