package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims holds the JWT payload used across auth and authorization middleware.
type Claims struct {
	UserID      string   `json:"user_id"`
	ActiveRole  string   `json:"active_role"`
	TenantID    *string  `json:"tenant_id,omitempty"`
	Permissions []string `json:"permissions"`
	jwt.RegisteredClaims
}

// Config holds JWT signing configuration.
type Config struct {
	Secret string        `config:"jwt_secret"`
	Expiry time.Duration `config:"jwt_expiry"`
}

// Service signs and validates JWT access tokens.
type Service struct {
	secret []byte
	expiry time.Duration
}

// NewService creates a JWT service from configuration.
func NewService(cfg *Config) (*Service, error) {
	if cfg == nil || cfg.Secret == "" {
		return nil, errors.New("jwt secret wajib diisi")
	}

	expiry := cfg.Expiry
	if expiry <= 0 {
		expiry = 24 * time.Hour
	}

	return &Service{
		secret: []byte(cfg.Secret),
		expiry: expiry,
	}, nil
}

// Expiry returns the configured token lifetime.
func (s *Service) Expiry() time.Duration {
	return s.expiry
}

// GenerateAccessToken creates a signed access token for the given user.
func (s *Service) GenerateAccessToken(userID string, activeRole string, tenantID *string, permissions []string) (string, error) {
	if userID == "" {
		return "", errors.New("id pengguna wajib diisi")
	}

	now := time.Now()
	claims := Claims{
		UserID:      userID,
		ActiveRole:  activeRole,
		TenantID:    tenantID,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.expiry)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("gagal menandatangani token: %w", err)
	}

	return signed, nil
}

// ParseAccessToken validates a token string and returns its claims.
func (s *Service) ParseAccessToken(tokenString string) (*Claims, error) {
	if tokenString == "" {
		return nil, errors.New("token wajib diisi")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode signing tidak diharapkan: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("gagal mem-parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("token tidak valid")
	}

	return claims, nil
}
