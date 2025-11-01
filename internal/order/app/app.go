package app

import (
	"order/app/command"
	"order/app/query"
)

type Application struct {
	Commands Commands
	Queries  Queries
}
type Commands struct {
	CreatOrder  command.CreatOrderHandler
	UpdateOrder command.UpdateOrderHandler
}
type Queries struct {
	GetCustomerOrder query.GetCustomerOrderHandler
}
