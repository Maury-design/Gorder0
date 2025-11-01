package app

import "payment/app/command"

type Application struct {
	Commands Commands
}
type Commands struct {
	CreatePayment command.CreatePaymentHandler
}
