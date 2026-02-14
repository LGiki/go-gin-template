package model

import "gorm.io/gorm"

const (
	ROLE_ADMIN uint = iota
	ROLE_USER
)

type User struct {
	gorm.Model
	Username   string     `gorm:"uniqueIndex;not null"`
	Password   string     `gorm:"not null"`
	RegisterIP string     `gorm:"not null"`
	Role       uint       `gorm:"default:1"`
	Disabled   bool       `gorm:"default:FALSE"`
	LoginLogs  []LoginLog `gorm:"foreignKey:UserID"`
}
