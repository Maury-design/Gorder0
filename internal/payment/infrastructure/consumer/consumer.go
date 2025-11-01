package consumer

import (
	"common/broker"
	"common/genproto/orderpb"
	"context"
	"encoding/json"
	"go.opentelemetry.io/otel"
	"payment/app"
	"payment/app/command"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type Consumer struct {
	app app.Application
}

func NewConsumer(application app.Application) *Consumer {
	return &Consumer{
		app: application,
	}
}

func (c *Consumer) Listen(ch *amqp.Channel) {
	q, err := ch.QueueDeclare(broker.EventOrderCreated, true, false, false, false, nil)
	if err != nil {
		logrus.Fatal(err)
	}
	logrus.Info("开始监听队列")
	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		logrus.Warnf("Failed to consume: queue=%s,err=%v", q.Name, err)
	}
	var forever chan struct{}
	go func() {
		for msg := range msgs {
			c.handleMessage(ch, msg, q)
		}
	}()
	<-forever
}

func (c *Consumer) handleMessage(ch *amqp.Channel, msg amqp.Delivery, q amqp.Queue) {

	var err error
	defer func() {
		if err != nil {
			_ = msg.Nack(false, false)
		} else {
			_ = msg.Ack(false)
		}
	}()
	logrus.Infof("payment receive a message from %s,msg=%v", q.Name, msg.Body)
	ctx := broker.ExtractRabbitMQHeaders(context.Background(), msg.Headers)
	tr := otel.Tracer("rabbitmq")
	_, span := tr.Start(ctx, "rabbitmq.consume")
	defer span.End()
	o := &orderpb.Order{}
	if err := json.Unmarshal(msg.Body, o); err != nil {
		logrus.Infof("failed to unmarshall msg to order,err=%v", err)
		return
	}
	if _, err := c.app.Commands.CreatePayment.Handle(ctx, command.CreatPayment{Order: o}); err != nil {
		//TODO:retry
		logrus.Infof("failed to creat payment,err=%v", err)
		if err = broker.HandleRetry(ctx, ch, &msg); err != nil {
			logrus.Warnf("retry_error,error handleing retry,messageID=%s,err=%v", msg.MessageId, err)
		}
		return
	}
	span.AddEvent("payment.created")
	logrus.Infof("consume success")
}
