// Author: Lutong.li
package wire

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := "webook:123456@tcp(127.0.0.1:31306)/webook?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		//DryRun: true,
	})
	if err != nil {
		panic(err)
	}
	return db
}
