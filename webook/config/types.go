// Author: Lutong.li
package config

type config struct {
	DB  DBConfig
	Rsc RedisConfig
}

type DBConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr string
}
