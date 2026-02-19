package domain

import "time"

type User struct {
	ID           int64     `gorm:"unique,primary_key"`
	Username     string    `gorm:"size:255"`
	FName        string    `gorm:"size:255"`
	LName        string    `gorm:"size:255"`
	Status       string    `gorm:"size:255"`
	Language     string    `gorm:"size:255"`
	RegisteredAt time.Time `gorm:"DEFAULT:CURRENT_TIMESTAMP"`
	LastTouch    time.Time `gorm:"DEFAULT:CURRENT_TIMESTAMP"`
}

func (User) TableName() string {
	return "users"
}
