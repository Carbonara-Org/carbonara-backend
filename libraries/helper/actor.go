package helper

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	apperrors "carbonara-backend/libraries/errors"
)

// ActorContext merepresentasikan konteks otentikasi aktor pemanggil UseCase.
// Terdiri dari ID pengguna, role aktif, tenant ID (jika ada), dan permissions.
type ActorContext struct {
	UserID      uuid.UUID
	Role        string
	TenantID    *uuid.UUID
	Permissions []string
}

// ExtractActorContext mengekstrak konteks aktor dari Fiber context Locals
// yang telah disuntikkan oleh authorization middleware.
func ExtractActorContext(c fiber.Ctx) (ActorContext, error) {
	userIDStr, ok := c.Locals(XUserIDKey).(string)
	if !ok || userIDStr == "" {
		return ActorContext{}, apperrors.Unauthorized("identitas pengguna tidak ditemukan")
	}

	userUUID, err := uuid.Parse(userIDStr)
	if err != nil {
		return ActorContext{}, apperrors.Unauthorized("identitas pengguna tidak valid")
	}

	role, _ := c.Locals(XUserRoleKey).(string)

	var tenantUUID *uuid.UUID
	if tenantStr, ok := c.Locals(XTenantIDKey).(string); ok && tenantStr != "" {
		if tID, err := uuid.Parse(tenantStr); err == nil {
			tenantUUID = &tID
		}
	}

	var perms []string
	if p, ok := c.Locals(XUserScopesKey).([]string); ok {
		perms = p
	}

	return ActorContext{
		UserID:      userUUID,
		Role:        role,
		TenantID:    tenantUUID,
		Permissions: perms,
	}, nil
}

// GetUUIDParam mengekstrak dan mem-parse parameter path URL menjadi uuid.UUID.
func GetUUIDParam(c fiber.Ctx, paramName string) (uuid.UUID, error) {
	val := c.Params(paramName)
	if val == "" {
		return uuid.Nil, apperrors.BadRequest("parameter " + paramName + " wajib diisi")
	}
	u, err := uuid.Parse(val)
	if err != nil {
		return uuid.Nil, apperrors.BadRequest("format " + paramName + " harus berupa UUID yang valid")
	}
	return u, nil
}
