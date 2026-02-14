package model

import "gorm.io/gorm"

type SystemConfig struct {
	gorm.Model
	Category string
	Key      string `gorm:"uniqueIndex"`
	Value    string
}
