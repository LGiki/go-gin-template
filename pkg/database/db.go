package database

import (
	"github.com/lgiki/go-gin-template/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func autoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(&model.User{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&model.LoginLog{})
	if err != nil {
		return err
	}
	err = db.AutoMigrate(&model.SystemConfig{})
	if err != nil {
		return err
	}
	return nil
}

func InitDB(dsn string, tablePrefix string, enableSqlLog bool) (*gorm.DB, error) {
	var err error
	gormConfig := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix: tablePrefix,
		},
	}
	if enableSqlLog {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	}
	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, err
	}
	err = autoMigrate(db)
	if err != nil {
		return nil, err
	}
	return db, nil
}
