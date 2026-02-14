package service

import (
	"github.com/lgiki/go-gin-template/internal/model"
	"github.com/lgiki/go-gin-template/internal/repository"
)

type LoginLogService interface {
	CreateLoginLog(userID *uint, ip, userAgent string, loginFailedReason *string) error
}

type loginLogService struct {
	repo repository.LoginLogRepository
}

func NewLoginLogService(repo repository.LoginLogRepository) LoginLogService {
	return &loginLogService{repo: repo}
}

func (l *loginLogService) CreateLoginLog(userID *uint, ip, userAgent string, loginFailedReason *string) error {
	return l.repo.Create(&model.LoginLog{
		UserID:            userID,
		IP:                ip,
		UserAgent:         userAgent,
		LoginFailedReason: loginFailedReason,
	})
}
