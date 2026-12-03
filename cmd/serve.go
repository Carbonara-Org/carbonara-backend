package cmd

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	internalConfig "carbonara-backend/config"
	"carbonara-backend/docs"
	"carbonara-backend/framework/bunnymq"
	"carbonara-backend/framework/common/logger"
	"carbonara-backend/framework/config"
	"carbonara-backend/framework/fiber"
	// "carbonara-backend/framework/otel"
	"carbonara-backend/framework/postgres"
	"carbonara-backend/framework/redis"
	apperrors "carbonara-backend/libraries/errors"
	"carbonara-backend/libraries/helper"
	jwtlib "carbonara-backend/libraries/jwt"
	"carbonara-backend/libraries/middleware"
	"carbonara-backend/libraries/storage"
	transactionlib "carbonara-backend/libraries/transaction"

	"github.com/gofiber/contrib/v3/swaggo"
	gofiber "github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"go.uber.org/fx"
)

// @title           Carbonara API
// @version         1.0
// @description     API Documentation for Carbonara Backend Service
// @termsOfService  http://swagger.io/terms/

// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath        /
// @schemes         http https

// @securityDefinitions.apikey ApiKeyAuth
// @in              header
// @name            Authorization
// @description     Format pengisian: "Bearer <token_anda>"

var serve = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server",
	RunE:  serveE,
}

func serveE(_ *cobra.Command, _ []string) error {
	fx.New(
		// Core Infrastructure Modules
		logger.Module,
		config.Module,
		fiber.Module,
		// otel.Module, // Uncomment when OpenTelemetry collector/exporter is enabled
		postgres.Module,
		redis.Module,
		bunnymq.Module,

		// Shared Library Modules
		storage.Module,
		transactionlib.Module,
		jwtlib.Module,
		middleware.HealthModule,

		// Feature Modules (module/<feature-name>)
		// Register domain modules here as they are implemented.

		// Multi-source Configuration Setup
		fx.Supply(
			fx.Annotated{
				Group: "config_options",
				Target: config.WithSources(
					config.FileSource("config/config.json"),
					config.EnvSource("APP_", func(key string) (string, bool) {
						if key == "" {
							return "", false
						}
						return strings.ToLower(key), true
					}),
				),
			},
			fx.Annotated{
				Group: "config_options",
				Target: config.WithResolvers(
					config.FileResolver(),
					config.EnvResolver(),
					config.Base64Resolver(),
				),
			},
		),

		// Configuration & Core Dependency Providers
		fx.Provide(
			config.ProvideConfig[internalConfig.ApplicationConfig](),
			internalConfig.Postgres,
			internalConfig.Redis,
			internalConfig.RabbitMQ,
			internalConfig.Fiber,
			internalConfig.Otel,
			internalConfig.Logger,
			internalConfig.InternalApp,
			internalConfig.JWT,
			internalConfig.Storage,
			middleware.NewAuthorizationMiddleware,
			func() *zerolog.Logger { return &log.Logger },
		),

		// Global HTTP Path & Auth Cookie Normalization Middleware
		fx.Invoke(func(app *gofiber.App) {
			app.Use(func(c gofiber.Ctx) error {
				path := c.Path()
				if strings.HasPrefix(path, "/api/") && !strings.HasPrefix(path, "/api/swagger") {
					c.Path(strings.TrimPrefix(path, "/api"))
				}
				return c.Next()
			})

			app.Use(func(c gofiber.Ctx) error {
				authHeader := c.Get(gofiber.HeaderAuthorization)
				if authHeader != "" {
					token := authHeader
					if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
						token = authHeader[7:]
					}
					c.Request().Header.SetCookie("access_token", token)
				}
				return c.Next()
			})
		}),

		// Operational Routes (Swagger UI + Pluggable Storage)
		fx.Invoke(func(
			app *gofiber.App,
			storageSvc storage.Service,
			auth *middleware.AuthorizationMiddleware,
			appConfig *internalConfig.InternalAppConfig,
		) {
			// 1. Swagger Documentation Routes (development only)
			environment := strings.ToLower(strings.TrimSpace(appConfig.Environment))
			if environment == "dev" || environment == "development" {
				redirectToSwagger := func(c gofiber.Ctx) error {
					return c.Redirect().To("/api/swagger/index.html")
				}
				app.Get("/swagger", redirectToSwagger)
				app.Get("/swagger/", redirectToSwagger)
				app.Get("/api/swagger", redirectToSwagger)
				app.Get("/api/swagger/", redirectToSwagger)

				// Serve embedded post-processed OpenAPI spec (docs/embed.go)
				servePatchedSwagger := func(c gofiber.Ctx) error {
					c.Set("Content-Type", "application/json; charset=utf-8")
					return c.Send(docs.PatchedSwagger)
				}
				app.Get("/swagger/doc.json", servePatchedSwagger)
				app.Get("/api/swagger/doc.json", servePatchedSwagger)

				swaggerHandler := swaggo.New(swaggo.Config{
					Title:                    "Carbonara API Documentation",
					URL:                      "/api/swagger/doc.json",
					DeepLinking:              true,
					DisplayOperationId:       false,
					DefaultModelsExpandDepth: -1,
					DefaultModelExpandDepth:  -1,
					DefaultModelRendering:    "example",
					DisplayRequestDuration:   true,
					DocExpansion:             "none",
					Filter:                   swaggo.FilterConfig{Enabled: true},
					ShowExtensions:           true,
					ShowCommonExtensions:     true,
					TryItOutEnabled:          false,
					RequestSnippetsEnabled:   true,
					ShowMutatedRequest:       true,
					PersistAuthorization:     true,
					SyntaxHighlight:          &swaggo.SyntaxHighlightConfig{Activate: true, Theme: "obsidian"},
				})

				app.Get("/swagger/*", swaggerHandler)
				app.Get("/api/swagger/*", swaggerHandler)
			}

			// 2. Static & Generic Storage Routes
			app.Use("/storage/uploads", static.New("./storage/uploads", static.Config{Browse: false, CacheDuration: -1}))
			app.Use("/storage/default", static.New("./storage/default", static.Config{Browse: false, CacheDuration: -1}))

			app.Post("/storage/upload", auth.Authenticate(), func(c gofiber.Ctx) error {
				actor, err := helper.ExtractActorContext(c)
				if err != nil {
					return helper.SendError(c, err)
				}

				file, err := c.FormFile("file")
				if err != nil {
					return helper.SendError(c, apperrors.BadRequest("file wajib diunggah (form-data: 'file')"))
				}

				folder := strings.TrimSpace(c.FormValue("folder"))
				if folder == "" {
					folder = "general"
				}

				allowedFolders := map[string]bool{
					"general":   true,
					"documents": true,
					"uploads":   true,
				}
				if !allowedFolders[folder] {
					folder = "general"
				}

				f, err := file.Open()
				if err != nil {
					return helper.SendError(c, apperrors.BadRequest("gagal membaca file"))
				}
				defer f.Close()

				fileBytes, err := io.ReadAll(f)
				if err != nil {
					return helper.SendError(c, apperrors.BadRequest("gagal membaca isi file"))
				}

				mimeType := http.DetectContentType(fileBytes)
				resourceType := storage.DetectResourceType(mimeType)

				result, err := storageSvc.Upload(c.Context(), storage.UploadInput{
					Folder:       folder,
					ResourceType: resourceType,
					UserID:       actor.UserID.String(),
					FileName:     file.Filename,
				}, bytes.NewReader(fileBytes))
				if err != nil {
					return helper.SendError(c, apperrors.InternalServerError("gagal mengunggah berkas").WithWrappedError(err))
				}

				return helper.SendSuccess(c, gofiber.Map{
					"file_key": result.FileKey,
					"file_url": storageSvc.GetURL(result.FileKey),
				}, "Berkas berhasil diunggah")
			})

			app.Get("/storage/*", func(c gofiber.Ctx) error {
				relPath := c.Params("*")
				if relPath == "" {
					return c.SendStatus(gofiber.StatusNotFound)
				}

				cleanRelPath := filepath.Clean(relPath)
				if strings.HasPrefix(cleanRelPath, "uploads/") || strings.HasPrefix(cleanRelPath, "default/") {
					return c.Next()
				}

				uploadPath := filepath.Join("./storage/uploads", cleanRelPath)
				if fileExists(uploadPath) {
					return c.SendFile(uploadPath)
				}

				defaultPath := filepath.Join("./storage/default", cleanRelPath)
				if fileExists(defaultPath) {
					return c.SendFile(defaultPath)
				}

				return c.Status(gofiber.StatusNotFound).JSON(gofiber.Map{
					"message": "File tidak ditemukan",
				})
			})
		}),
	).Run()

	return nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}
