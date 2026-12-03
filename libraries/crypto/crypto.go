package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	// DefaultBcryptCost is the default cost for bcrypt hashing
	DefaultBcryptCost = 12
	// APIKeyPrefix is the prefix for generated API keys
	APIKeyPrefix = "sk_live_"
)

// HashPassword hashes a password using bcrypt with default cost
func HashPassword(password string) (string, error) {
	return HashPasswordWithCost(password, DefaultBcryptCost)
}

// HashPasswordWithCost hashes a password using bcrypt with specified cost
func HashPasswordWithCost(password string, cost int) (string, error) {
	if password == "" {
		return "", errors.New("kata sandi tidak boleh kosong")
	}
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		return "", fmt.Errorf("cost harus antara %d dan %d", bcrypt.MinCost, bcrypt.MaxCost)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("gagal mengenkripsi kata sandi: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword verifies a password against a bcrypt hash
func VerifyPassword(password, hash string) error {
	if password == "" {
		return errors.New("kata sandi tidak boleh kosong")
	}
	if hash == "" {
		return errors.New("hash tidak boleh kosong")
	}

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return errors.New("kata sandi tidak valid")
		}
		return fmt.Errorf("gagal memverifikasi kata sandi: %w", err)
	}
	return nil
}

// GenerateSecureToken generates a cryptographically secure random token
func GenerateSecureToken(length int) (string, error) {
	if length <= 0 {
		return "", errors.New("panjang harus bernilai positif")
	}

	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("gagal membuat byte acak: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}

// GenerateAPIKey generates an API key with standard prefix
func GenerateAPIKey() string {
	token, err := GenerateSecureToken(32)
	if err != nil {
		// Fallback to timestamp-based generation
		token = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return APIKeyPrefix + token
}

// GenerateOTP generates a numeric one-time password
func GenerateOTP(length int) string {
	if length <= 0 {
		length = 6
	}

	const digits = "0123456789"
	result := make([]byte, length)

	for i := 0; i < length; i++ {
		randBytes := make([]byte, 1)
		if _, err := rand.Read(randBytes); err != nil {
			// Fallback to timestamp-based generation
			result[i] = digits[time.Now().UnixNano()%10]
			continue
		}
		result[i] = digits[int(randBytes[0])%len(digits)]
	}
	return string(result)
}

// EncryptAES encrypts plaintext using AES-256-GCM
func EncryptAES(plaintext, key []byte) ([]byte, error) {
	if len(plaintext) == 0 {
		return nil, errors.New("plaintext tidak boleh kosong")
	}
	if len(key) != 32 {
		return nil, errors.New("key harus 32 byte untuk AES-256")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("gagal membuat nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// DecryptAES decrypts ciphertext using AES-256-GCM
func DecryptAES(ciphertext, key []byte) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, errors.New("ciphertext tidak boleh kosong")
	}
	if len(key) != 32 {
		return nil, errors.New("key harus 32 byte untuk AES-256")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext terlalu pendek")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal mendekripsi: %w", err)
	}

	return plaintext, nil
}

// EncryptString encrypts a string and returns base64-encoded ciphertext
func EncryptString(plaintext, key string) (string, error) {
	if plaintext == "" {
		return "", errors.New("plaintext tidak boleh kosong")
	}
	if len(key) != 32 {
		return "", errors.New("key harus 32 karakter untuk AES-256")
	}

	ciphertext, err := EncryptAES([]byte(plaintext), []byte(key))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptString decrypts a base64-encoded ciphertext
func DecryptString(ciphertext, key string) (string, error) {
	if ciphertext == "" {
		return "", errors.New("ciphertext tidak boleh kosong")
	}
	if len(key) != 32 {
		return "", errors.New("key harus 32 karakter untuk AES-256")
	}

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("gagal decode base64: %w", err)
	}

	plaintext, err := DecryptAES(data, []byte(key))
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// HashMD5 returns MD5 hash of data as hex string
func HashMD5(data []byte) string {
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

// HashSHA256 returns SHA256 hash of data as hex string
func HashSHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// HashSHA512 returns SHA512 hash of data as hex string
func HashSHA512(data []byte) string {
	hash := sha512.Sum512(data)
	return hex.EncodeToString(hash[:])
}

// HashHMAC returns HMAC-SHA256 of data as hex string
func HashHMAC(data, key []byte) string {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// GenerateJWT generates a JWT token with claims
func GenerateJWT(claims map[string]interface{}, secret string, expiry time.Duration) (string, error) {
	if secret == "" {
		return "", errors.New("secret tidak boleh kosong")
	}
	if expiry <= 0 {
		return "", errors.New("masa berlaku harus bernilai positif")
	}

	jwtClaims := jwt.MapClaims(claims)
	jwtClaims["exp"] = time.Now().Add(expiry).Unix()
	jwtClaims["iat"] = time.Now().Unix()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("gagal menandatangani token: %w", err)
	}
	return tokenString, nil
}

// ValidateJWT validates a JWT token and returns claims
func ValidateJWT(tokenString, secret string) (map[string]interface{}, error) {
	if tokenString == "" {
		return nil, errors.New("token tidak boleh kosong")
	}
	if secret == "" {
		return nil, errors.New("secret tidak boleh kosong")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode signing tidak diharapkan: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("gagal mem-parse token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("token tidak valid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("gagal mengekstrak claims")
	}

	return map[string]interface{}(claims), nil
}

// RefreshJWT refreshes a JWT token with new expiry
func RefreshJWT(tokenString, secret string, expiry time.Duration) (string, error) {
	claims, err := ValidateJWT(tokenString, secret)
	if err != nil {
		return "", fmt.Errorf("gagal memvalidasi token: %w", err)
	}

	// Remove old timestamps
	delete(claims, "exp")
	delete(claims, "iat")

	return GenerateJWT(claims, secret, expiry)
}
