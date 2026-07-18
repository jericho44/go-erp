package errors

import (
	"fmt"
	"net/http"
)

// ErrorCode type for standardized error codes
type ErrorCode string

const (
	ErrCodeSystem        ErrorCode = "SYSTEM_001"
	ErrCodeValidation    ErrorCode = "VALIDATION_001"
	ErrCodeDatabase      ErrorCode = "DATABASE_001"
	ErrCodeAuth          ErrorCode = "AUTH_001"
	ErrCodeForbidden     ErrorCode = "AUTH_002"
	ErrCodeNotFound      ErrorCode = "RESOURCE_001"
	ErrCodeBusinessLimit ErrorCode = "BUSINESS_001"
)

// AppError represents a standard error inside the enterprise application
type AppError struct {
	HTTPStatus int                    `json:"-"`
	Code       ErrorCode              `json:"code"`
	Message    string                 `json:"message"`
	Details    map[string]interface{} `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s (HTTP %d)", e.Code, e.Message, e.HTTPStatus)
}

// NewAppError creates a generic AppError
func NewAppError(status int, code ErrorCode, message string, details map[string]interface{}) *AppError {
	return &AppError{
		HTTPStatus: status,
		Code:       code,
		Message:    message,
		Details:    details,
	}
}

// NewInternalError creates a 500 Internal Server Error
func NewInternalError(message string, err error) *AppError {
	details := map[string]interface{}{}
	if err != nil {
		details["error"] = err.Error()
	}
	return &AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       ErrCodeSystem,
		Message:    message,
		Details:    details,
	}
}

// NewValidationError creates a 422 Unprocessable Entity Validation Error
func NewValidationError(message string, details map[string]interface{}) *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnprocessableEntity,
		Code:       ErrCodeValidation,
		Message:    message,
		Details:    details,
	}
}

// NewDatabaseError creates a 500 Database Error
func NewDatabaseError(message string, err error) *AppError {
	details := map[string]interface{}{}
	if err != nil {
		details["error"] = err.Error()
	}
	return &AppError{
		HTTPStatus: http.StatusInternalServerError,
		Code:       ErrCodeDatabase,
		Message:    message,
		Details:    details,
	}
}

// NewUnauthorizedError creates a 401 Unauthorized Error
func NewUnauthorizedError(message string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnauthorized,
		Code:       ErrCodeAuth,
		Message:    message,
	}
}

// NewForbiddenError creates a 403 Forbidden Error
func NewForbiddenError(message string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusForbidden,
		Code:       ErrCodeForbidden,
		Message:    message,
	}
}

// NewNotFoundError creates a 404 Not Found Error
func NewNotFoundError(message string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusNotFound,
		Code:       ErrCodeNotFound,
		Message:    message,
	}
}

// NewBusinessError creates a 400 Bad Request Business Domain Error
func NewBusinessError(message string, code ErrorCode) *AppError {
	return &AppError{
		HTTPStatus: http.StatusBadRequest,
		Code:       code,
		Message:    message,
	}
}
