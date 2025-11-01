package main

import (
	"common"
	"common/consts"
	"common/genproto/orderpb"
	"common/handler/myerrors"
	"fmt"
	"github.com/gin-gonic/gin"
	"order/app"
	"order/app/command"
	"order/app/dto"
	"order/app/query"
	"order/convertor"
)

type HTTPServer struct {
	common.BaseResponse
	app app.Application
}

func (s HTTPServer) GetCustomerCustomerIdOrdersOrderId(c *gin.Context, customerID string, orderID string) {
	var (
		resp interface {
		}
		err error
	)
	defer func() {
		s.Response(c, err, resp)
	}()
	o, err := s.app.Queries.GetCustomerOrder.Handle(c.Request.Context(), query.GetCustomerOrder{CustomerID: customerID, OrderID: orderID})
	if err != nil {
		return
	}
	resp = convertor.NewOrderConvertor().EntityToClient(o)

}

func (s HTTPServer) PostCustomerCustomerIdOrders(c *gin.Context, customerID string) {
	var (
		resp dto.CreatOrderResponse
		err  error
		req  orderpb.CreatOrderRequest
	)
	defer func() {
		s.Response(c, err, resp)
	}()
	if err = c.ShouldBind(&req); err != nil {
		err = myerrors.NewWithError(consts.ErrornoBindRequestError, err)
		return
	}
	if err = s.validate(req); err != nil {
		err = myerrors.NewWithError(consts.ErrornoRequestValidateError, err)
		return
	}
	r, err := s.app.Commands.CreatOrder.Handle(c.Request.Context(), command.CreatOrder{
		CustomerID: req.CustomerID,
		Items:      convertor.NewItemWithQuantityConvertor().ClientsToEntities(req.Items),
	})
	if err != nil {
		return
	}
	resp = dto.CreatOrderResponse{
		CustomerID:  req.CustomerID,
		OrderID:     r.OrderID,
		RedirectURL: fmt.Sprintf("http://localhost:8282/success?customerID=%s&orderID=%s", req.CustomerID, r.OrderID),
	}
}

func (s HTTPServer) validate(req orderpb.CreatOrderRequest) error {
	for _, v := range req.Items {
		if v.Quantity <= 0 {
			return fmt.Errorf("quantity must be positive,got %d from %s", v.Quantity, v.ID)
		}
	}
	return nil
}
