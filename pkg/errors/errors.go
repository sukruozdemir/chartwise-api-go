package errors

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Sentinel errors for common application error types.
var (
	ErrNotFound       = errors.New("resource not found")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrBadRequest     = errors.New("bad request")
	ErrInternalServer = errors.New("internal server error")
	ErrConflict       = errors.New("resource already exists")
	ErrValidation     = errors.New("validation error")
)

// AppError represents an application error with HTTP status code and optional details.
type AppError struct {
	Err        error
	Message    string
	StatusCode int
	Details    interface{}
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err.Error()
}

// New creates a new AppError with the given HTTP status code, message, and optional details.
func New(statusCode int, msg string, details interface{}) *AppError {
	return &AppError{
		Err:        errors.New(msg),
		Message:    msg,
		StatusCode: statusCode,
		Details:    details,
	}
}

// Wrap wraps an existing error with a message and maps it to an AppError.
// If the error is already an AppError, it preserves the status code.
func Wrap(err error, msg string) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		appErr.Message = msg
		return appErr
	}
	return &AppError{
		Err:        err,
		Message:    msg,
		StatusCode: http.StatusInternalServerError,
	}
}

// NotFound creates a 404 Not Found error for the given resource.
func NotFound(resource string) *AppError {
	return &AppError{
		Err:        ErrNotFound,
		Message:    fmt.Sprintf("%s not found", resource),
		StatusCode: http.StatusNotFound,
	}
}

// BadRequest creates a 400 Bad Request error.
func BadRequest(msg string) *AppError {
	return &AppError{
		Err:        ErrBadRequest,
		Message:    msg,
		StatusCode: http.StatusBadRequest,
	}
}

// Unauthorized creates a 401 Unauthorized error.
func Unauthorized(msg string) *AppError {
	return &AppError{
		Err:        ErrUnauthorized,
		Message:    msg,
		StatusCode: http.StatusUnauthorized,
	}
}

// Forbidden creates a 403 Forbidden error.
func Forbidden(msg string) *AppError {
	return &AppError{
		Err:        ErrForbidden,
		Message:    msg,
		StatusCode: http.StatusForbidden,
	}
}

// InternalServer creates a 500 Internal Server Error.
func InternalServer(msg string) *AppError {
	return &AppError{
		Err:        ErrInternalServer,
		Message:    msg,
		StatusCode: http.StatusInternalServerError,
	}
}

// Conflict creates a 409 Conflict error.
func Conflict(msg string) *AppError {
	return &AppError{
		Err:        ErrConflict,
		Message:    msg,
		StatusCode: http.StatusConflict,
	}
}

// ValidationError creates a 400 Bad Request validation error with optional details.
func ValidationError(details interface{}) *AppError {
	return &AppError{
		Err:        ErrValidation,
		Message:    "validation failed",
		StatusCode: http.StatusBadRequest,
		Details:    details,
	}
}

// ServiceUnavailable creates a 503 Service Unavailable error.
func ServiceUnavailable(msg string) *AppError {
	return &AppError{
		Err:        errors.New("service unavailable"),
		Message:    msg,
		StatusCode: http.StatusServiceUnavailable,
	}
}

// GatewayTimeout creates a 504 Gateway Timeout error.
func GatewayTimeout(msg string) *AppError {
	return &AppError{
		Err:        errors.New("gateway timeout"),
		Message:    msg,
		StatusCode: http.StatusGatewayTimeout,
	}
}

// CCXTError maps CCXT library errors to appropriate HTTP status codes and messages.
// Returns nil if err is nil.
func CCXTError(err error) *AppError {
	if err == nil {
		return nil
	}

	msg := err.Error()
	code := http.StatusInternalServerError
	text := "exchange operation failed"

	// CCXT error pattern matching
	switch {
	case isCCXTExchangeError(msg):
		code = http.StatusBadRequest
		text = "invalid exchange"
	case isCCXTNotSupportedError(msg):
		code = http.StatusBadRequest
		text = "operation not supported by this exchange"
	case isCCXTTimeoutError(msg):
		code = http.StatusGatewayTimeout
		text = "exchange connection timeout"
	case isCCXTRateLimitError(msg):
		code = http.StatusTooManyRequests
		text = "exchange rate limit exceeded"
	case isCCXTUnavailableError(msg):
		code = http.StatusServiceUnavailable
		text = "exchange service unavailable"
	case isCCXTNetworkError(msg):
		code = http.StatusBadGateway
		text = "network error communicating with exchange"
	}

	return &AppError{
		Err:        err,
		Message:    text,
		StatusCode: code,
		Details:    msg,
	}
}

// CCXT error pattern checkers
func isCCXTExchangeError(msg string) bool {
	return containsIgnoreCase(msg, "exchange not found", "no exchange", "invalid exchange")
}

func isCCXTNotSupportedError(msg string) bool {
	return containsIgnoreCase(msg, "not supported", "not implemented")
}

func isCCXTTimeoutError(msg string) bool {
	return containsIgnoreCase(msg, "timeout", "connection refused", "connection reset")
}

func isCCXTRateLimitError(msg string) bool {
	return containsIgnoreCase(msg, "429", "rate limit", "too many requests")
}

func isCCXTUnavailableError(msg string) bool {
	return containsIgnoreCase(msg, "503", "unavailable", "service unavailable")
}

func isCCXTNetworkError(msg string) bool {
	return containsIgnoreCase(msg, "network", "i/o timeout", "connection error")
}

// containsIgnoreCase checks if s contains any of the given substrings (case-insensitive).
func containsIgnoreCase(s string, substrings ...string) bool {
	if len(s) == 0 {
		return false
	}
	lower := strings.ToLower(s)
	for _, sub := range substrings {
		if len(sub) > 0 && strings.Contains(lower, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}
