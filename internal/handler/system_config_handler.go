package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lgiki/go-gin-template/internal/service"
	"github.com/lgiki/go-gin-template/pkg/errcode"
	"github.com/lgiki/go-gin-template/pkg/response"
)

type SystemConfigHandler struct {
	systemConfigService service.SystemConfigService
}

func NewSystemConfigHandler(s service.SystemConfigService) *SystemConfigHandler {
	return &SystemConfigHandler{systemConfigService: s}
}

func (s *SystemConfigHandler) GetByCategory(c *gin.Context) {
	resp := response.AppResponse{Context: c}
	category := c.Param("category")
	if category == "" {
		resp.Response(http.StatusBadRequest, errcode.InvalidParams, nil)
		return
	}
	systemConfigs, err := s.systemConfigService.GetByCategory(c.Request.Context(), category)
	if err != nil {
		resp.Response(http.StatusInternalServerError, errcode.NotFound, nil)
		return
	}
	resp.Response(http.StatusOK, errcode.Success, systemConfigs)
}

func (s *SystemConfigHandler) GetByKey(c *gin.Context) {
	resp := response.AppResponse{Context: c}
	key := c.Param("key")
	if key == "" {
		resp.Response(http.StatusBadRequest, errcode.InvalidParams, nil)
		return
	}
	systemConfig, err := s.systemConfigService.GetByKey(c.Request.Context(), key)
	if err != nil {
		resp.Response(http.StatusInternalServerError, errcode.NotFound, nil)
		return
	}
	resp.Response(http.StatusOK, errcode.Success, systemConfig)
}
