package repository

import (
	"context"
	"errors"
	"time"

	"github.com/fairytale5571/tg-emoji-id-bot/domain"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) RegisterOrUpdateUser(ctx context.Context, user domain.User) error {
	var existing domain.User
	err := r.db.WithContext(ctx).Where("id = ?", user.ID).First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user.RegisteredAt = time.Now()
			user.LastTouch = time.Now()
			return r.db.WithContext(ctx).Create(&user).Error
		}
		return err
	}
	return r.db.WithContext(ctx).Model(&existing).Updates(map[string]interface{}{
		"username":   user.Username,
		"f_name":     user.FName,
		"l_name":     user.LName,
		"status":     user.Status,
		"language":   user.Language,
		"last_touch": time.Now(),
	}).Error
}

func (r *Repository) UpdateUserStatus(ctx context.Context, userID int64, status string) error {
	return r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).Update("status", status).Error
}

func (r *Repository) UpdateLastTouch(ctx context.Context, user domain.User) error {
	return r.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", user.ID).UpdateColumn("last_touch", time.Now()).Error
}
