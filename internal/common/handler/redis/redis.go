package redis

import (
	"common/handler/factory"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"time"
)

const (
	confName      = "redis"
	localSupplier = "local"
)

var (
	singleton = factory.NewSingleton(supplier)
)

func Init() {
	conf := viper.GetStringMap(confName)
	for supplyName := range conf {
		Client(supplyName)
	}
}
func Client(name string) *redis.Client {
	return singleton.Get(name).(*redis.Client)
}
func LocalClient() *redis.Client {
	return Client(localSupplier)
}
func supplier(key string) any {
	confKey := confName + "." + key
	type Section struct {
		IP           string        `mapstructure:"ip"`
		Port         string        `mapstructure:"port"`
		PoolSize     int           `mapstructure:"pool_size"`
		MaxConn      int           `mapstructure:"max_conn"`
		ConnTimeOut  time.Duration `mapstructure:"conn_timeout"`
		ReadTimeout  time.Duration `mapstructure:"read_timeout"`
		WriteTimeout time.Duration `mapstructure:"write_timeout"`
	}
	var c Section
	if err := viper.UnmarshalKey(confKey, &c); err != nil {
		panic(err)
	}
	return redis.NewClient(&redis.Options{
		Network:         "tcp",
		Addr:            fmt.Sprintf("%s:%s", c.IP, c.Port),
		PoolSize:        c.PoolSize,
		MaxActiveConns:  c.MaxConn,
		ConnMaxLifetime: c.ConnTimeOut * time.Millisecond,
		ReadTimeout:     c.ConnTimeOut * time.Millisecond,
		WriteTimeout:    c.ConnTimeOut * time.Millisecond,
	})
}
