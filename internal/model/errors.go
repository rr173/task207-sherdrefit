package model

import (
	"errors"
	"fmt"
)

// 领域错误哨兵值。service 层据此映射到 HTTP 状态码与业务错误码。
var (
	ErrNotFound          = errors.New("resource not found")
	ErrAlreadyExists     = errors.New("resource already exists")
	ErrConflict          = errors.New("resource version conflict")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrFrozen            = errors.New("resource is frozen and immutable")
	ErrMissingFeature    = errors.New("missing required edge feature")
	ErrMutualExclusion   = errors.New("hypotheses are mutually exclusive")
	ErrAlreadyConfirmed  = errors.New("hypothesis already confirmed")
	ErrSharedSherd       = errors.New("sherd already belongs to a confirmed group")
	ErrEmptyBatch        = errors.New("batch has no matchable sherds")
	ErrInsufficientData  = errors.New("insufficient data for computation")
)

// AppError 携带 HTTP 状态码与稳定错误码的业务错误。
type AppError struct {
	Code     int    // HTTP 状态码
	ErrCode  string // 稳定业务错误码，供客户端分支处理
	Message  string
	Err      error // 底层错误
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

// NewAppError 构造业务错误。
func NewAppError(code int, errCode, msg string, err error) *AppError {
	return &AppError{Code: code, ErrCode: errCode, Message: msg, Err: err}
}

// Wrap 把底层错误包成 AppError。
func Wrap(code int, errCode, msg string, err error) *AppError {
	return &AppError{Code: code, ErrCode: errCode, Message: msg, Err: err}
}
