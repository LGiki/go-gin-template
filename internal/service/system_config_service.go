package service

import (
	"context"

	"github.com/lgiki/go-gin-template/internal/dto"
	"github.com/lgiki/go-gin-template/internal/repository"
)

type SystemConfigService interface {
	GetByCategory(ctx context.Context, category string) ([]dto.SystemConfigResponse, error)
	GetByKey(ctx context.Context, key string) (*dto.SystemConfigResponse, error)
}

type systemConfigService struct {
	repo repository.SystemConfigRepository
}

func NewSystemConfigService(repo repository.SystemConfigRepository) SystemConfigService {
	return &systemConfigService{repo: repo}
}

func (s *systemConfigService) GetByCategory(ctx context.Context, category string) ([]dto.SystemConfigResponse, error) {
	systemConfigs, err := s.repo.GetByCategory(ctx, category)
	if err != nil {
		return nil, err
	}
	systemConfigsResponse := make([]dto.SystemConfigResponse, 0, len(systemConfigs))
	for _, systemConfig := range systemConfigs {
		systemConfigsResponse = append(systemConfigsResponse, dto.SystemConfigResponse{
			ID:       systemConfig.ID,
			Category: systemConfig.Category,
			Key:      systemConfig.Key,
			Value:    systemConfig.Value,
		})
	}
	return systemConfigsResponse, nil
}

func (s *systemConfigService) GetByKey(ctx context.Context, key string) (*dto.SystemConfigResponse, error) {
	systemConfig, err := s.repo.GetByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	return &dto.SystemConfigResponse{
		ID:       systemConfig.ID,
		Category: systemConfig.Category,
		Key:      systemConfig.Key,
		Value:    systemConfig.Value,
	}, nil
}
