package repository

import (
	"context"

	"github.com/lgiki/go-gin-template/internal/model"
	"github.com/lgiki/go-gin-template/internal/scopes"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	GetUsers(ctx context.Context, page, pageSize int) ([]*model.User, int64, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (u *userRepository) Create(ctx context.Context, user *model.User) error {
	return u.db.WithContext(ctx).Create(user).Error
}

func (u *userRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := u.db.
		WithContext(ctx).
		Where("username = ?", username).
		Take(&user).
		Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *userRepository) GetUsers(ctx context.Context, pageNum, pageSize int) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64

	baseQuery := u.db.
		WithContext(ctx).
		Model(&model.User{})

	err := baseQuery.
		Count(&total).
		Error
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return users, total, nil
	}

	err = baseQuery.
		Scopes(scopes.Paginate(pageNum, pageSize)).
		Find(&users).
		Error
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}
