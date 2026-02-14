package model

import "gorm.io/gorm"

type LoginLog struct {
	gorm.Model
	UserID            *uint   `gorm:"index,default:null"`
	IP                string  `gorm:"not null"`
	UserAgent         string  `gorm:"not null"`
	LoginFailedReason *string `gorm:"default:null"`
}
