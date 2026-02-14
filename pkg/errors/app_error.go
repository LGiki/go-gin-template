package errors

import (
	"fmt"

	"github.com/lgiki/go-gin-template/pkg/errcode"
)

type AppError struct {
	Code       int
	Msg        string
	HTTPStatus int
	Err        error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("code: %d, msg: %s, err: %v", e.Code, e.Msg, e.Err)
	}
	return fmt.Sprintf("code: %d, msg: %s", e.Code, e.Msg)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code int, msg string, httpStatus int) *AppError {
	return &AppError{
		Code:       code,
		Msg:        msg,
		HTTPStatus: httpStatus,
	}
}

func Wrap(err error, code int, msg string, httpStatus int) *AppError {
	return &AppError{
		Code:       code,
		Msg:        msg,
		HTTPStatus: httpStatus,
		Err:        err,
	}
}

func FromErrorCode(code int, httpStatus int) *AppError {
	return &AppError{
		Code:       code,
		Msg:        errcode.GetErrorMessage(code),
		HTTPStatus: httpStatus,
	}
}
