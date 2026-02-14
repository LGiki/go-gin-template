package repository

import (
	"github.com/lgiki/go-gin-template/internal/model"
	"github.com/lgiki/go-gin-template/internal/scopes"
	"gorm.io/gorm"
)

type LoginLogRepository interface {
	Create(loginLog *model.LoginLog) error
	GetLoginLogs(pageNum int, pageSize int) ([]model.LoginLog, error)
}

type loginLogRepository struct {
	db *gorm.DB
}

func NewLoginLogRepository(db *gorm.DB) LoginLogRepository {
	return &loginLogRepository{db: db}
}

func (l *loginLogRepository) Create(loginLog *model.LoginLog) error {
	return l.db.Create(loginLog).Error
}

func (l *loginLogRepository) GetLoginLogs(pageNum int, pageSize int) ([]model.LoginLog, error) {
	var loginLogs []model.LoginLog
	err := l.db.
		Model(&model.LoginLog{}).
		Scopes(scopes.Paginate(pageNum, pageSize)).
		Order("created_at desc").
		Find(&loginLogs).
		Error
	if err != nil {
		return nil, err
	}
	return loginLogs, nil
}
