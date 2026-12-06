// Author: Lutong.li
package startup

import (
	"github.com/AlexLi-Dev/webook/config"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitDB 初始化数据库
func InitDB() *gorm.DB {
	//dsn := config.Config.DB.DSN
	//dsntest := viper.GetString("db.mysql.dsn")
	//println("dsn:", dsntest)

	/*另一种写法*/
	type Config struct {
		DSN string `yaml:"dsn"`
	}
	var cfg Config = Config{
		DSN: "webook:123456@tcp(127.0.0.1:13306)/webook?charset=utf8mb4&parseTime=True&loc=Local",
	}
	err := viper.UnmarshalKey("db.mysql", &cfg)
	if err != nil {
		panic(err)
	}
	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{})
	//db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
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
