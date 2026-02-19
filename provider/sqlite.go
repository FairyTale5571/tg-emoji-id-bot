package provider

import (
	"github.com/fairytale5571/tg-emoji-id-bot/domain"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func NewSqliteDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("emoji-bot.db"), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&domain.User{}); err != nil {
		return nil, err
	}
	return db, nil
}
