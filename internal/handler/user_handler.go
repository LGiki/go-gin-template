package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lgiki/go-gin-template/config"
	"github.com/lgiki/go-gin-template/internal/service"
	"github.com/lgiki/go-gin-template/pkg/errcode"
	apperrors "github.com/lgiki/go-gin-template/pkg/errors"
	"github.com/lgiki/go-gin-template/pkg/pagination"
	"github.com/lgiki/go-gin-template/pkg/response"
)

type UserHandler struct {
	userService service.UserService
	appConfig   *config.AppConfig
}

func NewUserHandler(u service.UserService, cfg *config.AppConfig) *UserHandler {
	return &UserHandler{userService: u, appConfig: cfg}
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3"`
	Password string `json:"password" binding:"required,min=5"`
}

// Register godoc
// @Summary      Register a new user
// @Description  Register a new user with username and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body RegisterRequest true "Register Request"
// @Success      201  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	resp := response.AppResponse{Context: c}

	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		resp.ResponseWithError(apperrors.Wrap(err, errcode.InvalidParams, err.Error(), http.StatusBadRequest))
		return
	}

	clientIP := c.ClientIP()

	if err := h.userService.Register(c, req.Username, req.Password, clientIP); err != nil {
		resp.ResponseWithError(err)
		return
	}

	resp.Response(http.StatusCreated, errcode.Success, nil)
}

// GetUsers godoc
// @Summary      Get list of users
// @Description  Get list of users with pagination
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        page      query     int  false  "Page number"
// @Param        page_size query     int  false  "Page size"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /admin/users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	resp := response.AppResponse{Context: c}

	var paginationParams pagination.Params

	err := c.ShouldBindQuery(&paginationParams)
	if err != nil {
		resp.ResponseWithError(apperrors.Wrap(err, errcode.InvalidParams, err.Error(), http.StatusBadRequest))
		return
	}

	paginationParams.NormalizePaginationParams(h.appConfig.DefaultPageSize, h.appConfig.MaxPageSize)

	users, total, err := h.userService.GetUsers(c.Request.Context(), paginationParams.PageNum, paginationParams.PageSize)
	if err != nil {
		resp.ResponseWithError(err)
		return
	}

	resp.Response(http.StatusOK, errcode.Success, response.PaginationResponse{
		Total: total,
		Items: users,
	})
}
