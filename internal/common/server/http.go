package server

import (
	"common/middleware"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

var (
	requestCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "status"},
	)

	responseDuration = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "http_response_duration_seconds",
			Help: "Duration of HTTP requests in seconds.",
		},
		[]string{"method"},
	)
)

func init() {
	// 注册指标到 Prometheus 默认注册器
	prometheus.MustRegister(requestCount)
	prometheus.MustRegister(responseDuration)
}

func RunHTTPServer(serviceName string, wrapper func(router *gin.Engine)) {
	addr := viper.Sub(serviceName).GetString("http-addr")
	if addr == "" {
		panic("empty http address")
	}
	RunHTTPServerOnAddr(addr, wrapper)
}
func RunHTTPServerOnAddr(addr string, wrapper func(router *gin.Engine)) {
	apiRouter := gin.New()
	setMiddlewares(apiRouter)
	wrapper(apiRouter)
	apiRouter.Group("/api")
	apiRouter.GET("/ping", func(c *gin.Context) {
		method := c.Request.Method
		status := "200" // 假设这里总是返回 200 状态码
		requestCount.WithLabelValues(method, status).Inc()

		// 模拟响应时间（单位：秒）
		responseDuration.WithLabelValues(method).Set(0.123)
		c.JSON(200, "pong")
	})
	apiRouter.GET("/metrics", gin.WrapH(promhttp.Handler()))
	if err := apiRouter.Run(addr); err != nil {
		panic(err)
	}
}

func setMiddlewares(router *gin.Engine) {
	router.Use(middleware.StructuredLog(logrus.NewEntry(logrus.StandardLogger())))
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLog())
	router.Use(otelgin.Middleware("default_server"))
}
