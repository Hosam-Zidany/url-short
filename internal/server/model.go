package server

import "time"

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Username  string `gorm:"unique;not null"`
	Email     string `gorm:"unique;not null"`
	Password  string `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Shorts struct {
	ID       uint   `gorm:"primaryKey"`
	UserID   uint   `gorm:"not null;index"`
	Code     string `gorm:"unique;not null"`
	Clicks   uint
	LongURL  string `gorm:"unique;not null"`
	ShortURL string `gorm:"unique;not null"`
}
