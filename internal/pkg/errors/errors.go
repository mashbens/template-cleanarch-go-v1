// Package errors defines the single error type allowed to cross a layer
// boundary in this codebase. Entity/service/repository code must never leak
// raw driver errors (e.g. gorm.ErrRecordNotFound, sql.ErrNoRows) upward past
// the repository — translate them into an *AppError before returning.
package errors

import (
	"errors"
	"fmt"

	"template-cleanarch-go-v1/internal/pkg/errors/codes"
)

type AppError struct {
	Code    codes.Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s", e.Message, e.Err.Error())
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code codes.Code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// Wrap keeps the original code/message if err is already an *AppError
// (so a repository-level NotFound doesn't get flattened into INTERNAL by an
// outer layer's generic wrap), otherwise wraps it as a new AppError.
func Wrap(code codes.Code, message string, err error) *AppError {
	if err == nil {
		return New(codes.UNKNOWN, message, fmt.Errorf("wrap called with nil error"))
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return New(code, message, err)
}

// FromError normalizes any error into an *AppError so the delivery layer
// always has a Code + Message to render, even for unexpected errors.
func FromError(err error) *AppError {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return New(codes.UNKNOWN, "unexpected error", err)
}

func NewInvalidInput(message string, err error) *AppError {
	return New(codes.INVALID_INPUT, message, err)
}

func NewNotFound(message string, err error) *AppError {
	return New(codes.NOT_FOUND, message, err)
}
