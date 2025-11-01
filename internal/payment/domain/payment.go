package domain

import (
	"common/genproto/orderpb"
	"context"
)

type Order struct {
	ID          string
	CustomerID  string
	Status      string
	PaymentLink string
	Items       []*orderpb.Item
}
type Processor interface {
	CreatPaymentLink(context.Context, *orderpb.Order) (string, error)
}
