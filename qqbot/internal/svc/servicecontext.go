package svc

import (
	"fmt"
	"time"

	"qqbot/internal/config"
	"qqbot/internal/repository"
	"qqbot/internal/service"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config            config.Config
	DB                *gorm.DB
	MessageRepository *repository.MessageRepository
	MessageService    *service.MessageService
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(mysql.Open(c.MySQL.DataSource), &gorm.Config{})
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

	messageRepo := repository.NewMessageRepository(db)
	messageService := service.NewMessageService(messageRepo)

	return &ServiceContext{
		Config:            c,
		DB:                db,
		MessageRepository: messageRepo,
		MessageService:    messageService,
	}
}
