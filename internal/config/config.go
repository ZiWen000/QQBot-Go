package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	MySQL  MySQLConf
	Redis  RedisConf
	NapCat NapCatConf
	AI     AIConf
	Bot    BotConf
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

type AIConf struct {
	BaseURL        string
	APIKeyEnv      string
	Model          string
	TimeoutSeconds int
	SystemPrompt   string
}

type BotConf struct {
	DefaultReplyMode        string
	ControlTokenEnv         string
	PrivateUserAllowlist    []string
	PrivateUserBlocklist    []string
	GroupAllowlist          []string
	UserRateLimitPerMinute  int
	GroupRateLimitPerMinute int
	ContextMessageCount     int
	MaxReplyRunes           int
}
