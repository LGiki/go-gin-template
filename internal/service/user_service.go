package service

import (
	"context"
	"errors"
	"net/http"

	"github.com/lgiki/go-gin-template/internal/dto"
	"github.com/lgiki/go-gin-template/internal/model"
	"github.com/lgiki/go-gin-template/internal/repository"
	"github.com/lgiki/go-gin-template/pkg/errcode"
	apperrors "github.com/lgiki/go-gin-template/pkg/errors"
	"github.com/lgiki/go-gin-template/pkg/utils"
	"gorm.io/gorm"
)

type UserService interface {
	Register(ctx context.Context, username, password, registerIP string) error
	Login(ctx context.Context, username, password string) (*model.User, error)
	GetUsers(ctx context.Context, page, pageSize int) ([]dto.UserDto, int64, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) Register(ctx context.Context, username, password, registerIP string) error {
	existUser, err := s.repo.GetByUsername(ctx, username)
	if err == nil && existUser.ID != 0 {
		return apperrors.FromErrorCode(errcode.UserAlreadyExists, http.StatusBadRequest)
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return err
	}

	newUser := &model.User{
		Username:   username,
		Password:   hashedPassword,
		Role:       1,
		Disabled:   false,
		RegisterIP: registerIP,
	}

	return s.repo.Create(ctx, newUser)
}

func (s *userService) Login(ctx context.Context, username, password string) (*model.User, error) {
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.FromErrorCode(errcode.UserNotFound, http.StatusNotFound)
		}
		return nil, err
	}
	if user.Disabled {
		return nil, apperrors.FromErrorCode(errcode.UserDisabled, http.StatusForbidden)
	}
	if utils.IsPasswordMatch(password, user.Password) {
		return user, nil
	}
	return nil, apperrors.FromErrorCode(errcode.UserPasswordError, http.StatusBadRequest)
}

func (s *userService) GetUsers(ctx context.Context, page, pageSize int) ([]dto.UserDto, int64, error) {
	users, total, err := s.repo.GetUsers(ctx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	userDtos := make([]dto.UserDto, 0, len(users))
	for _, user := range users {
		userDtos = append(userDtos, dto.UserDto{
			ID:         user.ID,
			Username:   user.Username,
			RegisterIP: user.RegisterIP,
			Role:       user.Role,
			Disabled:   user.Disabled,
			CreatedAt:  user.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:  user.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return userDtos, total, nil
}
