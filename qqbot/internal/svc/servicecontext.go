package svc

import (
	"fmt"
	"time"

	"qqbot/internal/config"
	"qqbot/internal/onebot"
	"qqbot/internal/repository"
	"qqbot/internal/service"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config            config.Config
	DB                *gorm.DB
	OneBotClient      *onebot.Client
	MessageRepository *repository.MessageRepository
	HistorySyncSvc    *service.HistorySyncService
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

	onebotClient := onebot.NewClient(c.NapCat.BaseURL, c.NapCat.AccessToken)
	messageRepo := repository.NewMessageRepository(db)
	historySyncSvc := service.NewHistorySyncService(onebotClient, messageRepo)

	return &ServiceContext{
		Config:            c,
		DB:                db,
		OneBotClient:      onebotClient,
		MessageRepository: messageRepo,
		HistorySyncSvc:    historySyncSvc,
	}
}
