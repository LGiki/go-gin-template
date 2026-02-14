package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lgiki/go-gin-template/pkg/errcode"
	apperrors "github.com/lgiki/go-gin-template/pkg/errors"
)

type Response struct {
	Msg  string `json:"msg,omitempty"`
	Data any    `json:"data"`
	Code int    `json:"code"`
}

type PaginationResponse struct {
	Total int64 `json:"total"`
	Items any   `json:"items"`
}

type AppResponse struct {
	Context *gin.Context
}

func (a *AppResponse) Response(statusCode int, code int, data any) {
	resp := Response{
		Data: data,
		Code: code,
	}
	if code != errcode.Success {
		resp.Msg = errcode.GetErrorMessage(code)
	}
	a.Context.JSON(statusCode, resp)
}

func (a *AppResponse) ResponseWithError(err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		a.Context.JSON(appErr.HTTPStatus, Response{
			Code: appErr.Code,
			Msg:  appErr.Msg,
			Data: nil,
		})
		return
	}

	a.Context.JSON(http.StatusInternalServerError, Response{
		Data: nil,
		Code: errcode.Error,
		Msg:  err.Error(),
	})
}
