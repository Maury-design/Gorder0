package command

import (
	"common/broker"
	"common/decorator"
	"context"
	"encoding/json"
	"github.com/pkg/errors"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc/status"
	"order/app/query"
	"order/convertor"
	domain "order/domain/order"
	"order/entity"
)

type TempCreatOrder struct {
	CustomerID string
	Items      []*entity.ItemWithQuantity
}
type CreatOrder struct {
	CustomerID string
	Items      []*entity.ItemWithQuantity
}

type CreatOrderResult struct {
	OrderID string
}

type CreatOrderHandler decorator.CommandHandler[CreatOrder, *CreatOrderResult]

type creatOrderHandler struct {
	orderRepo domain.Repository
	stockGRPC query.StockService
	channel   *amqp.Channel
}

func (c creatOrderHandler) Handle(ctx context.Context, cmd CreatOrder) (*CreatOrderResult, error) {
	q, err := c.channel.QueueDeclare(broker.EventOrderCreated, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	t := otel.Tracer("rabbitMQ")
	ctx, span := t.Start(ctx, "rabbitmq.publish")
	defer span.End()
	validItems, err := c.validate(ctx, cmd.Items)
	if err != nil {
		return nil, err
	}
	o, err := c.orderRepo.Creat(ctx, &domain.Order{CustomerID: cmd.CustomerID, Items: validItems, Status: "pending"})
	if err != nil {
		return nil, err
	}
	marshalledOrder, err := json.Marshal(o)
	if err != nil {
		return nil, err
	}
	header := broker.InjectRabbitMQHeaders(ctx)
	err = c.channel.PublishWithContext(ctx, "", q.Name, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         marshalledOrder,
		Headers:      header,
	})
	if err != nil {
		return nil, errors.Wrap(err, "[(c creatOrderHandler) Handle.PublishWithContext] failed to publish message to rabbitMQ")
	}
	return &CreatOrderResult{OrderID: o.ID}, nil
}

func (c creatOrderHandler) validate(ctx context.Context, items []*entity.ItemWithQuantity) ([]*entity.Item, error) {
	if len(items) == 0 {
		return nil, errors.New("must have at least 1 item")
	}
	items = packItems(items)
	newItems := itemsListFromOrderToEntity(items)
	rsp, err := c.stockGRPC.CheckIfItemInStock(ctx, convertor.NewItemWithQuantityConvertor().EntitiesToProtos(newItems))
	if err != nil {
		return nil, status.Convert(err).Err()
	}
	return convertor.NewItemConvertor().ProtosToEntities(rsp.Items), nil
}

func itemsListFromOrderToEntity(pre []*entity.ItemWithQuantity) []*entity.ItemWithQuantity {
	res := make([]*entity.ItemWithQuantity, 0, len(pre))
	for _, value := range pre {
		temp := &entity.ItemWithQuantity{ // 使用指针，避免值拷贝
			Quantity: value.Quantity,
			ID:       value.ID,
		}
		res = append(res, temp) // 只存指针
	}
	return res
}

func packItems(items []*entity.ItemWithQuantity) []*entity.ItemWithQuantity {
	merged := make(map[string]int32)
	for _, item := range items {
		merged[item.ID] += item.Quantity
	}
	var res []*entity.ItemWithQuantity
	for id, quantity := range merged {
		res = append(res, &entity.ItemWithQuantity{
			ID:       id,
			Quantity: quantity,
		})
	}
	return res
}

func NewCreatOrderHandler(orderRepo domain.Repository, stockGRPC query.StockService, channel *amqp.Channel, logger *logrus.Entry, metricClient decorator.MetricsClient) CreatOrderHandler {
	if orderRepo == nil {
		panic("orderRepo is nil")
	}
	if stockGRPC == nil {
		panic("nil stockGRPC")
	}
	if channel == nil {
		panic("channel is nil")
	}
	return decorator.ApplyCommandDecorators[CreatOrder, *CreatOrderResult](creatOrderHandler{orderRepo: orderRepo, channel: channel, stockGRPC: stockGRPC}, logger, metricClient)
}
