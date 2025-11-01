package command

import (
	"common/decorator"
	"common/genproto/orderpb"
	"context"
	"go.opentelemetry.io/otel"
	"payment/domain"

	"github.com/sirupsen/logrus"
)

type CreatPayment struct {
	Order *orderpb.Order
}

type CreatePaymentHandler decorator.CommandHandler[CreatPayment, string]

type creatPaymentHandler struct {
	orderGRPC OrderService
	processor domain.Processor
}

func (c creatPaymentHandler) Handle(ctx context.Context, cmd CreatPayment) (string, error) {
	//return "test-retry-lick", errors.New("test-retry-error")
	tr := otel.Tracer("payment")
	ctx, span := tr.Start(ctx, "create_payment")
	defer span.End()
	link, err := c.processor.CreatPaymentLink(ctx, cmd.Order)
	if err != nil {
		return "", err
	}
	logrus.Infof("creat payment link for order:%s success,payment link:%s", cmd.Order.ID, link)
	newOrder := &orderpb.Order{
		ID:          cmd.Order.ID,
		CustomerID:  cmd.Order.CustomerID,
		Status:      "waiting_for_payment",
		Items:       cmd.Order.Items,
		PaymentLink: link,
	}
	err = c.orderGRPC.UpdateOrder(ctx, newOrder)

	return link, nil
}

func NewCreatPaymentHandler(
	processor domain.Processor,
	orderGRPC OrderService,
	logger *logrus.Entry,
	metricClient decorator.MetricsClient,
) CreatePaymentHandler {
	return decorator.ApplyCommandDecorators[CreatPayment, string](
		creatPaymentHandler{
			orderGRPC: orderGRPC,
			processor: processor,
		},
		logger,
		metricClient,
	)
}
