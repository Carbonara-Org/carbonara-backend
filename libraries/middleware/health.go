package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
)

// HealthModule provides the health check middleware.
var HealthModule = fx.Module("health",
	fx.Invoke(RegisterHealthCheck),
)

// RegisterHealthCheck registers liveness and readiness probes on the Fiber app.
// It checks the database and cache connection for readiness.
func RegisterHealthCheck(
	app *fiber.App,
	db *pgxpool.Pool,
	cache redis.UniversalClient,
) {
	app.Get("/health/livez", healthcheck.New())

	app.Get("/health/readyz", healthcheck.New(healthcheck.Config{
		Probe: func(c fiber.Ctx) bool {
			if db != nil {
				if err := db.Ping(c.Context()); err != nil {
					return false
				}
			}

			if cache != nil {
				if err := cache.Ping(c.Context()).Err(); err != nil {
					return false
				}
			}

			return true
		},
	}))
}
