package common

import (
	"common/handler/myerrors"
	"common/tracing"
	"encoding/json"
	"github.com/gin-gonic/gin"
)

type BaseResponse struct{}

type response struct {
	Errno   int    `json:"errno"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	TraceID string `json:"trace_id"`
}

func (base *BaseResponse) Response(c *gin.Context, err error, data interface{}) {
	if err != nil {
		base.Error(c, err)
	} else {
		base.Success(c, data)
	}
}
func (base *BaseResponse) Success(c *gin.Context, data interface{}) {
	errno, errmsg := myerrors.Output(nil)
	r := response{
		Errno:   errno,
		Message: errmsg,
		Data:    data,
		TraceID: tracing.TraceID(c.Request.Context()),
	}
	c.Set("response", r)
	c.JSON(200, r)
}

func (base *BaseResponse) Error(c *gin.Context, err error) {
	errno, errmsg := myerrors.Output(err)
	r := response{
		Errno:   errno,
		Message: errmsg,
		Data:    nil,
		TraceID: tracing.TraceID(c.Request.Context()),
	}

	resp, _ := json.Marshal(r)
	c.Set("response", resp)
	c.JSON(200, r)
}
