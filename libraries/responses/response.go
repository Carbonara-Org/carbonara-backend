package responses

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	apperrors "carbonara-backend/libraries/errors"
)

// Response represents a standard API response container (Reusable Generic for runtime and Swagger).
type Response[T any] struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message,omitempty" example:"Operasi berhasil"`
	Data    T      `json:"data,omitempty"`
	Error   *Error `json:"error,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

// Error represents standard error details.
type Error struct {
	Code    string            `json:"code" example:"BAD_REQUEST"`
	Message string            `json:"message" example:"Validasi gagal"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// Meta represents pagination metadata.
type Meta struct {
	Page       int   `json:"page" example:"1"`
	Size       int   `json:"size" example:"10"`
	Total      int64 `json:"total" example:"100"`
	TotalPages int   `json:"total_pages" example:"10"`
}

// ============================================================================
// Response Constructors
// ============================================================================

// Success creates a generic success response container.
func Success[T any](data T, message string) Response[T] {
	return Response[T]{
		Success: true,
		Message: message,
		Data:    data,
	}
}

// SuccessWithMeta creates a generic success response container with metadata.
func SuccessWithMeta[T any](data T, message string, meta *Meta) Response[T] {
	return Response[T]{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	}
}

// Fail creates a generic error response container.
func Fail(code string, message string) Response[any] {
	return Response[any]{
		Success: false,
		Message: message,
		Error: &Error{
			Code:    code,
			Message: message,
		},
	}
}

// ============================================================================
// Fiber Context Helpers (Usage inside HTTP Handlers)
// ============================================================================

// SuccessResponse returns HTTP 200 OK with Response[T] payload.
func SuccessResponse[T any](c fiber.Ctx, data T, message string) error {
	return c.Status(fiber.StatusOK).JSON(Success(data, message))
}

// CreatedResponse returns HTTP 201 Created with Response[T] payload.
func CreatedResponse[T any](c fiber.Ctx, data T, message string) error {
	return c.Status(fiber.StatusCreated).JSON(Success(data, message))
}

// ListResponse returns HTTP 200 OK with Response[T] payload including pagination metadata.
func ListResponse[T any](c fiber.Ctx, data T, message string, meta *Meta) error {
	return c.Status(fiber.StatusOK).JSON(SuccessWithMeta(data, message, meta))
}

// NoContentResponse returns HTTP 204 No Content.
func NoContentResponse(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// ErrorResponse handles domain errors and maps them to standard JSON error format.
func ErrorResponse(c fiber.Ctx, err error, requestID string) error {
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(Response[any]{
			Success: false,
			Message: "Terjadi kesalahan tidak terduga",
			Error: &Error{
				Code:    "INTERNAL_ERROR",
				Message: "Terjadi kesalahan tidak terduga",
			},
		})
	}

	response := Response[any]{
		Success: false,
		Message: appErr.Message,
		Error: &Error{
			Code:    appErr.ErrorCode,
			Message: appErr.Message,
		},
	}

	if len(appErr.Fields) > 0 {
		fieldErrors := make(map[string]string)
		for _, field := range appErr.Fields {
			fieldErrors[field.Field] = field.Message
		}
		response.Error.Fields = fieldErrors
	}

	return c.Status(appErr.Code).JSON(response)
}
