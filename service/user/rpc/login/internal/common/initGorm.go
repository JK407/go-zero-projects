package common

import (
	"demo_service/user/rpc/login/internal/config"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitGorm(c config.Config) (*gorm.DB, error) {
	if c.Mysql.Host == "" || c.Mysql.Port == 0 || c.Mysql.User == "" || c.Mysql.DBName == "" {
		return nil, fmt.Errorf("invalid mysql config")
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local", 
		c.Mysql.User, c.Mysql.Password, c.Mysql.Host, c.Mysql.Port, c.Mysql.DBName)
	
	logx.Infof("Starting connecting mysql database: %s", dsn)

	var mysqlLogger logger.Interface
	if c.System.Env == "debug" {
		// 开发环境显示所有的sql
		mysqlLogger = logger.Default.LogMode(logger.Info)
	} else {
		mysqlLogger = logger.Default.LogMode(logger.Error) // 生产环境只显示错误sql
	}

	db, err := gorm.Open(mysql.Open(dsn),
		&gorm.Config{
			Logger: mysqlLogger,
		})
	if err != nil {
		logx.Error("connect mysql failed, error=" + err.Error())
		return nil, err
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(10)               // SetMaxIdleConns 用于设置连接池中空闲连接的最大数量。
	sqlDB.SetMaxOpenConns(100)              // SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetConnMaxLifetime(time.Hour * 4) // SetConnMaxLifetime 设置了连接可复用的最大时间。不能超过mysql的wait_timeout设置，否则会出现mysql has gone away错误
	//// 增加连接超时配置，避免长时间连接中断
	sqlDB.SetConnMaxIdleTime(time.Minute * 5)
	return db, nil
}
