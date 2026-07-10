package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	MySQL  MySQLConf
	Redis  RedisConf
	NapCat NapCatConf
}

type MySQLConf struct {
	DSN string
}

type RedisConf struct {
	Addr     string
	Password string
	DB       int
}

type NapCatConf struct {
	BaseURL     string
	AccessToken string
}
