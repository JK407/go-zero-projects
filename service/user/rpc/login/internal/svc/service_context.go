package svc

import (
	"demo_service/user/rpc/login/internal/common"
	"demo_service/user/rpc/login/internal/config"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	Gdb    *gorm.DB
	Rdb    *redis.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local", 
		c.Mysql.User, c.Mysql.Password, c.Mysql.Host, c.Mysql.Port, c.Mysql.DBName)
	logx.Infof("Starting connecting mysql database: %s", dsn)
	GDb, dbErr := common.InitGorm(dsn)
	if dbErr != nil {
		panic("connect mysql failed, error=" + dbErr.Error())
	}
	Rdb, rdbErr := common.InitRedis(c.UserRedis.Host, c.UserRedis.Password, c.UserRedis.DB)
	if rdbErr != nil {
		panic("connect redis failed, error=" + rdbErr.Error())

	}
	return &ServiceContext{
		Config: c,
		Gdb:    GDb,
		Rdb:    Rdb,
	}
}
