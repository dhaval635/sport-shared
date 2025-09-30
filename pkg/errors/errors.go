package errors

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

)

type ErrorCode string

const (
	// Validation errors
	ErrValidation     ErrorCode = "VALIDATION_ERROR"
	ErrInvalidInput   ErrorCode = "INVALID_INPUT"
	ErrMissingField   ErrorCode = "MISSING_FIELD"
	ErrInvalidFormat  ErrorCode = "INVALID_FORMAT"
	ErrInvalidRange   ErrorCode = "INVALID_RANGE"

	// Auth errors
	ErrUnauthorized   ErrorCode = "UNAUTHORIZED"
	ErrForbidden      ErrorCode = "FORBIDDEN"
	ErrTokenExpired   ErrorCode = "TOKEN_EXPIRED"
	ErrTokenInvalid   ErrorCode = "TOKEN_INVALID"

	// Business errors
	ErrNotFound       ErrorCode = "NOT_FOUND"
	ErrConflict       ErrorCode = "CONFLICT"
	ErrAlreadyExists  ErrorCode = "ALREADY_EXISTS"
	ErrRateLimited    ErrorCode = "RATE_LIMITED"
	ErrBusinessRule   ErrorCode = "BUSINESS_RULE_VIOLATION"

	// System errors
	ErrInternal       ErrorCode = "INTERNAL_ERROR"
	ErrUnavailable    ErrorCode = "SERVICE_UNAVAILABLE"
	ErrTimeout        ErrorCode = "TIMEOUT"
	ErrDatabase       ErrorCode = "DATABASE_ERROR"
	ErrExternal       ErrorCode = "EXTERNAL_SERVICE_ERROR"
	ErrNetwork        ErrorCode = "NETWORK_ERROR"
)

type AppError struct {
	Code       ErrorCode              `json:"code"`
	Message    string                 `json:"message"`
	Details    map[string]interface{} `json:"details,omitempty"`
	HTTPStatus int                    `json:"-"`
	Timestamp  time.Time              `json:"timestamp"`
	Retryable  bool                   `json:"retryable"`
	RetryAfter *time.Duration         `json:"retry_after,omitempty"`
	Stack      string                 `json:"-"`
	Internal   error                  `json:"-"` // Original error
}

func (e *AppError) Error() string {
	if e.Internal != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Internal)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Internal
}

func NewAppError(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		Details:    make(map[string]interface{}),
		HTTPStatus: getHTTPStatus(code),
		Timestamp:  time.Now(),
		Retryable:  isRetryable(code),
		Stack:      getStackTrace(3),
	}
}

func (e *AppError) WithDetails(details map[string]interface{}) *AppError {
	e.Details = details
	return e
}

func (e *AppError) WithDetail(key string, value interface{}) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

func (e *AppError) WithRetryAfter(duration time.Duration) *AppError {
	e.RetryAfter = &duration
	return e
}

func (e *AppError) WithInternal(err error) *AppError {
	e.Internal = err
	return e
}

// Error constructors
func NewValidationError(message string) *AppError {
	return NewAppError(ErrValidation, message)
}

func NewNotFoundError(resource string) *AppError {
	return NewAppError(ErrNotFound, fmt.Sprintf("%s not found", resource))
}

func NewUnauthorizedError(message string) *AppError {
	if message == "" {
		message = "unauthorized access"
	}
	return NewAppError(ErrUnauthorized, message)
}

func NewForbiddenError(message string) *AppError {
	if message == "" {
		message = "access forbidden"
	}
	return NewAppError(ErrForbidden, message)
}

func NewConflictError(message string) *AppError {
	return NewAppError(ErrConflict, message)
}

func NewInternalError(message string) *AppError {
	return NewAppError(ErrInternal, message)
}

func NewTimeoutError(operation string) *AppError {
	return NewAppError(ErrTimeout, fmt.Sprintf("operation timed out: %s", operation))
}

func NewDatabaseError(message string) *AppError {
	return NewAppError(ErrDatabase, message)
}

func NewRateLimitError(retryAfter time.Duration) *AppError {
	return NewAppError(ErrRateLimited, "rate limit exceeded").WithRetryAfter(retryAfter)
}

func WrapError(err error, code ErrorCode, message string) *AppError {
	appErr := NewAppError(code, message)
	appErr.Internal = err
	return appErr
}

// ErrorHandler
type ErrorHandler struct {
	logger *logrus.Logger
}

func NewErrorHandler(logger *logrus.Logger) *ErrorHandler {
	return &ErrorHandler{logger: logger}
}

func (eh *ErrorHandler) HandleError(c *gin.Context, err error) {
	appErr, ok := err.(*AppError)
	if !ok {
		appErr = WrapError(err, ErrInternal, "internal server error")
	}

	eh.logError(appErr, c)
	eh.sendResponse(c, appErr)
}

func (eh *ErrorHandler) logError(err *AppError, c *gin.Context) {
	fields := logrus.Fields{
		"error_code":  err.Code,
		"message":     err.Message,
		"http_status": err.HTTPStatus,
		"path":        c.Request.URL.Path,
		"method":      c.Request.Method,
		"ip":          c.ClientIP(),
		"retryable":   err.Retryable,
	}

	if err.Details != nil {
		fields["details"] = err.Details
	}

	if err.Internal != nil {
		fields["internal_error"] = err.Internal.Error()
	}

	if requestID, exists := c.Get("request_id"); exists {
		fields["request_id"] = requestID
	}

	level := getLogLevel(err.HTTPStatus)
	eh.logger.WithFields(fields).Log(level, "Request error")
}

func (eh *ErrorHandler) sendResponse(c *gin.Context, err *AppError) {
	response := gin.H{
		"error": gin.H{
			"code":      err.Code,
			"message":   err.Message,
			"timestamp": err.Timestamp.Format(time.RFC3339),
		},
	}

	if err.Details != nil && len(err.Details) > 0 {
		response["error"].(gin.H)["details"] = err.Details
	}

	if err.Retryable {
		response["error"].(gin.H)["retryable"] = true
		if err.RetryAfter != nil {
			response["error"].(gin.H)["retry_after"] = err.RetryAfter.Seconds()
		}
	}

	if requestID, exists := c.Get("request_id"); exists {
		response["error"].(gin.H)["request_id"] = requestID
	}

	c.JSON(err.HTTPStatus, response)
}

func (eh *ErrorHandler) RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				err := NewInternalError(fmt.Sprintf("panic recovered: %v", r))
				err.Stack = getStackTrace(3)
				eh.HandleError(c, err)
				c.Abort()
			}
		}()
		c.Next()
	}
}

// Helper functions
func getHTTPStatus(code ErrorCode) int {
	statusMap := map[ErrorCode]int{
		ErrValidation:    http.StatusBadRequest,
		ErrInvalidInput:  http.StatusBadRequest,
		ErrMissingField:  http.StatusBadRequest,
		ErrInvalidFormat: http.StatusBadRequest,
		ErrInvalidRange:  http.StatusBadRequest,
		ErrUnauthorized:  http.StatusUnauthorized,
		ErrForbidden:     http.StatusForbidden,
		ErrTokenExpired:  http.StatusUnauthorized,
		ErrTokenInvalid:  http.StatusUnauthorized,
		ErrNotFound:      http.StatusNotFound,
		ErrConflict:      http.StatusConflict,
		ErrAlreadyExists: http.StatusConflict,
		ErrRateLimited:   http.StatusTooManyRequests,
		ErrBusinessRule:  http.StatusUnprocessableEntity,
		ErrInternal:      http.StatusInternalServerError,
		ErrUnavailable:   http.StatusServiceUnavailable,
		ErrTimeout:       http.StatusRequestTimeout,
		ErrDatabase:      http.StatusInternalServerError,
		ErrExternal:      http.StatusServiceUnavailable,
		ErrNetwork:       http.StatusServiceUnavailable,
	}

	if status, ok := statusMap[code]; ok {
		return status
	}
	return http.StatusInternalServerError
}

func isRetryable(code ErrorCode) bool {
	retryable := map[ErrorCode]bool{
		ErrUnavailable: true,
		ErrTimeout:     true,
		ErrExternal:    true,
		ErrNetwork:     true,
		ErrRateLimited: true,
	}
	return retryable[code]
}

func getLogLevel(httpStatus int) logrus.Level {
	switch {
	case httpStatus >= 500:
		return logrus.ErrorLevel
	case httpStatus >= 400:
		return logrus.WarnLevel
	default:
		return logrus.InfoLevel
	}
}

func getStackTrace(skip int) string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

func IsAppError(err error) bool {
	_, ok := err.(*AppError)
	return ok
}

func GetAppError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return nil
}