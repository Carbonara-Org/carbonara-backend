package storage

import (
	"fmt"

	"go.uber.org/fx"
)

// Module provides the storage service to the application via dependency injection.
//
// It automatically selects the correct backend based on the Config.Provider field:
//   - "local" → LocalStorage (default)
//   - "s3"    → S3Storage
//   - "gcs"   → GCSStorage
//   - "azure" → AzureStorage
//
// All providers implement the same Service interface, so switching backends
// requires only a config change — no code changes in handlers or usecases.
var Module = fx.Options(
	fx.Provide(
		// Create the correct Service implementation based on config
		fx.Annotate(
			NewProvider,
			fx.As(new(Service)),
		),
		// Provide Manager wrapping the Service
		NewManager,
	),
)

// NewProvider is a factory that creates the correct storage Service
// based on the Config.Provider field.
//
// Supported providers:
//   - "local" (default) — local filesystem
//   - "s3"              — Amazon S3 or S3-compatible
//   - "gcs"             — Google Cloud Storage
//   - "azure"           — Microsoft Azure Blob Storage
func NewProvider(cfg *Config) Service {
	// Apply defaults
	if cfg.Provider == "" {
		cfg.Provider = ProviderLocal
	}
	if cfg.MaxFileSize == 0 {
		cfg.MaxFileSize = DefaultMaxFileSize
	}
	if cfg.AllowedTypes == nil {
		cfg.AllowedTypes = DefaultAllowedTypes
	}

	switch cfg.Provider {
	case ProviderS3:
		return NewS3Storage(cfg)
	case ProviderGCS:
		return NewGCSStorage(cfg)
	case ProviderAzure:
		return NewAzureStorage(cfg)
	case ProviderCloudinary:
		return NewCloudinaryStorage(cfg)
	case ProviderLocal, "":
		return NewLocalStorage(*cfg)
	default:
		// Unknown provider — fall back to local with a warning
		fmt.Printf("[storage] unknown provider %q, falling back to local\n", cfg.Provider)
		return NewLocalStorage(*cfg)
	}
}

// NewStorageService creates and configures the storage manager.
// This is a convenience constructor for non-Fx usage.
func NewStorageService(cfg *Config) *Manager {
	return NewManager(NewProvider(cfg))
}
