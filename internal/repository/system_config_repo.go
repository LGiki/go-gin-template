package repository

import (
	"context"

	"github.com/lgiki/go-gin-template/internal/model"
	"gorm.io/gorm"
)

type SystemConfigRepository interface {
	GetSystemConfigs(ctx context.Context) ([]model.SystemConfig, error)
	GetByKey(ctx context.Context, key string) (*model.SystemConfig, error)
	GetByCategory(ctx context.Context, category string) ([]model.SystemConfig, error)
	GetByKeys(ctx context.Context, keys []string) ([]model.SystemConfig, error)

	Create(ctx context.Context, config *model.SystemConfig) error
	Update(ctx context.Context, config *model.SystemConfig) error
	Upsert(ctx context.Context, config *model.SystemConfig) error
	BatchUpsert(ctx context.Context, configs []model.SystemConfig) error

	DeleteByKey(ctx context.Context, key string) error
	DeleteByKeys(ctx context.Context, keys []string) error
}

type systemConfigRepository struct {
	db *gorm.DB
}

func NewSystemConfigRepository(db *gorm.DB) SystemConfigRepository {
	return &systemConfigRepository{db: db}
}

func (s *systemConfigRepository) GetSystemConfigs(ctx context.Context) ([]model.SystemConfig, error) {
	var systemConfigs []model.SystemConfig
	err := s.db.
		WithContext(ctx).
		Model(&model.SystemConfig{}).
		Find(&systemConfigs).
		Error
	if err != nil {
		return nil, err
	}
	return systemConfigs, nil
}

func (s *systemConfigRepository) DeleteByKey(ctx context.Context, key string) error {
	return s.db.WithContext(ctx).
		Where("key = ?", key).
		Delete(&model.SystemConfig{}).
		Error
}

func (s *systemConfigRepository) DeleteByKeys(ctx context.Context, keys []string) error {
	return s.db.WithContext(ctx).
		Where("key IN ?", keys).
		Delete(&model.SystemConfig{}).
		Error
}

func (s *systemConfigRepository) Create(ctx context.Context, config *model.SystemConfig) error {
	return s.db.WithContext(ctx).Create(config).Error
}

func (s *systemConfigRepository) GetByKeys(ctx context.Context, keys []string) ([]model.SystemConfig, error) {
	var configs []model.SystemConfig
	err := s.db.
		WithContext(ctx).
		Where("key IN ?", keys).
		Find(&configs).
		Error
	if err != nil {
		return nil, err
	}
	return configs, nil
}

func (s *systemConfigRepository) GetByKey(ctx context.Context, key string) (*model.SystemConfig, error) {
	var config model.SystemConfig
	err := s.db.
		WithContext(ctx).
		Where("key = ?", key).
		First(&config).
		Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (s *systemConfigRepository) Upsert(ctx context.Context, config *model.SystemConfig) error {
	return s.db.WithContext(ctx).
		Where(model.SystemConfig{Key: config.Key}).
		Assign(model.SystemConfig{
			Value:    config.Value,
			Category: config.Category,
		}).
		FirstOrCreate(config).
		Error
}

func (s *systemConfigRepository) BatchUpsert(ctx context.Context, configs []model.SystemConfig) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, config := range configs {
			if err := tx.
				Where(model.SystemConfig{Key: config.Key}).
				Assign(model.SystemConfig{
					Value:    config.Value,
					Category: config.Category,
				}).
				FirstOrCreate(&config).
				Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *systemConfigRepository) Update(ctx context.Context, config *model.SystemConfig) error {
	return s.db.WithContext(ctx).
		Model(&model.SystemConfig{}).
		Where("key = ?", config.Key).
		Update("value", config.Value).
		Update("category", config.Category).
		Error
}

func (s *systemConfigRepository) GetByCategory(ctx context.Context, category string) ([]model.SystemConfig, error) {
	var systemConfigs []model.SystemConfig
	err := s.db.
		WithContext(ctx).
		Model(&model.SystemConfig{}).
		Where("category = ?", category).
		Find(&systemConfigs).
		Error
	if err != nil {
		return nil, err
	}
	return systemConfigs, nil
}
