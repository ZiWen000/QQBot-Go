package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	MySQL MySQLConf
	Redis RedisConf
}

type MySQLConf struct {
	DataSource string
}

type RedisConf struct {
	Addr     string
	Password string
	DB       int
}
