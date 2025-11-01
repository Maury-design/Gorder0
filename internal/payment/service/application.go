package service

import (
	grpcClient "common/client"
	"common/metrics"
	"context"
	"payment/adapters"
	"payment/app"
	"payment/app/command"
	"payment/domain"
	"payment/infrastructure/processor"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewApplication(ctx context.Context) (app.Application, func()) {
	orderClient, closeOrderClient, err := grpcClient.NewOrderGRPCClient(ctx)
	if err != nil {
		panic(err)
	}
	orderGRPC := adapters.NewOrderGRPC(orderClient)
	//memoryProcessor := processor.NewInmemProcessor()
	stripeProcessor := processor.NewStripeProcessor(viper.GetString("STRIPE_KEY"))
	return newApplication(ctx, orderGRPC, stripeProcessor), func() {
		_ = closeOrderClient
	}
}

func newApplication(_ context.Context, orderGRPC command.OrderService, memoryProcessor domain.Processor) app.Application {
	logger := logrus.NewEntry(logrus.StandardLogger())
	metricsClient := metrics.TodoMetrics{}
	return app.Application{
		Commands: app.Commands{
			CreatePayment: command.NewCreatPaymentHandler(memoryProcessor, orderGRPC, logger, metricsClient),
		},
	}
}
