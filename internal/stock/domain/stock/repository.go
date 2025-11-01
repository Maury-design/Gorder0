package stock

import (
	"context"
	"fmt"
	"stock/entity"
	"strings"
)

type Repository interface {
	GetItems(ctx context.Context, ids []string) ([]*entity.Item, error)
	GetStock(ctx context.Context, ids []string) ([]*entity.ItemWithQuantity, error)
	UpdateStock(ctx context.Context, query []*entity.ItemWithQuantity, UpdateFunc func(context.Context, []*entity.ItemWithQuantity, []*entity.ItemWithQuantity) ([]*entity.ItemWithQuantity, error)) error
}

type NotFoundError struct {
	Missing []string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("stock item not found: %v", e.Missing)
}

type ExceedStockError struct {
	ProductID []string
}

func (e *ExceedStockError) Error() string {
	return fmt.Sprintf("not enough stock for [%s]", strings.Join(e.ProductID, ","))
}
