package fiber

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	libErrors "carbonara-backend/libraries/errors"
	"github.com/rs/zerolog/log"
)

func CustomErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Terjadi kesalahan server internal"

	if e, ok := err.(*libErrors.AppError); ok {
		code = e.Code
		message = e.Message
	} else if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	} else if err != nil {
		// Anything that is not an AppError or *fiber.Error lands here, e.g. a
		// JSON encoding failure raised while writing the response body or a
		// recovered panic. Without this log the client only sees the generic
		// 500 message and the real cause is lost.
		log.Error().
			Err(err).
			Str("method", c.Method()).
			Str("path", c.Path()).
			Msg("unhandled request error")
	}

	errorShort := statusTextID(code)

	if message == "" {
		message = errorShort
	}

	return c.Status(code).JSON(fiber.Map{
		"status":    code,
		"error":     errorShort,
		"message":   message,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// statusTextID returns an Indonesian short description for common HTTP statuses.
func statusTextID(code int) string {
	switch code {
	case http.StatusBadRequest:
		return "Permintaan tidak valid"
	case http.StatusUnauthorized:
		return "Tidak terautentikasi"
	case http.StatusForbidden:
		return "Akses ditolak"
	case http.StatusNotFound:
		return "Tidak ditemukan"
	case http.StatusMethodNotAllowed:
		return "Method tidak diizinkan"
	case http.StatusRequestEntityTooLarge:
		return "Ukuran permintaan terlalu besar"
	case http.StatusConflict:
		return "Konflik"
	case http.StatusUnprocessableEntity:
		return "Entitas tidak dapat diproses"
	case http.StatusTooManyRequests:
		return "Terlalu banyak permintaan"
	case http.StatusInternalServerError:
		return "Kesalahan server internal"
	case http.StatusBadGateway:
		return "Gateway tidak valid"
	case http.StatusServiceUnavailable:
		return "Layanan tidak tersedia"
	case http.StatusGatewayTimeout:
		return "Gateway timeout"
	default:
		if text := http.StatusText(code); text != "" {
			return text
		}
		return "Kesalahan tidak diketahui"
	}
}
