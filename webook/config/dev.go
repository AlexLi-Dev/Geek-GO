//go:build !k8s

// Author: Lutong.li
package config

var Config = config{
	DB: DBConfig{
		DSN: "webook:123456@tcp(127.0.0.1:31306)/webook?charset=utf8mb4&parseTime=True&loc=Local",
	},
	Rsc: RedisConfig{
		//Addr: "127.0.0.1:31679",
		Addr: "127.0.0.1:16379",
	},
	SMSConfig: SMSemailConfig{
		FromEmail: "2119084416@qq.com",
		AuthCode:  "wfegtvaccjykciig",
	},
}
