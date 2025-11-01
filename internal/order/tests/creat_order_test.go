package tests

import (
	sw "common/client/order"
	_ "common/config"
	"context"
	"fmt"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"log"
	"net/http"
	"testing"
)

var (
	ctx    = context.Background()
	server = fmt.Sprintf("http://%s/api", viper.GetString("order.http-addr"))
)

func TestMain(m *testing.M) {
	before()
	m.Run()

}
func before() {
	log.Printf("server=%s", server)
}
func getResponse(t *testing.T, customerID string, body sw.PostCustomerCustomerIdOrdersJSONRequestBody) *sw.PostCustomerCustomerIdOrdersResponse {
	client, err := sw.NewClientWithResponses(server)
	if err != nil {
		t.Fatal(err)
	}

	response, err := client.PostCustomerCustomerIdOrdersWithResponse(ctx, customerID, body)
	if err != nil {
		t.Fatal(err)
	}
	return response
}
func TestCreatOrder_success(t *testing.T) {
	response := getResponse(t, "wdnmd", sw.PostCustomerCustomerIdOrdersJSONRequestBody{
		CustomerId: "wdnmd",
		Items: []sw.ItemWithQuantity{
			{
				Id:       "1",
				Quantity: 1,
			},
		},
	})
	assert.Equal(t, http.StatusOK, response.StatusCode())
	assert.Equal(t, 0, response.JSON200.Errno)
}
func TestCreatOrder_invalidParams(t *testing.T) {
	response := getResponse(t, "wdnmd", sw.PostCustomerCustomerIdOrdersJSONRequestBody{
		CustomerId: "wdnmd",
		Items:      nil,
	})
	assert.Equal(t, http.StatusOK, response.StatusCode())
	assert.Equal(t, 2, response.JSON200.Errno)
}
