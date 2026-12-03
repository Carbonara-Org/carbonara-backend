package config

import (
	"carbonara-backend/framework/bunnymq"
	"carbonara-backend/framework/common/logger"
	"carbonara-backend/framework/fiber"
	"carbonara-backend/framework/otel"
	"carbonara-backend/framework/postgres"
	"carbonara-backend/framework/redis"
	"carbonara-backend/libraries/consumer"
	jwtlib "carbonara-backend/libraries/jwt"
	"carbonara-backend/libraries/storage"
)

type ApplicationConfig struct {
	AppConfig InternalAppConfig `config:",squash"`
	Postgres  postgres.Config   `config:",squash"`
	Redis     redis.Config      `config:",squash"`
	RabbitMQ  bunnymq.Config    `config:",squash"`
	Fiber     fiber.Config      `config:",squash"`
	Consumer  consumer.Config   `config:",squash"`
	Otel      otel.Config       `config:",squash"`
	Logger    logger.Config     `config:",squash"`
	JWT       jwtlib.Config     `config:",squash"`
	Storage   storage.Config    `config:",squash"`
}

type InternalAppConfig struct {
	Environment string `config:"environment"`
	RedirectURL string `config:"redirect_url"`
}

func Postgres(app *ApplicationConfig) *postgres.Config {
	return &app.Postgres
}

func Redis(app *ApplicationConfig) *redis.Config {
	return &app.Redis
}

func RabbitMQ(app *ApplicationConfig) *bunnymq.Config {
	return &app.RabbitMQ
}

func Fiber(app *ApplicationConfig) *fiber.Config {
	return &app.Fiber
}

func Storage(app *ApplicationConfig) *storage.Config {
	return &app.Storage
}

func Consumer(app *ApplicationConfig) *consumer.Config {
	return &app.Consumer
}

func Otel(app *ApplicationConfig) *otel.Config {
	return &app.Otel
}

func Logger(app *ApplicationConfig) *logger.Config {
	return &app.Logger
}

func InternalApp(app *ApplicationConfig) *InternalAppConfig {
	return &app.AppConfig
}

func JWT(app *ApplicationConfig) *jwtlib.Config {
	return &app.JWT
}
