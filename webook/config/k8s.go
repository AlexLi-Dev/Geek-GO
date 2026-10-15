//go:build k8s

// Author: Lutong.li
package config

var Config = config{
	DB: DBConfig{
		DSN: "webook:123456@tcp(mysql.webook:13306)/test",
	},
	Rsc: RedisConfig{
		Addr: "redis.webook:16379",
	},
}
