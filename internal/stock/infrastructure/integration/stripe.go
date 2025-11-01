package integration

import (
	_ "common/config"
	"context"
	"github.com/spf13/viper"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/product"
)

type StripeAPI struct {
	apiKey string
	stripe *stripe.Price
}

func NewStripeAPI() *StripeAPI {
	return &StripeAPI{apiKey: viper.GetString("STRIPE_KEY")}
}

func (s *StripeAPI) GetPriceByProductID(ctx context.Context, pid string) (string, error) {
	stripe.Key = s.apiKey
	params := &stripe.ProductParams{}
	result, err := product.Get(pid, params)
	if err != nil {
		return "", err
	}
	return result.DefaultPrice.ID, err
}
