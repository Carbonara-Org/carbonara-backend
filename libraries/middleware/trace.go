package middleware

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"carbonara-backend/libraries/helper"
	"github.com/rs/zerolog/log"
)

func TraceMiddleware(c fiber.Ctx) error {
	rid := requestid.FromContext(c)
	if rid == "" {
		rid = c.Get(fiber.HeaderXRequestID)
	}

	// Ensure context has trace ID and logger
	ctx := c.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	ctx = helper.WithTraceID(ctx, rid)
	logger := log.With().Str("request_id", rid).Logger()
	ctx = logger.WithContext(ctx)

	c.SetContext(ctx)
	return c.Next()
}
