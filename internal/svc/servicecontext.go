package svc

import (
	"fmt"
	"os"
	"time"

	"qqbot/internal/bot"
	"qqbot/internal/config"
	"qqbot/internal/llm"
	"qqbot/internal/onebot"
	"qqbot/internal/repository"
	"qqbot/internal/service"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config             config.Config
	ControlToken       string
	DB                 *gorm.DB
	Redis              *redis.Redis
	OneBotClient       *onebot.Client
	MessageRepository  *repository.MessageRepository
	AuditRepository    *repository.AuditRepository
	HistorySyncSvc     *service.HistorySyncService
	IncomingMessageSvc *service.IncomingMessageService
	ReplyModeSvc       *service.ReplyModeService
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(mysql.Open(c.MySQL.DSN), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	fmt.Println("[ServiceContext] gorm.Open called")

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		panic(err)
	}
	fmt.Println("[ServiceContext] DB initialized")
	for _, table := range []string{"message", "bot_reply_log", "llm_call_log", "operation_audit_log"} {
		if !db.Migrator().HasTable(table) {
			panic(fmt.Sprintf("required table %s is missing; apply sql/init.sql before starting the service", table))
		}
	}
	fmt.Println("[ServiceContext] required database tables checked")

	if c.Redis.DB != 0 {
		panic("go-zero Redis client currently supports DB 0 only; set Redis.DB to 0")
	}
	redisClient := redis.MustNewRedis(redis.RedisConf{
		Host: c.Redis.Addr,
		Type: redis.NodeType,
		Pass: c.Redis.Password,
	})
	if !redisClient.Ping() {
		panic("redis ping failed")
	}
	fmt.Println("[ServiceContext] Redis initialized")

	onebotClient := onebot.NewClient(c.NapCat.BaseURL, c.NapCat.AccessToken)
	messageRepo := repository.NewMessageRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	historySyncSvc := service.NewHistorySyncService(onebotClient, messageRepo)

	defaultMode, err := bot.ParseReplyMode(c.Bot.DefaultReplyMode)
	if err != nil {
		panic(err)
	}
	modeStore := bot.NewReplyModeStore(redisClient, defaultMode)

	userRateLimit := positiveOrDefault(c.Bot.UserRateLimitPerMinute, 5)
	groupRateLimit := positiveOrDefault(c.Bot.GroupRateLimitPerMinute, 10)
	contextCount := boundedOrDefault(c.Bot.ContextMessageCount, 20, 100)
	maxReplyRunes := boundedOrDefault(c.Bot.MaxReplyRunes, 1000, 4000)

	aiTimeout := time.Duration(positiveOrDefault(c.AI.TimeoutSeconds, 30)) * time.Second
	aiClient := llm.NewOpenAIClient(
		c.AI.BaseURL,
		os.Getenv(c.AI.APIKeyEnv),
		c.AI.Model,
		aiTimeout,
	)
	promptBuilder := llm.NewPromptBuilder(c.AI.SystemPrompt)
	policy := bot.NewPolicy(
		c.Bot.PrivateUserAllowlist,
		c.Bot.PrivateUserBlocklist,
		c.Bot.GroupAllowlist,
	)
	rateLimiter := bot.NewRateLimiter(redisClient, userRateLimit, groupRateLimit)
	dispatcher := bot.NewDispatcher(
		modeStore,
		policy,
		rateLimiter,
		messageRepo,
		auditRepo,
		aiClient,
		promptBuilder,
		onebotClient,
		contextCount,
		maxReplyRunes,
	)
	incomingMessageSvc := service.NewIncomingMessageService(messageRepo, dispatcher)
	replyModeSvc := service.NewReplyModeService(modeStore, aiClient, auditRepo)

	return &ServiceContext{
		Config:             c,
		ControlToken:       os.Getenv(c.Bot.ControlTokenEnv),
		DB:                 db,
		Redis:              redisClient,
		OneBotClient:       onebotClient,
		MessageRepository:  messageRepo,
		AuditRepository:    auditRepo,
		HistorySyncSvc:     historySyncSvc,
		IncomingMessageSvc: incomingMessageSvc,
		ReplyModeSvc:       replyModeSvc,
	}
}

func positiveOrDefault(value int, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func boundedOrDefault(value int, fallback int, maximum int) int {
	value = positiveOrDefault(value, fallback)
	if value > maximum {
		return maximum
	}
	return value
}
