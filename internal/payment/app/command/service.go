package command

import (
	"common/genproto/orderpb"
	"context"
)

type OrderService interface {
	UpdateOrder(ctx context.Context, order *orderpb.Order) error
}
