package main

import (
	"common/broker"
	"common/client"
	_ "common/config"
	"common/logging"
	"common/tracing"
	"context"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"kitchen/adapters"
	"kitchen/infrastructure/consumer"
	"os"
	"os/signal"
	"syscall"
)

func init() {
	logging.Init()
}
func main() {
	serviceName := viper.GetString("kitchen.service-name")
	ctx, cancel := context.WithCancel(context.Background())
	shutdown, err := tracing.InitJaegerProvider(viper.GetString("jaeger.url"), serviceName)
	if err != nil {
		logrus.Fatal(err)
	}
	defer shutdown(ctx)
	defer cancel()
	orderClient, closeFunc, err := client.NewOrderGRPCClient(ctx)
	if err != nil {
		logrus.Fatal(err)
	}
	defer closeFunc()
	orderGRPC := adapters.NewOrderGrpc(orderClient)
	ch, closeConn := broker.Connect(viper.GetString("rabbitmq.user"), viper.GetString("rabbitmq.password"), viper.GetString("rabbitmq.host"), viper.GetString("rabbitmq.port"))
	defer closeConn()
	go consumer.NewConsumer(orderGRPC).Listen(ch)
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigs
		logrus.Infof("recieve signal,exiting...")
		os.Exit(0)
	}()
	logrus.Println("to exit,press ctrl+c")
	select {}
}
