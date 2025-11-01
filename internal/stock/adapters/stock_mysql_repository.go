package adapters

import (
	"context"
	"github.com/pkg/errors"
	"stock/entity"
	"stock/infrastructure/persistent"
)

type MySQLStockRepository struct {
	db *persistent.MYSQL
}

func (m MySQLStockRepository) UpdateStock(ctx context.Context, query []*entity.ItemWithQuantity, UpdateFunc func(context.Context, []*entity.ItemWithQuantity, []*entity.ItemWithQuantity) ([]*entity.ItemWithQuantity, error)) error {

	var ids []string
	for _, item := range query {
		ids = append(ids, item.ID)
	}

	existing, err := m.GetStock(ctx, ids)
	if err != nil {
		return errors.Wrap(err, "[(m MySQLStockRepository) UpdateStock.GetStock] failed")
	}
	newItems, err := UpdateFunc(ctx, existing, query)
	if err != nil {
		return errors.Wrap(err, "[(m MySQLStockRepository) UpdateStock.updateFunc] failed")
	}
	err = m.db.BatchUpdateStockByID(ctx, newItems)
	if err != nil {
		return errors.Wrap(err, "batch update failed")
	}
	return nil
}

func NewMySQLStockRepository(db *persistent.MYSQL) *MySQLStockRepository {
	return &MySQLStockRepository{db: db}
}

func (m MySQLStockRepository) GetItems(ctx context.Context, ids []string) ([]*entity.Item, error) {
	//TODO implement me
	panic("implement me")
}

func (m MySQLStockRepository) GetStock(ctx context.Context, ids []string) ([]*entity.ItemWithQuantity, error) {
	data, err := m.db.BatchGetStockByID(ctx, ids)
	if err != nil {
		return nil, errors.Wrap(err, "[(m MySQLStockRepository) GetStock]get stock by ids failed")
	}
	var res []*entity.ItemWithQuantity
	for _, item := range data {
		res = append(res, &entity.ItemWithQuantity{
			ID:       item.ProductID,
			Quantity: item.Quantity,
		})
	}
	return res, nil
}
