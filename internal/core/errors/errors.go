package errors

import (
	"errors"
	"net/http"
)

type ErrorCode string

const (
	CodeBadRequest          ErrorCode = "BAD_REQUEST"
	CodeNotFound            ErrorCode = "NOT_FOUND"
	CodeUnauthorized        ErrorCode = "UNAUTHORIZED"
	CodeForbidden           ErrorCode = "FORBIDDEN"
	CodeUnprocessableEntity ErrorCode = "UNPROCESSABLE_ENTITY"
	CodeInternalError       ErrorCode = "INTERNAL_ERROR"
)

var (
	ErrBadRequest          = errors.New("BAD_REQUEST")
	ErrNotFound            = errors.New("NOT_FOUND")
	ErrUnauthorized        = errors.New("UNAUTHORIZED")
	ErrForbidden           = errors.New("FORBIDDEN")
	ErrInternal            = errors.New("INTERNAL_ERROR")
	ErrUnprocessableEntity = errors.New("UNPROCESSABLE_ENTITY")
)

// AppError represents an application error
type AppError struct {
	Err     error
	Message string
	Code    ErrorCode
	Status  int
	Details interface{}
}

// Error returns the error message
func (e *AppError) Error() string {
	return e.Message
}

// Unwrap returns the wrapped error
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new AppError based on a predefined ErrorCode.
// The message provided is mandatory.
// Details are optional.
func NewAppError(code ErrorCode, message string, details ...interface{}) *AppError {
	appErr := &AppError{Code: code, Message: message}
	if len(details) > 0 {
		appErr.Details = details[0]
	}

	switch code {
	case CodeBadRequest:
		appErr.Err = ErrBadRequest
		appErr.Status = http.StatusBadRequest
	case CodeNotFound:
		appErr.Err = ErrNotFound
		appErr.Status = http.StatusNotFound
	case CodeUnauthorized:
		appErr.Err = ErrUnauthorized
		appErr.Status = http.StatusUnauthorized
	case CodeForbidden:
		appErr.Err = ErrForbidden
		appErr.Status = http.StatusForbidden
	case CodeUnprocessableEntity:
		appErr.Err = ErrUnprocessableEntity
		appErr.Status = http.StatusUnprocessableEntity
	case CodeInternalError:
		appErr.Err = ErrInternal
		appErr.Status = http.StatusInternalServerError
	default:
		// Fallback for unknown codes, treat as internal error
		appErr.Err = ErrInternal
		appErr.Status = http.StatusInternalServerError
	}
	return appErr
}

// NewCustomAppError creates a new AppError with explicitly defined status, message, and optional original error.
// This is for errors that don't fit predefined codes.
func NewCustomAppError(status int, message string, originalErr error, details ...interface{}) *AppError {
	appErr := &AppError{
		Status:  status,
		Message: message,
		Err:     originalErr, // Can be nil if there's no specific underlying error
	}
	if len(details) > 0 {
		appErr.Details = details[0]
	}
	// Code field can be left empty or set to a custom string if needed for internal logging/metrics
	return appErr
}
