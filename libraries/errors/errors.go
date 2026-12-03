package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrorType defines the type of error for categorization.
type ErrorType string

const (
	// Standard HTTP error types
	ErrorTypeValidation   ErrorType = "VALIDATION_ERROR"
	ErrorTypeNotFound     ErrorType = "NOT_FOUND"
	ErrorTypeSystem       ErrorType = "SYSTEM_ERROR"
	ErrorTypeUnauthorized ErrorType = "UNAUTHORIZED_ERROR"
	ErrorTypeConflict     ErrorType = "CONFLICT_ERROR"

	// Additional HTTP error types
	ErrorTypeForbidden          ErrorType = "FORBIDDEN_ERROR"      // 403
	ErrorTypeUnprocessable      ErrorType = "UNPROCESSABLE_ENTITY" // 422
	ErrorTypeRateLimited        ErrorType = "RATE_LIMITED"         // 429
	ErrorTypeServiceUnavailable ErrorType = "SERVICE_UNAVAILABLE"  // 503
	ErrorTypeBadGateway         ErrorType = "BAD_GATEWAY"          // 502
	ErrorTypeGatewayTimeout     ErrorType = "GATEWAY_TIMEOUT"      // 504

	// Domain-specific error types
	ErrorTypeDatabase ErrorType = "DATABASE_ERROR"          // DB-specific
	ErrorTypeExternal ErrorType = "EXTERNAL_SERVICE_ERROR"  // 3rd party API
	ErrorTypeBusiness ErrorType = "BUSINESS_RULE_VIOLATION" // Domain logic
	ErrorTypeTimeout  ErrorType = "TIMEOUT_ERROR"           // Operation timeout
)

// ValidationError represents a single field validation error.
type ValidationError struct {
	Field   string `json:"field"`           // Field name that failed
	Message string `json:"message"`         // Human-readable error
	Value   any    `json:"value,omitempty"` // Actual value (optional for security)
	Tag     string `json:"tag,omitempty"`   // Validation rule that failed (e.g., "required", "min")
}

// AppError represents a standardized application error.
type AppError struct {
	Type      ErrorType         `json:"type"`
	Message   string            `json:"message"`
	Code      int               `json:"code"`
	Err       error             `json:"-"`                    // Wrapped error
	Fields    []ValidationError `json:"fields,omitempty"`     // Field-level validation errors
	Context   map[string]string `json:"-"`                    // Contextual metadata (trace_id, user_id, etc.)
	Retryable bool              `json:"retryable"`            // Can client retry?
	ErrorCode string            `json:"error_code,omitempty"` // Machine-readable error code
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// Is enables errors.Is() comparison by Type and Code instead of pointer.
func (e *AppError) Is(target error) bool {
	t, ok := target.(*AppError)
	if !ok {
		return false
	}
	return e.Type == t.Type && e.Code == t.Code
}

// New creates a new AppError.
func New(errType ErrorType, code int, message string, err error) *AppError {
	return &AppError{
		Type:    errType,
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// BadRequest creates a new validation error (HTTP 400).
func BadRequest(message string) *AppError {
	return New(ErrorTypeValidation, http.StatusBadRequest, message, nil)
}

// NotFound creates a new not found error (HTTP 404).
func NotFound(message string) *AppError {
	return New(ErrorTypeNotFound, http.StatusNotFound, message, nil)
}

// InternalServerError creates a new system error (HTTP 500).
func InternalServerError(message string) *AppError {
	return New(ErrorTypeSystem, http.StatusInternalServerError, message, nil)
}

// Unauthorized creates a new unauthorized error (HTTP 401).
func Unauthorized(message string) *AppError {
	return New(ErrorTypeUnauthorized, http.StatusUnauthorized, message, nil)
}

// Conflict creates a new conflict error (HTTP 409).
func Conflict(message string) *AppError {
	return New(ErrorTypeConflict, http.StatusConflict, message, nil)
}

// Wrap adds context to an existing error explicitly, maintaining the original error code if possible.
func Wrap(err error, message string) *AppError {
	if err == nil {
		return nil
	}

	if appErr, ok := err.(*AppError); ok {
		return &AppError{
			Type:      appErr.Type,
			Code:      appErr.Code,
			Message:   fmt.Sprintf("%s: %s", message, appErr.Message),
			Err:       appErr.Err,
			Fields:    appErr.Fields,
			Context:   appErr.Context, // Preserve context
			Retryable: appErr.Retryable,
			ErrorCode: appErr.ErrorCode,
		}
	}
	return New(ErrorTypeSystem, http.StatusInternalServerError, message, err)
}

// ========================================
// CONTEXT ENRICHMENT (Fluent API)
// ========================================

// WithContext adds contextual metadata to the error.
func (e *AppError) WithContext(key, value string) *AppError {
	if e.Context == nil {
		e.Context = make(map[string]string)
	}
	e.Context[key] = value
	return e
}

// WithTraceID adds trace/request ID for distributed tracing.
func (e *AppError) WithTraceID(traceID string) *AppError {
	return e.WithContext("trace_id", traceID)
}

// WithUserID adds user context for audit trails.
func (e *AppError) WithUserID(userID string) *AppError {
	return e.WithContext("user_id", userID)
}

// WithErrorCode sets machine-readable error code.
func (e *AppError) WithErrorCode(code string) *AppError {
	e.ErrorCode = code
	return e
}

// WithRetryable marks error as retryable.
func (e *AppError) WithRetryable(retryable bool) *AppError {
	e.Retryable = retryable
	return e
}

// WithWrappedError wraps an underlying error for debugging.
func (e *AppError) WithWrappedError(err error) *AppError {
	e.Err = err
	return e
}

// ========================================
// ERROR CLASSIFICATION
// ========================================

// IsClientError returns true for 4xx errors.
func (e *AppError) IsClientError() bool {
	return e.Code >= 400 && e.Code < 500
}

// IsServerError returns true for 5xx errors.
func (e *AppError) IsServerError() bool {
	return e.Code >= 500 && e.Code < 600
}

// IsRetryable returns true if operation can be retried.
func (e *AppError) IsRetryable() bool {
	return e.Retryable
}

// ========================================
// ADDITIONAL ERROR CONSTRUCTORS
// ========================================

// Forbidden creates a 403 error (authenticated but not authorized).
func Forbidden(message string) *AppError {
	return New(ErrorTypeForbidden, http.StatusForbidden, message, nil)
}

// UnprocessableEntity creates a 422 error (semantic validation failure).
func UnprocessableEntity(message string) *AppError {
	return New(ErrorTypeUnprocessable, http.StatusUnprocessableEntity, message, nil)
}

// TooManyRequests creates a 429 error (rate limit exceeded).
func TooManyRequests(message string) *AppError {
	return New(ErrorTypeRateLimited, http.StatusTooManyRequests, message, nil).
		WithRetryable(true).
		WithErrorCode("RATE_LIMIT_EXCEEDED")
}

// ServiceUnavailable creates a 503 error (temporary unavailability).
func ServiceUnavailable(message string) *AppError {
	return New(ErrorTypeServiceUnavailable, http.StatusServiceUnavailable, message, nil).
		WithRetryable(true)
}

// BadGateway creates a 502 error (upstream service error).
func BadGateway(message string) *AppError {
	return New(ErrorTypeBadGateway, http.StatusBadGateway, message, nil).
		WithRetryable(true)
}

// GatewayTimeout creates a 504 error (upstream timeout).
func GatewayTimeout(message string) *AppError {
	return New(ErrorTypeGatewayTimeout, http.StatusGatewayTimeout, message, nil).
		WithRetryable(true).
		WithErrorCode("GATEWAY_TIMEOUT")
}

// ExternalServiceError creates a 502 error for third-party API failures.
func ExternalServiceError(service, message string, err error) *AppError {
	return New(ErrorTypeExternal, http.StatusBadGateway, message, err).
		WithContext("service", service).
		WithRetryable(true).
		WithErrorCode("EXTERNAL_SERVICE_ERROR")
}

// TimeoutError creates a 504 error for operation timeouts.
func TimeoutError(message string, err error) *AppError {
	return New(ErrorTypeTimeout, http.StatusGatewayTimeout, message, err).
		WithRetryable(true).
		WithErrorCode("TIMEOUT")
}

// BusinessRuleViolation creates a 422 error for domain logic violations.
func BusinessRuleViolation(message string) *AppError {
	return New(ErrorTypeBusiness, http.StatusUnprocessableEntity, message, nil).
		WithErrorCode("BUSINESS_RULE_VIOLATION")
}

// ========================================
// VALIDATION ERRORS
// ========================================

// BadRequestWithFields creates a 400 error with field-level validation details.
func BadRequestWithFields(message string, fields []ValidationError) *AppError {
	return &AppError{
		Type:    ErrorTypeValidation,
		Code:    http.StatusBadRequest,
		Message: message,
		Fields:  fields,
	}
}

// ConflictWithFields creates a 409 error with item-level details, e.g. the
// exact array positions of conflicting entries.
func ConflictWithFields(message string, fields []ValidationError) *AppError {
	return &AppError{
		Type:    ErrorTypeConflict,
		Code:    http.StatusConflict,
		Message: message,
		Fields:  fields,
	}
}

// NewValidationError creates a single field validation error.
func NewValidationError(field, message, tag string, value any) ValidationError {
	return ValidationError{
		Field:   field,
		Message: message,
		Tag:     tag,
		Value:   value,
	}
}

// ========================================
// ERROR CHECKING UTILITIES
// ========================================

// IsNotFound checks if error is a Not Found error.
func IsNotFound(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Type == ErrorTypeNotFound
	}
	return false
}

// IsValidationError checks if error is a validation error.
func IsValidationError(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Type == ErrorTypeValidation
	}
	return false
}

// IsUnauthorized checks if error is an unauthorized error.
func IsUnauthorized(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Type == ErrorTypeUnauthorized
	}
	return false
}

// IsForbidden checks if error is a forbidden error.
func IsForbidden(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Type == ErrorTypeForbidden
	}
	return false
}

// IsRetryable checks if error indicates retryable operation.
func IsRetryable(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Retryable
	}
	return false
}

// GetHTTPStatus extracts HTTP status code from error.
func GetHTTPStatus(err error) int {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return http.StatusInternalServerError
}

// ========================================
// PREDEFINED ERROR CODES
// ========================================

// Predefined error codes for common scenarios.
const (
	// User domain
	ErrCodeUserNotFound      = "USER_NOT_FOUND"
	ErrCodeUserAlreadyExists = "USER_ALREADY_EXISTS"
	ErrCodeInvalidPassword   = "INVALID_PASSWORD"

	// Authentication
	ErrCodeInvalidToken   = "INVALID_TOKEN"
	ErrCodeTokenExpired   = "TOKEN_EXPIRED"
	ErrCodeInvalidSession = "INVALID_SESSION"

	// Authorization
	ErrCodeInsufficientPermissions = "INSUFFICIENT_PERMISSIONS"
	ErrCodeResourceForbidden       = "RESOURCE_FORBIDDEN"

	// Business logic
	ErrCodeInsufficientBalance = "INSUFFICIENT_BALANCE"
	ErrCodeInvalidOperation    = "INVALID_OPERATION"
	ErrCodeDuplicateEntry      = "DUPLICATE_ENTRY"

	// External services
	ErrCodePaymentFailed       = "PAYMENT_FAILED"
	ErrCodeEmailDeliveryFailed = "EMAIL_DELIVERY_FAILED"
	ErrCodeSMSDeliveryFailed   = "SMS_DELIVERY_FAILED"
)

// ========================================
// PREDEFINED ERROR CATALOG
// ========================================

// ErrUserNotFound creates a user not found error with context.
func ErrUserNotFound(userID string) *AppError {
	return NotFound(fmt.Sprintf("User with ID '%s' not found", userID)).
		WithErrorCode(ErrCodeUserNotFound).
		WithContext("user_id", userID)
}

// ErrInvalidCredentials creates an invalid credentials error.
func ErrInvalidCredentials() *AppError {
	return Unauthorized("Invalid phone number or password").
		WithErrorCode(ErrCodeInvalidPassword)
}

// ErrTokenExpired creates a token expired error.
func ErrTokenExpired() *AppError {
	return Unauthorized("Authentication token has expired").
		WithErrorCode(ErrCodeTokenExpired)
}

// ErrInsufficientPermissions creates an insufficient permissions error.
func ErrInsufficientPermissions(resource string) *AppError {
	return Forbidden(fmt.Sprintf("Insufficient permissions to access '%s'", resource)).
		WithErrorCode(ErrCodeInsufficientPermissions).
		WithContext("resource", resource)
}

// ErrRateLimitExceeded creates a rate limit exceeded error.
func ErrRateLimitExceeded() *AppError {
	return TooManyRequests("Rate limit exceeded. Please try again later.")
}

// ========================================
// OBSERVABILITY
// ========================================

// ToLogFields converts error to structured log fields.
func (e *AppError) ToLogFields() map[string]interface{} {
	fields := map[string]interface{}{
		"error_type":    string(e.Type),
		"error_message": e.Message,
		"error_code":    e.ErrorCode,
		"http_status":   e.Code,
		"retryable":     e.Retryable,
	}

	// Add context fields
	for k, v := range e.Context {
		fields[k] = v
	}

	// Add validation fields if present
	if len(e.Fields) > 0 {
		fields["validation_errors"] = e.Fields
	}

	// Add wrapped error if present
	if e.Err != nil {
		fields["underlying_error"] = e.Err.Error()
	}

	return fields
}
