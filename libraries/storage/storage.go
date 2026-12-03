// Package storage provides a pluggable file storage service for the application.
//
// It supports multiple storage backends:
//   - Local filesystem (default, zero-dependency)
//   - Amazon S3 / S3-compatible (MinIO, DigitalOcean Spaces, etc.)
//   - Google Cloud Storage
//   - Microsoft Azure Blob Storage
//
// All backends implement the same Service interface, so switching between
// them requires only a config change — no code changes in handlers or usecases.
//
// Storage structure on local/organized backends: <folder>/<year>/<month>/<day>/<filename>
//
// Usage:
//
//	storageSvc := storage.NewLocalStorage(storage.Config{
//	    BaseURL:     "http://localhost:8080",
//	    StoragePath: "storage/uploads",
//	    MaxFileSize: 10 * 1024 * 1024, // 10 MB
//	})
//
//	result, err := storageSvc.Upload(ctx, storage.UploadInput{
//	    Folder:   "documents",
//	    UserID:   userID,
//	    FileName: "report.pdf",
//	}, fileReader)
package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Constants & Defaults
// ---------------------------------------------------------------------------

var (
	// DefaultMaxFileSize is the maximum allowed file size (10 MB).
	DefaultMaxFileSize int64 = 10 * 1024 * 1024

	// DefaultAllowedTypes defines MIME types accepted by default.
	// Covers common image formats and document types.
	DefaultAllowedTypes = map[string]bool{
		// Images
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,

		// Documents
		"application/pdf":    true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/vnd.ms-excel": true,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         true,
		"application/vnd.ms-powerpoint":                                             true,
		"application/vnd.openxmlformats-officedocument.presentationml.presentation": true,

		// Text & Archives
		"text/plain":       true,
		"text/csv":         true,
		"application/json": true,
		"application/zip":  true,
	}
)

// ---------------------------------------------------------------------------
// Configuration
// ---------------------------------------------------------------------------

// Provider identifies which storage backend to use.
type Provider string

const (
	// ProviderLocal stores files on the local filesystem.
	ProviderLocal Provider = "local"

	// ProviderS3 stores files on Amazon S3 or S3-compatible services
	// (MinIO, DigitalOcean Spaces, Cloudflare R2, etc.).
	ProviderS3 Provider = "s3"

	// ProviderGCS stores files on Google Cloud Storage.
	ProviderGCS Provider = "gcs"

	// ProviderAzure stores files on Microsoft Azure Blob Storage.
	ProviderAzure Provider = "azure"

	// ProviderCloudinary stores files on Cloudinary (CDN + media management).
	ProviderCloudinary Provider = "cloudinary"
)

// Config holds the unified configuration for all storage providers.
//
// The Provider field determines which backend is used. Each backend has its
// own sub-configuration (S3Config, GCSConfig, AzureConfig). The BaseURL and
// MaxFileSize/AllowedTypes fields are shared across all providers.
type Config struct {
	// Provider selects the storage backend. Defaults to "local".
	// Supported values: "local", "s3", "gcs", "azure"
	Provider Provider `config:"storage_provider"`

	// BaseURL is the public base URL used when generating file URLs.
	// For local storage: "http://localhost:8080"
	// For S3: bucket URL or CloudFront distribution, e.g. "https://mybucket.s3.amazonaws.com"
	// For GCS: "https://storage.googleapis.com/mybucket"
	// For Azure: "https://myaccount.blob.core.windows.net/mycontainer"
	BaseURL string `config:"storage_base_url"`

	// MaxFileSize is the maximum allowed file size in bytes.
	// Defaults to DefaultMaxFileSize (10 MB) if not set.
	MaxFileSize int64 `config:"storage_max_file_size"`

	// AllowedTypes is a map of MIME types accepted for upload.
	// Defaults to DefaultAllowedTypes if not set.
	AllowedTypes map[string]bool `config:"-"`

	// --- Local storage options ---

	// StoragePath is the root directory on disk (local provider only).
	// All uploads will be placed under this path in <year>/<month>/<day> subdirs.
	// Defaults to "storage/uploads" if empty.
	StoragePath string `config:"storage_path"`

	// --- Cloud provider configs ---

	// S3 holds configuration for Amazon S3 / S3-compatible providers.
	S3 S3Config `config:",squash"`

	// GCS holds configuration for Google Cloud Storage.
	GCS GCSConfig `config:",squash"`

	// Azure holds configuration for Microsoft Azure Blob Storage.
	Azure AzureConfig `config:",squash"`

	// Cloudinary holds configuration for Cloudinary media management.
	Cloudinary CloudinaryConfig `config:",squash"`
}

// S3Config holds configuration for Amazon S3 or S3-compatible storage.
//
// Compatible with: AWS S3, MinIO, DigitalOcean Spaces, Cloudflare R2,
// Backblaze B2, Wasabi, etc.
type S3Config struct {
	// Region is the AWS region (e.g. "us-east-1", "ap-southeast-3").
	Region string `config:"s3_region"`

	// Bucket is the S3 bucket name.
	Bucket string `config:"s3_bucket"`

	// AccessKey is the AWS access key ID.
	// For IAM roles on EC2/ECS, this can be left empty.
	AccessKey string `config:"s3_access_key"`

	// SecretKey is the AWS secret access key.
	SecretKey string `config:"s3_secret_key"`

	// Endpoint overrides the default AWS S3 endpoint.
	// Use this for S3-compatible services:
	//   - MinIO:   "http://localhost:9000"
	//   - Spaces:  "https://<region>.digitaloceanspaces.com"
	//   - R2:      "https://<account_id>.r2.cloudflarestorage.com"
	// Leave empty for AWS S3.
	Endpoint string `config:"s3_endpoint"`

	// UsePathStyle forces path-style URLs (required for MinIO).
	// AWS S3 uses virtual-hosted style by default: https://bucket.s3.amazonaws.com/key
	// MinIO uses path style:                   https://minio-host:9000/bucket/key
	UsePathStyle bool `config:"s3_use_path_style"`
}

// GCSConfig holds configuration for Google Cloud Storage.
type GCSConfig struct {
	// ProjectID is the Google Cloud project ID.
	ProjectID string `config:"gcs_project_id"`

	// Bucket is the GCS bucket name.
	Bucket string `config:"gcs_bucket"`

	// CredentialsFile is the path to the service account JSON key file.
	// If empty, uses Application Default Credentials (ADC).
	// See: https://cloud.google.com/docs/authentication/application-default-credentials
	CredentialsFile string `config:"gcs_credentials_file"`
}

// AzureConfig holds configuration for Microsoft Azure Blob Storage.
type AzureConfig struct {
	// AccountName is the Azure Storage account name.
	AccountName string `config:"azure_account_name"`

	// AccountKey is the Azure Storage account key.
	// If empty, uses Azure DefaultAzureCredential.
	AccountKey string `config:"azure_account_key"`

	// Container is the blob container name.
	Container string `config:"azure_container"`

	// Endpoint overrides the default Azure Blob endpoint.
	// Defaults to "https://<account_name>.blob.core.windows.net".
	Endpoint string `config:"azure_endpoint"`
}

// CloudinaryConfig holds configuration for Cloudinary media management.
//
// Cloudinary is a cloud-based image and video management service that provides
// CDN delivery, on-the-fly transformations, and automatic format optimization.
// See: https://cloudinary.com/documentation
//
// FileKey in Cloudinary is the public_id (e.g. "profile/2026/06/26/abc123_photo").
// The full URL is: https://<cloud_name>/image/upload/<public_id>.<format>
type CloudinaryConfig struct {
	// CloudName is your Cloudinary cloud name (found in the dashboard).
	// Example: "demo" or "my-app"
	CloudName string `config:"cloudinary_cloud_name"`

	// APIKey is your Cloudinary API key.
	APIKey string `config:"cloudinary_api_key"`

	// APISecret is your Cloudinary API secret.
	// WARNING: Keep this secret! Do not expose it in client-side code.
	APISecret string `config:"cloudinary_api_secret"`

	// Folder is the default upload folder on Cloudinary.
	// Example: "carbonara/uploads"
	// Files will be stored as: <folder>/<year>/<month>/<day>/<filename>
	Folder string `config:"cloudinary_folder"`

	// UploadPreset is the unsigned upload preset name (optional).
	// Required only if using unsigned uploads from the client side.
	// Leave empty for server-side (signed) uploads.
	UploadPreset string `config:"cloudinary_upload_preset"`

	// AllowedFormats restricts which file formats Cloudinary accepts.
	// If empty, all formats supported by Cloudinary are allowed.
	// Example: []string{"jpg", "png", "pdf", "docx"}
	AllowedFormats []string `config:"cloudinary_allowed_formats"`
}

// ---------------------------------------------------------------------------
// File Type Classification
// ---------------------------------------------------------------------------

// FileType represents a high-level classification of a stored file.
type FileType string

const (
	// FileTypeImage represents image files (JPEG, PNG, GIF, WebP, etc.)
	FileTypeImage FileType = "image"

	// FileTypeDocument represents document files (PDF, DOC, XLS, etc.)
	FileTypeDocument FileType = "document"
)

// ResourceType is a backward-compatible alias for FileType.
// Deprecated: Use FileType instead.
type ResourceType = FileType

// ResourceTypeImage is a backward-compatible alias for FileTypeImage.
// Deprecated: Use FileTypeImage instead.
const ResourceTypeImage = FileTypeImage

// DetectFileType determines the FileType from a MIME type string.
// Returns FileTypeDocument for unknown MIME types (safe default).
func DetectFileType(mimeType string) FileType {
	if strings.HasPrefix(mimeType, "image/") {
		return FileTypeImage
	}
	return FileTypeDocument
}

// DetectResourceType is a backward-compatible alias for DetectFileType.
// Deprecated: Use DetectFileType instead.
func DetectResourceType(mimeType string) FileType {
	return DetectFileType(mimeType)
}

// ---------------------------------------------------------------------------
// Upload / Delete Types
// ---------------------------------------------------------------------------

// UploadInput contains the parameters needed to upload a file.
type UploadInput struct {
	// Folder is the top-level directory within StoragePath.
	// Example: "profile", "documents", "receipts".
	// Defaults to "uploads" if empty.
	Folder string

	// FileType classifies the uploaded file (image, document).
	// Defaults to FileTypeImage if empty.
	FileType FileType

	// UserID is the UUID of the user uploading the file. Required.
	UserID string

	// FileName is the original filename (with extension).
	// Example: "profile.jpg", "report.pdf".
	// If empty, a default name is generated based on FileType.
	FileName string

	// ResourceType is a backward-compatible alias for FileType.
	// Deprecated: Use FileType instead.
	ResourceType ResourceType
}

// UploadResult holds the result of a successful upload.
type UploadResult struct {
	// FileKey is the relative path to the stored file, used as the database
	// reference. Example: "profile/2026/06/26/1719400000_uuid_photo.jpg"
	FileKey string

	// PublicID is a backward-compatible alias for FileKey.
	// Deprecated: Use FileKey instead.
	PublicID string
}

// ---------------------------------------------------------------------------
// Service Interface
// ---------------------------------------------------------------------------

// Service defines the interface for file storage operations.
// Implementations can target local filesystem, S3, GCS, etc.
type Service interface {
	// Upload stores a file and returns its FileKey.
	Upload(ctx context.Context, input UploadInput, reader io.Reader) (*UploadResult, error)

	// Delete removes a file by its FileKey.
	// Safe to call even if the file doesn't exist.
	Delete(fileKey string) error

	// GetURL returns the full public URL for a stored file.
	GetURL(fileKey string) string

	// GetPhotoURL is a backward-compatible alias for GetURL.
	// Deprecated: Use GetURL instead.
	GetPhotoURL(fileKey string) string

	// Destroy removes a file (alias for Delete, kept for backward compatibility).
	Destroy(ctx context.Context, fileKey string, fileType FileType) error

	// ValidateFile checks whether a multipart file meets size and MIME type requirements.
	ValidateFile(file *multipart.FileHeader) error
}

// ---------------------------------------------------------------------------
// LocalStorage Implementation
// ---------------------------------------------------------------------------

// LocalStorage implements Service using the local filesystem.
type LocalStorage struct {
	config Config
}

// NewLocalStorage creates a new LocalStorage instance.
// It ensures the base storage directory exists.
func NewLocalStorage(cfg Config) *LocalStorage {
	// Apply defaults
	if cfg.MaxFileSize == 0 {
		cfg.MaxFileSize = DefaultMaxFileSize
	}
	if cfg.AllowedTypes == nil {
		cfg.AllowedTypes = DefaultAllowedTypes
	}
	if cfg.StoragePath == "" {
		cfg.StoragePath = "storage/uploads"
	}

	// Ensure the root storage directory exists
	_ = os.MkdirAll(cfg.StoragePath, os.ModePerm)

	return &LocalStorage{config: cfg}
}

// ---------------------------------------------------------------------------
// ValidateFile
// ---------------------------------------------------------------------------

// ValidateFile checks if the uploaded file meets the size and MIME type requirements.
// Delegates to the shared ValidateFileCommon helper used by all providers.
func (ls *LocalStorage) ValidateFile(file *multipart.FileHeader) error {
	return ValidateFileCommon(file, ls.config.MaxFileSize, ls.config.AllowedTypes)
}

// ---------------------------------------------------------------------------
// Upload
// ---------------------------------------------------------------------------

// Upload stores a file on disk with an organised directory structure.
//
// Directory layout: <StoragePath>/<folder>/<year>/<month>/<day>/<timestamp>_<userID>_<filename>
// Example: storage/uploads/profile/2026/06/26/1719400000000000000_abc123_photo.jpg
//
// The function is safe for concurrent use.
func (ls *LocalStorage) Upload(ctx context.Context, input UploadInput, reader io.Reader) (*UploadResult, error) {
	// --- Apply defaults ---
	if input.Folder == "" {
		input.Folder = "uploads"
	}
	if input.FileType == "" {
		input.FileType = input.ResourceType // backward compat: support deprecated field
	}
	if input.FileType == "" {
		input.FileType = FileTypeImage
	}
	if input.UserID == "" {
		return nil, fmt.Errorf("id pengguna wajib diisi")
	}
	if input.FileName == "" {
		input.FileName = fmt.Sprintf("file%s", extensionForFileType(input.FileType))
	}

	// Append extension if the filename has none
	if filepath.Ext(input.FileName) == "" {
		input.FileName += extensionForFileType(input.FileType)
	}

	// --- Sanitise folder path ---
	// Remove any directory traversal attempts (e.g. "../") and whitespace
	input.Folder = filepath.Clean(input.Folder)
	input.Folder = strings.ReplaceAll(input.Folder, "..", "")
	input.Folder = strings.Trim(input.Folder, "/\\")

	// --- Build the relative file key ---
	// Structure: folder/year/month/day/<timestamp>_<userID>_<filename>
	now := time.Now()
	fileName := buildFileName(input.UserID, input.FileName, now.UnixNano())

	fileKey := strings.Join([]string{
		input.Folder,
		fmt.Sprintf("%d", now.Year()),
		fmt.Sprintf("%02d", now.Month()),
		fmt.Sprintf("%02d", now.Day()),
		fileName,
	}, "/")

	// --- Write to disk ---
	destPath := filepath.Join(
		ls.config.StoragePath,
		filepath.FromSlash(fileKey),
	)

	// Create the directory tree (including year/month/day subdirs)
	if err := os.MkdirAll(filepath.Dir(destPath), os.ModePerm); err != nil {
		return nil, fmt.Errorf("gagal membuat direktori: %w", err)
	}

	// Create and write the file
	dst, err := os.Create(destPath)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, reader); err != nil {
		_ = os.Remove(destPath) // cleanup partial write on failure
		return nil, fmt.Errorf("gagal menulis file: %w", err)
	}

	// Return both FileKey (canonical) and PublicID (backward compat)
	return &UploadResult{
		FileKey:  fileKey,
		PublicID: fileKey,
	}, nil
}

// ---------------------------------------------------------------------------
// Delete
// ---------------------------------------------------------------------------

// Delete removes a file from local storage by its FileKey.
//
// On Windows, files served by Fiber's Static handler (http.ServeFile) may be
// locked while being streamed to a client. To handle this gracefully:
//
//  1. Try os.Remove directly — works if the file is not locked.
//  2. If locked, os.Rename to a temporary ".delete" suffix — rename is a
//     metadata-only operation on NTFS, so it succeeds even while the file
//     is open for reading.
//  3. Retry os.Remove on the renamed file with exponential backoff (up to 10 attempts).
//  4. As a last resort, schedule a background goroutine to clean up.
//
// Delete always returns nil if the file is already gone — it is safe to call
// multiple times.
func (ls *LocalStorage) Delete(fileKey string) error {
	if fileKey == "" {
		return fmt.Errorf("file key tidak boleh kosong")
	}

	// Build the absolute path and validate it's inside the storage directory
	absPath, err := ls.resolveAbsolute(fileKey)
	if err != nil {
		return err
	}

	// Fast path: file already gone or deleted successfully
	if err := os.Remove(absPath); err == nil || os.IsNotExist(err) {
		ls.cleanupEmptyDirs(filepath.Dir(absPath))
		return nil
	}

	// Windows workaround: rename first (succeeds even if file is open for read),
	// then retry delete on the renamed file.
	tempPath := absPath + fmt.Sprintf(".%d.delete", time.Now().UnixNano())
	if err := os.Rename(absPath, tempPath); err != nil {
		// Cannot rename either — schedule background cleanup and give up
		go ls.backgroundCleanup(absPath)
		return nil
	}

	// Retry delete with increasing delays (50ms → 500ms)
	for attempt := 0; attempt < 10; attempt++ {
		time.Sleep(time.Duration(50*(attempt+1)) * time.Millisecond)
		if err := os.Remove(tempPath); err == nil || os.IsNotExist(err) {
			ls.cleanupEmptyDirs(filepath.Dir(absPath))
			return nil
		}
	}

	// All retries exhausted — fallback to background cleanup
	go ls.backgroundCleanup(tempPath)
	return nil
}

// cleanupEmptyDirs walks up from the given directory to the storage root,
// removing empty directories along the way. Stops at the storage root
// to never delete the top-level folder.
func (ls *LocalStorage) cleanupEmptyDirs(dir string) {
	absStorage, err := filepath.Abs(ls.config.StoragePath)
	if err != nil {
		return
	}

	// Don't clean up the storage root itself
	if dir == absStorage {
		return
	}

	// Check if directory is empty and remove it
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) > 0 {
		return
	}

	// Remove the empty directory
	if err := os.Remove(dir); err == nil {
		// Recursively clean up parent directories
		ls.cleanupEmptyDirs(filepath.Dir(dir))
	}
}

// backgroundCleanup attempts to delete a file in a background goroutine
// with progressively longer delays (500ms → ~15s total).
// Used as a last-resort fallback when the file is still locked.
func (ls *LocalStorage) backgroundCleanup(path string) {
	for attempt := 0; attempt < 30; attempt++ {
		time.Sleep(time.Duration(500*(attempt+1)) * time.Millisecond)
		if err := os.Remove(path); err == nil || os.IsNotExist(err) {
			return
		}
	}
}

// ---------------------------------------------------------------------------
// URL Generation
// ---------------------------------------------------------------------------

// GetURL returns the full public URL for a stored file.
// Example: "http://localhost:8080/storage/profile/2026/06/26/file.jpg"
func (ls *LocalStorage) GetURL(fileKey string) string {
	if fileKey == "" {
		return ""
	}
	// Normalise to forward slashes for URLs (Windows uses backslashes)
	normalised := strings.ReplaceAll(fileKey, "\\", "/")
	baseURL := strings.TrimSuffix(ls.config.BaseURL, "/")
	return fmt.Sprintf("%s/storage/%s", baseURL, normalised)
}

// GetPhotoURL is a backward-compatible alias for GetURL.
// Deprecated: Use GetURL instead.
func (ls *LocalStorage) GetPhotoURL(fileKey string) string {
	return ls.GetURL(fileKey)
}

// Destroy removes a file (backward-compatible alias for Delete).
func (ls *LocalStorage) Destroy(_ context.Context, fileKey string, _ FileType) error {
	return ls.Delete(fileKey)
}

// ---------------------------------------------------------------------------
// Internal Helpers
// ---------------------------------------------------------------------------

// resolveAbsolute converts a relative FileKey to an absolute path,
// validates it falls within the configured StoragePath (prevents traversal),
// and returns the clean absolute path.
func (ls *LocalStorage) resolveAbsolute(fileKey string) (string, error) {
	cleanKey := filepath.FromSlash(fileKey)
	filePath := filepath.Join(ls.config.StoragePath, cleanKey)

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return "", fmt.Errorf("path file tidak valid: %w", err)
	}

	absStorage, err := filepath.Abs(ls.config.StoragePath)
	if err != nil {
		return "", fmt.Errorf("path storage tidak valid: %w", err)
	}

	// Security: ensure the resolved path is still inside the storage directory
	if !strings.HasPrefix(absPath, absStorage) {
		return "", fmt.Errorf("path traversal terdeteksi: %s berada di luar root storage", absPath)
	}

	return absPath, nil
}

// buildFileName generates a unique filename: <timestamp>_<userID>_<originalName>
func buildFileName(userID, originalName string, timestamp int64) string {
	ext := filepath.Ext(originalName)
	name := strings.TrimSuffix(originalName, ext)
	name = filepath.Base(name) // strip any path components
	name = strings.ReplaceAll(name, " ", "_")
	return fmt.Sprintf("%d_%s_%s%s", timestamp, userID, name, ext)
}

// extensionForFileType returns the default file extension for a given FileType.
func extensionForFileType(ft FileType) string {
	switch ft {
	case FileTypeImage:
		return ".jpg"
	case FileTypeDocument:
		return ".pdf"
	default:
		return ".bin"
	}
}

// ---------------------------------------------------------------------------
// Manager — Thin wrapper around Service for DI convenience
// ---------------------------------------------------------------------------

// Manager provides a convenient wrapper around Service.
// It is injected via Fx and can be used directly in handlers/usecases.
type Manager struct {
	service Service
}

// NewManager creates a new Manager wrapping the given Service.
func NewManager(service Service) *Manager {
	return &Manager{service: service}
}

// Upload stores a file and returns its FileKey.
func (m *Manager) Upload(ctx context.Context, input UploadInput, reader io.Reader) (*UploadResult, error) {
	return m.service.Upload(ctx, input, reader)
}

// Delete removes a file by its FileKey.
func (m *Manager) Delete(fileKey string) error {
	return m.service.Delete(fileKey)
}

// Destroy removes a file (backward-compatible alias for Delete).
func (m *Manager) Destroy(ctx context.Context, fileKey string, fileType FileType) error {
	return m.service.Destroy(ctx, fileKey, fileType)
}

// GetURL returns the full public URL for a stored file.
func (m *Manager) GetURL(fileKey string) string {
	return m.service.GetURL(fileKey)
}

// GetPhotoURL is a backward-compatible alias for GetURL.
// Deprecated: Use GetURL instead.
func (m *Manager) GetPhotoURL(fileKey string) string {
	return m.service.GetPhotoURL(fileKey)
}

// ValidateFile checks whether a multipart file meets upload requirements.
func (m *Manager) ValidateFile(file *multipart.FileHeader) error {
	return m.service.ValidateFile(file)
}

// ValidatePhoto is a backward-compatible alias for ValidateFile.
// Deprecated: Use ValidateFile instead.
func (m *Manager) ValidatePhoto(file *multipart.FileHeader) error {
	return m.service.ValidateFile(file)
}
