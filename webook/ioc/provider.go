// Author: Lutong.li
package ioc

import (
	"github.com/AlexLi-Dev/webook/config"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitDB 初始化数据库
func InitDB() *gorm.DB {
	dsn := config.Config.DB.DSN
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	if dao.InitTable(db); err != nil {
		panic(err)
	}
	return db
}

// InitRedis 初始化 Redis 客户端
func InitRedis() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: config.Config.Rsc.Addr,
	})
}
