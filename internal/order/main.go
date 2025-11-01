package main

import (
	"common"
	"common/broker"
	_ "common/config"
	"common/discovery"
	"common/genproto/orderpb"
	"common/logging"
	"common/server"
	"common/tracing"
	"context"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"log"
	"order/infrastructure/consumer"
	"order/ports"
	"order/service"
)

func init() {
	logging.Init()
}

func main() {
	serviceName := viper.GetString("order.service-name")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	shutdown, err := tracing.InitJaegerProvider(viper.GetString("jaeger.url"), serviceName)
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown(ctx)
	application, cleanup := service.NewApplication(ctx)
	defer cleanup()
	deregisterFunc, err := discovery.RegisterToConsul(ctx, serviceName)
	if err != nil {
		logrus.Fatal(err)
	}
	defer func() {
		_ = deregisterFunc()
	}()
	ch, closeConn := broker.Connect(viper.GetString("rabbitmq.user"), viper.GetString("rabbitmq.password"), viper.GetString("rabbitmq.host"), viper.GetString("rabbitmq.port"))
	defer func() {
		_ = closeConn()
		_ = ch.Close()
	}()

	go consumer.NewConsumer(application).Listen(ch)
	go server.RunGRPCServer(serviceName, func(server *grpc.Server) {
		svc := ports.NewGRPCServer(application)
		orderpb.RegisterOrderServiceServer(server, svc)
	})

	server.RunHTTPServer(serviceName, func(router *gin.Engine) {
		router.StaticFile("/success", "../../public/success.html")
		ports.RegisterHandlersWithOptions(router, HTTPServer{common.BaseResponse{}, application}, ports.GinServerOptions{
			BaseURL:      "/api",
			Middlewares:  nil,
			ErrorHandler: nil,
		})
	})

}
