package main

import (
	"common/broker"
	"common/logging"
	"common/server"
	"common/tracing"
	"context"
	"payment/infrastructure/consumer"
	"payment/service"

	_ "common/config"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func init() {
	logging.Init()
}
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	serviceName := viper.GetString("payment.service-name")
	serverType := viper.GetString("payment.server-to-run")
	shutdown, err := tracing.InitJaegerProvider(viper.GetString("jaeger.url"), serviceName)
	if err != nil {
		logrus.Fatal(err)
	}
	defer shutdown(ctx)
	application, cleanup := service.NewApplication(ctx)
	defer cleanup()
	ch, closeConn := broker.Connect(viper.GetString("rabbitmq.user"), viper.GetString("rabbitmq.password"), viper.GetString("rabbitmq.host"), viper.GetString("rabbitmq.port"))
	paymentHandler := NewPaymentHandler(ch)
	defer func() {
		_ = closeConn()
		_ = ch.Close()
	}()
	go consumer.NewConsumer(application).Listen(ch)
	switch serverType {
	case "http":
		server.RunHTTPServer(serviceName, paymentHandler.RegisterRoutes)
	case "grpc":
		logrus.Fatal("unsupported type:grpc")
	default:
		logrus.Panic("unreachable code")
	}
}
