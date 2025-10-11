package svc

import (
	"demo_service/user/rpc/login/internal/common"
	"demo_service/user/rpc/login/internal/config"
	"demo_service/user/rpc/login/internal/models"


	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	Gdb    *gorm.DB
	Rdb    *redis.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	GDb, dbErr := common.InitGorm(c)
	if dbErr != nil {
		panic("connect mysql failed, error=" + dbErr.Error())
	}
	Rdb, rdbErr := common.InitRedis(c)
	if rdbErr != nil {
		panic("connect redis failed, error=" + rdbErr.Error())

	}
	models.Migrate(GDb)
	return &ServiceContext{
		Config: c,
		Gdb:    GDb,
		Rdb:    Rdb,
	}
}
