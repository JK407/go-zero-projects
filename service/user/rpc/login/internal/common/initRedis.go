package common

import (
	"context"
	"demo_service/user/rpc/login/internal/config"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

// InitRedis 初始化redis连接
func InitRedis(c config.Config) (*redis.Client, error) {
	if c.UserRedis.Host == "" {
		return nil, fmt.Errorf("redis host is empty")
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     c.UserRedis.Host,
		Password: c.UserRedis.Password,
		DB:       c.UserRedis.DB,
	})
	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		logx.Error("connect redis failed, error=" + err.Error())
		return nil, err
	}
	return rdb, nil
}
