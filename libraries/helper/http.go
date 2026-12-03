package helper

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"carbonara-backend/libraries/errors"
	"carbonara-backend/libraries/responses"
	"carbonara-backend/libraries/types"
)

// ---------------------------------------------------------------------------
// Constants — shared context key for the authenticated user ID.
// The value must match middleware.XUserIdKey ("X-User-Id").
// We hardcode it here to avoid importing the middleware package
// (which would cause an import cycle: middleware → helper → middleware).
// ---------------------------------------------------------------------------

const (
	// XUserIDKey is the Fiber context key where the authenticated user ID
	// is stored after JWT validation. Set by the authorization middleware,
	// read by delivery handlers via ExtractUserID.
	XUserIDKey = "X-User-Id"

	// XUserRoleKey is the Fiber context key where the authenticated user's role
	// is stored after JWT validation. Set by the authorization middleware,
	// read by delivery handlers via ExtractUserRole.
	XUserRoleKey = "X-User-Role"

	// XTenantIDKey is the Fiber context key for multi-tenant context.
	XTenantIDKey = "X-Tenant-Id"

	// XUserScopesKey is the Fiber context key where user permissions/scopes are stored.
	XUserScopesKey = "X-User-Scopes"
)

// ---------------------------------------------------------------------------
// Authentication helpers
// ---------------------------------------------------------------------------

// ExtractUserID extracts the authenticated user's ID from the Fiber context.
// Returns the user ID string on success, or an Unauthorized AppError.
func ExtractUserID(c fiber.Ctx) (string, error) {
	userID, ok := c.Locals(XUserIDKey).(string)
	if !ok || userID == "" {
		return "", errors.Unauthorized("pengguna belum terautentikasi")
	}
	return userID, nil
}

// ExtractUserRole extracts the authenticated user's role from the Fiber context.
// Returns the role string on success, or an Unauthorized AppError.
func ExtractUserRole(c fiber.Ctx) (string, error) {
	role, ok := c.Locals(XUserRoleKey).(string)
	if !ok || role == "" {
		return "", errors.Unauthorized("pengguna belum terautentikasi")
	}
	return role, nil
}

// ExtractActor returns the authenticated user ID and role from JWT claims
// stored in the Fiber context by the authorization middleware.
func ExtractActor(c fiber.Ctx) (userID, userRole string, err error) {
	userID, err = ExtractUserID(c)
	if err != nil {
		return "", "", err
	}
	userRole, err = ExtractUserRole(c)
	if err != nil {
		return "", "", err
	}
	return userID, userRole, nil
}

// QueryOptionalString returns a pointer to the query value when non-empty.
func QueryOptionalString(c fiber.Ctx, key string) *string {
	if v := c.Query(key); v != "" {
		return &v
	}
	return nil
}

// QueryOptionalBool parses a query value as bool when present ("true"/"false").
// Returns nil when the query key is absent or empty.
func QueryOptionalBool(c fiber.Ctx, key string) *bool {
	if v := c.Query(key); v != "" {
		isTrue := v == "true"
		return &isTrue
	}
	return nil
}

// ---------------------------------------------------------------------------
// Validation helpers
// ---------------------------------------------------------------------------

// ValidateRequest validates a struct using go-playground/validator and returns
// a formatted AppError with field-level details on failure.
func ValidateRequest(req interface{}) error {
	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			var allFieldErrors []errors.ValidationError
			for _, e := range validationErrors {
				allFieldErrors = append(allFieldErrors, errors.NewValidationError(
					e.Field(),
					fieldMessageID(e.Tag(), e.Param()),
					e.Tag(),
					e.Value(),
				))
			}
			return errors.BadRequestWithFields("validasi gagal", allFieldErrors)
		}
	}
	return nil
}

// fieldMessageID returns an Indonesian field validation message for a tag.
func fieldMessageID(tag, param string) string {
	switch tag {
	case "required":
		return "wajib diisi"
	case "uuid":
		return "harus berupa UUID yang valid"
	case "email":
		return "harus berupa email yang valid"
	case "min":
		return "minimal " + param + " karakter"
	case "max":
		return "maksimal " + param + " karakter"
	case "len":
		return "harus tepat " + param + " karakter"
	case "oneof":
		return "harus salah satu dari: " + param
	case "gt":
		return "harus lebih besar dari " + param
	case "gte":
		return "harus lebih besar atau sama dengan " + param
	case "lt":
		return "harus lebih kecil dari " + param
	case "lte":
		return "harus lebih kecil atau sama dengan " + param
	default:
		return "tidak valid"
	}
}

// ---------------------------------------------------------------------------
// Parameter extraction helpers
// ---------------------------------------------------------------------------

// GetRequiredParam extracts a required URL path parameter (e.g., :id).
// Returns an AppError if the parameter is empty.
func GetRequiredParam(c fiber.Ctx, name string) (string, error) {
	value := c.Params(name)
	if value == "" {
		return "", errors.BadRequest(name + " wajib diisi").WithErrorCode("INVALID_REQUEST")
	}
	return value, nil
}

// GetRequiredQuery extracts a required query parameter.
// Returns an AppError if the parameter is empty.
func GetRequiredQuery(c fiber.Ctx, name string) (string, error) {
	value := c.Query(name)
	if value == "" {
		return "", errors.BadRequest("query parameter " + name + " wajib diisi").WithErrorCode("INVALID_REQUEST")
	}
	return value, nil
}

// ---------------------------------------------------------------------------
// Pagination helpers
// ---------------------------------------------------------------------------

// QueryPagination extracts page and size query parameters and returns a Pagination struct.
func QueryPagination(c fiber.Ctx, defaultPage, defaultSize int) *types.Pagination {
	p := &types.Pagination{Page: defaultPage, Size: defaultSize}

	if pageStr := c.Query("page"); pageStr != "" {
		if pVal, err := strconv.Atoi(pageStr); err == nil && pVal > 0 {
			p.Page = pVal
		}
	}
	if sizeStr := c.Query("size"); sizeStr != "" {
		if sVal, err := strconv.Atoi(sizeStr); err == nil && (sVal > 0 || sVal == -1) {
			p.Size = sVal
		}
	}

	return p
}

// ---------------------------------------------------------------------------
// Response helpers — thin wrappers around libraries/responses
// ---------------------------------------------------------------------------

// SendSuccess sends a 200 success JSON response without pagination metadata.
func SendSuccess(c fiber.Ctx, data interface{}, message string) error {
	return c.Status(fiber.StatusOK).JSON(responses.Success(data, message))
}

// SendSuccessWithPagination sends a 200 success JSON response using types.PaginatedResponse.
func SendSuccessWithPagination(c fiber.Ctx, items interface{}, message string, pagination types.Pagination, total int64) error {
	return c.Status(fiber.StatusOK).JSON(responses.Success(types.NewPaginatedResponse(items, pagination, total), message))
}

// SendSuccessWithMetaPagination sends a 200 success JSON response with Meta.
func SendSuccessWithMetaPagination(c fiber.Ctx, data interface{}, message string, pagination types.Pagination, total int64) error {
	pagination.SetTotal(total)
	return c.Status(fiber.StatusOK).JSON(responses.SuccessWithMeta(data, message, &responses.Meta{
		Page:       pagination.Page,
		Size:       pagination.Size,
		Total:      total,
		TotalPages: pagination.TotalPages,
	}))
}

// SendNoContent sends a 200 OK with nil data and a message (for delete operations).
// Differs from responses.NoContentResponse which returns 204 with no body.
func SendNoContent(c fiber.Ctx, message string) error {
	return c.Status(fiber.StatusOK).JSON(responses.Success[any](nil, message))
}

// SendError maps an error (AppError or generic) to a Fiber JSON error response.
// error.code carries the specific machine-readable ErrorCode when the use case
// set one (e.g. DUPLICATE_PHONE, CUSTOMER_ALREADY_EXISTS) and falls back to the
// error type (e.g. CONFLICT_ERROR) otherwise.
func SendError(c fiber.Ctx, err error) error {
	if appErr, ok := err.(*errors.AppError); ok {
		code := appErr.ErrorCode
		if code == "" {
			code = string(appErr.Type)
		}
		resp := responses.Fail(code, appErr.Message)
		if len(appErr.Fields) > 0 {
			fieldErrors := make(map[string]string)
			for _, f := range appErr.Fields {
				fieldErrors[f.Field] = f.Message
			}
			resp.Error.Fields = fieldErrors
		}
		return c.Status(appErr.Code).JSON(resp)
	}
	return c.Status(fiber.StatusInternalServerError).JSON(responses.Fail("SYSTEM_ERROR", err.Error()))
}

// ---------------------------------------------------------------------------
// Body parsing + validation combo
// ---------------------------------------------------------------------------

// ParseAndValidate parses the request body into the given struct and validates
// it using go-playground/validator. Returns a formatted AppError on failure.
func ParseAndValidate(c fiber.Ctx, dest interface{}) error {
	if err := c.Bind().Body(dest); err != nil {
		return errors.BadRequest("isi permintaan tidak valid").WithErrorCode("INVALID_REQUEST")
	}
	return ValidateRequest(dest)
}
