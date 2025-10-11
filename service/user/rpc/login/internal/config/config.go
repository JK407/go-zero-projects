package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	Mysql struct {
		Host string
		Port int
		User string
		Password string
		DBName string
	}
	UserRedis struct {
		Host string
		Password string
		DB int
	}
	WxConfig struct {
		AppId string
		AppSecret string
	}
	JwtAuth struct {
		AccessSecret string
		AccessExpire int64
	}
	System struct {
		Env string
	}
}
