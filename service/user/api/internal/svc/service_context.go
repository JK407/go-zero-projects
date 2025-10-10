package svc

import (
	"user_api/internal/config"
	"user_rpc/user"
)

type ServiceContext struct {
	Config config.Config
	UserRpc user.user
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
		UserRpc: user.NewUser(zrpc.MustNewClient(c.UserRpc)),
	}
}
