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

// Stats holds bot usage statistics.
type Stats struct {
	TotalUsers   int64
	ActiveUsers  int64 // status = "active"
	BlockedUsers int64 // status = "blocked"
	New24h       int64 // RegisteredAt >= now - 24h
	New7d        int64 // RegisteredAt >= now - 7d
	Active24h    int64 // LastTouch >= now - 24h
	Active7d     int64 // LastTouch >= now - 7d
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

func (r *Repository) GetStats(ctx context.Context) (*Stats, error) {
	now := time.Now()
	cutoff24h := now.Add(-24 * time.Hour)
	cutoff7d := now.Add(-7 * 24 * time.Hour)

	var s Stats
	m := func() *gorm.DB { return r.db.WithContext(ctx).Model(&domain.User{}) }

	if err := m().Count(&s.TotalUsers).Error; err != nil {
		return nil, err
	}
	if err := m().Where("status = ?", "active").Count(&s.ActiveUsers).Error; err != nil {
		return nil, err
	}
	if err := m().Where("status = ?", "blocked").Count(&s.BlockedUsers).Error; err != nil {
		return nil, err
	}
	if err := m().Where("registered_at >= ?", cutoff24h).Count(&s.New24h).Error; err != nil {
		return nil, err
	}
	if err := m().Where("registered_at >= ?", cutoff7d).Count(&s.New7d).Error; err != nil {
		return nil, err
	}
	if err := m().Where("last_touch >= ?", cutoff24h).Count(&s.Active24h).Error; err != nil {
		return nil, err
	}
	if err := m().Where("last_touch >= ?", cutoff7d).Count(&s.Active7d).Error; err != nil {
		return nil, err
	}
	return &s, nil
}
