package response

import (
	"fmt"
	"math"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

const (
	StatusSuccess = "success"
	StatusError   = "error"
	StatusFail    = "fail" // for 5xx
)

// BaseResponse is the standard API response envelope
type BaseResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"` // for pagination, links, etc.
}

// ErrorResponse follows RFC 7807 (Problem Details for HTTP APIs)
type ErrorResponse struct {
	Status  string      `json:"status"`
	Type    string      `json:"type,omitempty"`     // URI identifying the problem type
	Title   string      `json:"title,omitempty"`    // short summary
	Detail  string      `json:"detail"`             // human-readable explanation
	Code    int         `json:"code"`               // HTTP status code
	Errors  interface{} `json:"errors,omitempty"`   // validation or domain errors
	TraceID string      `json:"trace_id,omitempty"` // for distributed tracing (optional)
}

// Pagination holds metadata for paginated responses
type Pagination struct {
	TotalItems   int64 `json:"total_items"`
	TotalPages   int   `json:"total_pages"`
	CurrentPage  int   `json:"current_page"`
	PageSize     int   `json:"page_size"`
	HasNext      bool  `json:"has_next"`
	HasPrev      bool  `json:"has_prev"`
	NextPage     *int  `json:"next_page,omitempty"`
	PreviousPage *int  `json:"previous_page,omitempty"`
}

// --- CORE RESPONSE FUNCTIONS ---

// Success sends a successful response
func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, BaseResponse{
		Status:  StatusSuccess,
		Message: message,
		Data:    data,
	})
}

// SuccessWithMeta sends success with metadata (e.g., pagination)
func SuccessWithMeta(c *gin.Context, statusCode int, message string, data, meta interface{}) {
	c.JSON(statusCode, BaseResponse{
		Status:  StatusSuccess,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

// Error sends a generic error response
func Error(c *gin.Context, statusCode int, detail string) {
	status := StatusError
	if statusCode >= http.StatusInternalServerError {
		status = StatusFail
	}

	c.AbortWithStatusJSON(statusCode, ErrorResponse{
		Status: status,
		Type:   http.StatusText(statusCode),
		Title:  http.StatusText(statusCode),
		Detail: detail,
		Code:   statusCode,
	})
}

// ErrorWithTrace sends error with trace ID (inject via middleware)
func ErrorWithTrace(c *gin.Context, statusCode int, detail, traceID string) {
	status := StatusError
	if statusCode >= http.StatusInternalServerError {
		status = StatusFail
	}

	c.AbortWithStatusJSON(statusCode, ErrorResponse{
		Status:  status,
		Type:    http.StatusText(statusCode),
		Title:   http.StatusText(statusCode),
		Detail:  detail,
		Code:    statusCode,
		TraceID: traceID,
	})
}

// ValidationError sends structured validation errors
func ValidationError(c *gin.Context, errs validator.ValidationErrors) {
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorResponse{
		Status: StatusError,
		Type:   "https://example.com/probs/validation",
		Title:  "Validation Failed",
		Detail: "One or more fields failed validation",
		Code:   http.StatusBadRequest,
		Errors: formatValidationErrors(errs),
	})
}

// DomainError sends business logic errors
func DomainError(c *gin.Context, statusCode int, detail string, fields map[string]interface{}) {
	c.AbortWithStatusJSON(statusCode, ErrorResponse{
		Status: StatusError,
		Type:   "https://example.com/probs/domain",
		Title:  http.StatusText(statusCode),
		Detail: detail,
		Code:   statusCode,
		Errors: fields,
	})
}

// --- PAGINATION ---

// Paginated sends paginated data with full metadata
func Paginated(c *gin.Context, data interface{}, totalItems int64, currentPage, pageSize int) {
	if pageSize <= 0 {
		pageSize = 10
	}
	if currentPage <= 0 {
		currentPage = 1
	}
	if totalItems < 0 {
		totalItems = 0
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))
	hasNext := currentPage < totalPages
	hasPrev := currentPage > 1

	var nextPage, prevPage *int
	if hasNext {
		n := currentPage + 1
		nextPage = &n
	}
	if hasPrev {
		p := currentPage - 1
		prevPage = &p
	}

	pagination := Pagination{
		TotalItems:   totalItems,
		TotalPages:   totalPages,
		CurrentPage:  currentPage,
		PageSize:     pageSize,
		HasNext:      hasNext,
		HasPrev:      hasPrev,
		NextPage:     nextPage,
		PreviousPage: prevPage,
	}

	SuccessWithMeta(c, http.StatusOK, "Data retrieved successfully", data, pagination)
}

// --- HTTP STATUS SHORTCUTS ---

func Created(c *gin.Context, message string, data interface{}) {
	Success(c, http.StatusCreated, message, data)
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

func Unauthorized(c *gin.Context) {
	Error(c, http.StatusUnauthorized, "Unauthorized access")
}

func Forbidden(c *gin.Context) {
	Error(c, http.StatusForbidden, "Access forbidden")
}

func NotFound(c *gin.Context, resource string) {
	Error(c, http.StatusNotFound, fmt.Sprintf("%s not found", resource))
}

func Conflict(c *gin.Context, message string) {
	Error(c, http.StatusConflict, message)
}

func TooManyRequests(c *gin.Context, message string) {
	if message == "" {
		message = "Too many requests"
	}
	Error(c, http.StatusTooManyRequests, message)
}

func InternalServerError(c *gin.Context, err error) {
	// In production, don't leak internal errors
	detail := "Internal server error"
	if gin.Mode() == gin.DebugMode {
		detail = err.Error()
	}
	Error(c, http.StatusInternalServerError, detail)
}

// --- UTILITY FUNCTIONS ---

// ParsePaginationParams extracts page & limit from query
func ParsePaginationParams(c *gin.Context) (page, limit int) {
	page = 1
	limit = 10

	if p := c.Query("page"); p != "" {
		if val, err := strconv.Atoi(p); err == nil && val > 0 {
			page = val
		}
	}

	if l := c.Query("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 100 {
			limit = val
		}
	}

	return page, limit
}

// formatValidationErrors converts validator errors to user-friendly messages
func formatValidationErrors(errs validator.ValidationErrors) map[string]string {
	result := make(map[string]string, len(errs))
	for _, e := range errs {
		field := toSnakeCase(e.Field())
		param := e.Param()

		var msg string
		switch e.Tag() {
		case "required":
			msg = fmt.Sprintf("The %s field is required.", field)
		case "email":
			msg = fmt.Sprintf("The %s field must be a valid email address.", field)
		case "url":
			msg = fmt.Sprintf("The %s field must be a valid URL.", field)
		case "min":
			if isNumericTag(e.Kind()) {
				msg = fmt.Sprintf("The %s field must be at least %s.", field, param)
			} else {
				msg = fmt.Sprintf("The %s field must have at least %s characters.", field, param)
			}
		case "max":
			if isNumericTag(e.Kind()) {
				msg = fmt.Sprintf("The %s field must not exceed %s.", field, param)
			} else {
				msg = fmt.Sprintf("The %s field must not exceed %s characters.", field, param)
			}
		case "len":
			msg = fmt.Sprintf("The %s field must be exactly %s characters long.", field, param)
		case "oneof":
			options := strings.ReplaceAll(param, " ", ", ")
			msg = fmt.Sprintf("The %s field must be one of: %s.", field, options)
		default:
			msg = fmt.Sprintf("The %s field is invalid.", field)
		}
		result[field] = msg
	}
	return result
}

// toSnakeCase converts "UserName" → "user_name"
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// isNumericTag checks if the field is numeric (for min/max context)
func isNumericTag(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}
