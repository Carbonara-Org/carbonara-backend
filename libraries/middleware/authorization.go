package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	apperrors "carbonara-backend/libraries/errors"
	"carbonara-backend/libraries/helper"
	jwtsvc "carbonara-backend/libraries/jwt"
)

const AuthHeader = "Authorization"

type AuthorizationMiddleware struct {
	jwt *jwtsvc.Service
}

// NewAuthorizationMiddleware menginisialisasi middleware dengan JWT service.
func NewAuthorizationMiddleware(jwt *jwtsvc.Service) *AuthorizationMiddleware {
	return &AuthorizationMiddleware{
		jwt: jwt,
	}
}

func (a *AuthorizationMiddleware) Authenticate(scopes ...string) fiber.Handler {
	return a.authenticate(func(c fiber.Ctx, claims *jwtsvc.Claims) bool {
		if len(scopes) == 0 {
			return true
		}

		userPerms := claims.Permissions

		// Cek apakah user memiliki semua scope yang dibutuhkan
		for _, required := range scopes {
			found := false
			for _, p := range userPerms {
				if p == required {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
		return true
	})
}

func (a *AuthorizationMiddleware) AuthenticateRole(roles ...string) fiber.Handler {
	return a.authenticate(func(c fiber.Ctx, claims *jwtsvc.Claims) bool {
		for _, required := range roles {
			if claims.ActiveRole == required {
				return true
			}
		}
		return false
	})
}

func (a *AuthorizationMiddleware) authenticate(allow func(c fiber.Ctx, claims *jwtsvc.Claims) bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get(AuthHeader)
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).
				JSON(apperrors.Unauthorized("tidak terautentikasi (header kosong)"))
		}

		tokenStr := authHeader
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		}

		claims, err := a.jwt.ParseAccessToken(tokenStr)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).
				JSON(apperrors.Unauthorized("tidak terautentikasi (token tidak valid)"))
		}

		if !allow(c, claims) {
			return c.Status(fiber.StatusForbidden).
				JSON(apperrors.Forbidden("akses ditolak"))
		}

		// Gunakan helper constant untuk menghindari ketidakcocokan kunci context
		c.Locals("X-Token", tokenStr)
		c.Locals(helper.XUserIDKey, claims.UserID)
		c.Locals(helper.XUserRoleKey, claims.ActiveRole)
		c.Locals(helper.XUserScopesKey, claims.Permissions)
		if claims.TenantID != nil && *claims.TenantID != "" {
			c.Locals(helper.XTenantIDKey, *claims.TenantID)
		}

		return c.Next()
	}
}
