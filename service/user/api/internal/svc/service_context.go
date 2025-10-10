package svc

import (
	"demo_service/user/api/internal/config"
	"demo_service/user/rpc/login/loginer"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config
	Login loginer.Loginer
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
		Login: loginer.NewLoginer(zrpc.MustNewClient(c.Login)),
	}
}
