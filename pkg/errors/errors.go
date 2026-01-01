package errors

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Common application errors
var (
	ErrNotFound       = errors.New("resource not found")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrBadRequest     = errors.New("bad request")
	ErrInternalServer = errors.New("internal server error")
	ErrConflict       = errors.New("resource already exists")
	ErrValidation     = errors.New("validation error")
)

// AppError represents an application error with HTTP status code
type AppError struct {
	Err        error
	Message    string
	StatusCode int
	Details    interface{}
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err.Error()
}

// New creates a new AppError
func New(statusCode int, message string, details interface{}) *AppError {
	return &AppError{
		Err:        errors.New(message),
		Message:    message,
		StatusCode: statusCode,
		Details:    details,
	}
}

// Wrap wraps an existing error with additional context
func Wrap(err error, message string) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		appErr.Message = message
		return appErr
	}
	return &AppError{
		Err:        err,
		Message:    message,
		StatusCode: http.StatusInternalServerError,
	}
}

// NotFound creates a not found error
func NotFound(resource string) *AppError {
	return &AppError{
		Err:        ErrNotFound,
		Message:    fmt.Sprintf("%s not found", resource),
		StatusCode: http.StatusNotFound,
	}
}

// BadRequest creates a bad request error
func BadRequest(message string) *AppError {
	return &AppError{
		Err:        ErrBadRequest,
		Message:    message,
		StatusCode: http.StatusBadRequest,
	}
}

// Unauthorized creates an unauthorized error
func Unauthorized(message string) *AppError {
	return &AppError{
		Err:        ErrUnauthorized,
		Message:    message,
		StatusCode: http.StatusUnauthorized,
	}
}

// Forbidden creates a forbidden error
func Forbidden(message string) *AppError {
	return &AppError{
		Err:        ErrForbidden,
		Message:    message,
		StatusCode: http.StatusForbidden,
	}
}

// InternalServer creates an internal server error
func InternalServer(message string) *AppError {
	return &AppError{
		Err:        ErrInternalServer,
		Message:    message,
		StatusCode: http.StatusInternalServerError,
	}
}

// Conflict creates a conflict error
func Conflict(message string) *AppError {
	return &AppError{
		Err:        ErrConflict,
		Message:    message,
		StatusCode: http.StatusConflict,
	}
}

// ValidationError creates a validation error
func ValidationError(details interface{}) *AppError {
	return &AppError{
		Err:        ErrValidation,
		Message:    "Validation failed",
		StatusCode: http.StatusBadRequest,
		Details:    details,
	}
}

// CCXTError creates an error specific to CCXT operations
// Maps common CCXT errors to appropriate HTTP status codes
func CCXTError(err error) *AppError {
	if err == nil {
		return nil
	}

	errMsg := err.Error()
	statusCode := http.StatusInternalServerError
	message := "CCXT operation failed"

	// Map common CCXT error patterns to HTTP status codes
	switch {
	case contains(errMsg, "exchange not found") || contains(errMsg, "no exchange"):
		statusCode = http.StatusBadRequest
		message = "Invalid exchange ID provided"
	case contains(errMsg, "not supported") || contains(errMsg, "not implemented"):
		statusCode = http.StatusBadRequest
		message = "Operation not supported by this exchange"
	case contains(errMsg, "timeout") || contains(errMsg, "connection refused"):
		statusCode = http.StatusGatewayTimeout
		message = "Exchange connection timeout"
	case contains(errMsg, "429") || contains(errMsg, "rate limit"):
		statusCode = http.StatusTooManyRequests
		message = "Rate limit exceeded by exchange"
	case contains(errMsg, "503") || contains(errMsg, "unavailable"):
		statusCode = http.StatusServiceUnavailable
		message = "Exchange service temporarily unavailable"
	case contains(errMsg, "network") || contains(errMsg, "i/o timeout"):
		statusCode = http.StatusBadGateway
		message = "Network error communicating with exchange"
	}

	return &AppError{
		Err:        err,
		Message:    message,
		StatusCode: statusCode,
		Details:    errMsg,
	}
}

// ServiceUnavailable creates a service unavailable error
func ServiceUnavailable(message string) *AppError {
	return &AppError{
		Err:        errors.New("service unavailable"),
		Message:    message,
		StatusCode: http.StatusServiceUnavailable,
	}
}

// GatewayTimeout creates a gateway timeout error
func GatewayTimeout(message string) *AppError {
	return &AppError{
		Err:        errors.New("gateway timeout"),
		Message:    message,
		StatusCode: http.StatusGatewayTimeout,
	}
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	if len(s) == 0 || len(substr) == 0 {
		return false
	}
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
