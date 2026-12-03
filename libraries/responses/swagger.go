package responses

// ========================================
// Shared Swagger Response Wrapper Types
// ========================================

// ResponseWrapper represents a standard success response with a single item or custom type.
type ResponseWrapper[T any] struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message,omitempty" example:"Berhasil mengambil data"`
	Data    T      `json:"data,omitempty"`
}

type BasicSuccessResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"Operasi berhasil"`
}

// PaginatedResponse represents a paginated list response with metadata.
// Generic pattern reused across modules via swag post-processing injection.
type PaginatedResponse[T any] struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message,omitempty" example:"Berhasil mengambil data"`
	Data    []T    `json:"data,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

// LookupResponse represents a non-paginated array response (no meta).
// Used for lookup endpoints that don't require pagination.
type LookupResponse[T any] struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message,omitempty" example:"Berhasil mengambil data"`
	Data    []T    `json:"data,omitempty"`
}

// ========================================
// Shared Swagger Error Types
// ========================================

// ErrorDetail is the generic error detail. Kept for backward compatibility;
// prefer the per-status detail types below so each Swagger example shows the
// real runtime error code (appErr.Type via helper.SendError -> responses.Fail).
type ErrorDetail struct {
	Code    string `json:"code" example:"BAD_REQUEST"`
	Message string `json:"message" example:"Terjadi kesalahan pada permintaan"`
}

// ErrorDetailValidation mirrors runtime ErrorTypeValidation (HTTP 400).
type ErrorDetailValidation struct {
	Code    string `json:"code" example:"VALIDATION_ERROR"`
	Message string `json:"message" example:"Data yang dikirim tidak valid"`
}

// ErrorDetailUnauthorized mirrors runtime ErrorTypeUnauthorized (HTTP 401).
type ErrorDetailUnauthorized struct {
	Code    string `json:"code" example:"UNAUTHORIZED_ERROR"`
	Message string `json:"message" example:"Token tidak valid atau kadaluwarsa"`
}

// ErrorDetailForbidden mirrors runtime ErrorTypeForbidden (HTTP 403).
type ErrorDetailForbidden struct {
	Code    string `json:"code" example:"FORBIDDEN_ERROR"`
	Message string `json:"message" example:"Role Anda tidak diizinkan mengakses resource ini"`
}

// ErrorDetailNotFound mirrors runtime ErrorTypeNotFound (HTTP 404).
type ErrorDetailNotFound struct {
	Code    string `json:"code" example:"NOT_FOUND"`
	Message string `json:"message" example:"Data yang diminta tidak ditemukan"`
}

// ErrorDetailConflict mirrors runtime ErrorTypeConflict (HTTP 409).
type ErrorDetailConflict struct {
	Code    string `json:"code" example:"CONFLICT_ERROR"`
	Message string `json:"message" example:"Data sudah ada"`
}

// ErrorDetailInternal mirrors runtime ErrorTypeSystem (HTTP 500).
type ErrorDetailInternal struct {
	Code    string `json:"code" example:"SYSTEM_ERROR"`
	Message string `json:"message" example:"Terjadi kesalahan server internal"`
}

type ErrorBadRequest struct {
	Success bool                   `json:"success" example:"false"`
	Message string                 `json:"message,omitempty" example:"Permintaan tidak valid"`
	Error   *ErrorDetailValidation `json:"error,omitempty"`
}

type ErrorUnauthorized struct {
	Success bool                     `json:"success" example:"false"`
	Message string                   `json:"message,omitempty" example:"Pengguna belum terautentikasi"`
	Error   *ErrorDetailUnauthorized `json:"error,omitempty"`
}

type ErrorForbidden struct {
	Success bool                  `json:"success" example:"false"`
	Message string                `json:"message,omitempty" example:"Anda tidak memiliki akses"`
	Error   *ErrorDetailForbidden `json:"error,omitempty"`
}

type ErrorNotFound struct {
	Success bool                 `json:"success" example:"false"`
	Message string               `json:"message,omitempty" example:"Data tidak ditemukan"`
	Error   *ErrorDetailNotFound `json:"error,omitempty"`
}

type ErrorConflict struct {
	Success bool                 `json:"success" example:"false"`
	Message string               `json:"message,omitempty" example:"Data sudah ada"`
	Error   *ErrorDetailConflict `json:"error,omitempty"`
}

type ErrorInternal struct {
	Success bool                 `json:"success" example:"false"`
	Message string               `json:"message,omitempty" example:"Terjadi kesalahan tidak terduga"`
	Error   *ErrorDetailInternal `json:"error,omitempty"`
}

// ========================================
// Concrete Swagger Response Types
// (Non-generic versions for swag compatibility)
// ========================================

// ResponseWrapperAny represents a response with any data type.
type ResponseWrapperAny struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message,omitempty" example:"resource berhasil diambil"`
	Data    any    `json:"data,omitempty"`
}

// ListResponseAny represents a list response with any data type.
type ListResponseAny struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message,omitempty" example:"daftar resource berhasil diambil"`
	Data    []any  `json:"data,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

// ResponseWithMeta represents a response whose data is a single object (not an
// array) that is still accompanied by pagination metadata, e.g. an object
// holding both the page items and aggregate totals.
type ResponseWithMeta[T any] struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message,omitempty" example:"data berhasil diambil"`
	Data    T      `json:"data,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}
