// Package storage — CloudinaryStorage implements the Service interface using
// Cloudinary (cloud-based image/video management with CDN delivery).
//
// Cloudinary handles file storage, transformations, and CDN distribution.
// Files are uploaded as "raw" resources for non-image files (PDF, DOC, etc.)
// and as "image" resources for images (enables on-the-fly transformations).
//
// Install: go get github.com/cloudinary/cloudinary-go/v2
package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// ---------------------------------------------------------------------------
// CloudinaryStorage Implementation
// ---------------------------------------------------------------------------

// CloudinaryStorage implements Service using Cloudinary.
type CloudinaryStorage struct {
	cld        *cloudinary.Cloudinary
	config     *Config
	folder     string
	maxSize    int64
	allowTypes map[string]bool
}

// NewCloudinaryStorage creates a new Cloudinary-backed storage service.
//
// It connects to Cloudinary using the credentials in CloudinaryConfig.
// The CloudName, APIKey, and APISecret are required.
func NewCloudinaryStorage(cfg *Config) *CloudinaryStorage {
	cloudCfg := cfg.Cloudinary

	// Validate required credentials
	if cloudCfg.CloudName == "" || cloudCfg.APIKey == "" || cloudCfg.APISecret == "" {
		panic("[storage] cloudinary: cloud_name, api_key, and api_secret are required")
	}

	// Build Cloudinary URL: cloudinary://<api_key>:<api_secret>@<cloud_name>
	cldURL := fmt.Sprintf("cloudinary://%s:%s@%s",
		cloudCfg.APIKey,
		cloudCfg.APISecret,
		cloudCfg.CloudName,
	)

	cld, err := cloudinary.NewFromURL(cldURL)
	if err != nil {
		panic(fmt.Sprintf("[storage] cloudinary: failed to initialize: %v", err))
	}

	// Set the default folder on Cloudinary
	folder := cloudCfg.Folder
	if folder == "" {
		folder = "carbonara/uploads"
	}

	return &CloudinaryStorage{
		cld:        cld,
		config:     cfg,
		folder:     folder,
		maxSize:    cfg.MaxFileSize,
		allowTypes: cfg.AllowedTypes,
	}
}

// Upload stores a file on Cloudinary.
//
// Cloudinary organises files by the "folder" parameter in the upload call.
// The public_id is used as the FileKey and stored in the database.
//
// For images: uploaded as "image" resource type (enables transformations).
// For documents: uploaded as "raw" resource type (PDF, DOC, XLS, etc.).
//
// FileKey format: <folder>/<year>/<month>/<day>/<timestamp>_<userID>_<filename>
// (without the file extension, as Cloudinary manages format internally)
func (cs *CloudinaryStorage) Upload(ctx context.Context, input UploadInput, reader io.Reader) (*UploadResult, error) {
	// --- Apply defaults ---
	if input.Folder == "" {
		input.Folder = "uploads"
	}
	if input.FileType == "" {
		input.FileType = input.ResourceType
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

	// --- Sanitise folder path ---
	input.Folder = filepath.Clean(input.Folder)
	input.Folder = strings.ReplaceAll(input.Folder, "..", "")
	input.Folder = strings.Trim(input.Folder, "/\\")

	// --- Build the Cloudinary public_id ---
	now := time.Now()
	fileName := buildFileName(input.UserID, input.FileName, now.UnixNano())

	// Full public_id: <base_folder>/<folder>/<year>/<month>/<day>/<filename>
	publicID := strings.Join([]string{
		cs.folder,
		input.Folder,
		fmt.Sprintf("%d", now.Year()),
		fmt.Sprintf("%02d", now.Month()),
		fmt.Sprintf("%02d", now.Day()),
		fileName,
	}, "/")

	// --- Determine resource type ---
	// Cloudinary uses different resource types for different file categories:
	//   - "image"  → JPEG, PNG, GIF, WebP (supports transformations)
	//   - "raw"    → PDF, DOC, XLS, ZIP, etc. (stored as-is)
	resourceType := determineCloudinaryResourceType(input.FileType)

	// --- Upload to Cloudinary ---
	uploadParams := uploader.UploadParams{
		PublicID:       publicID,
		ResourceType:   resourceType,
		UniqueFilename: api.Bool(true),
	}

	// If the cloudinary config specifies allowed formats, apply them
	if len(cs.config.Cloudinary.AllowedFormats) > 0 {
		uploadParams.AllowedFormats = cs.config.Cloudinary.AllowedFormats
	}

	// Perform the upload — Cloudinary SDK accepts io.Reader as the file parameter
	result, err := cs.cld.Upload.Upload(ctx, reader, uploadParams)
	if err != nil {
		return nil, fmt.Errorf("gagal mengunggah ke Cloudinary: %w", err)
	}

	// The FileKey is the public_id WITHOUT the folder prefix,
	// so it matches what GetURL expects.
	fileKey := strings.TrimPrefix(result.PublicID, cs.folder+"/")

	return &UploadResult{
		FileKey:  fileKey,
		PublicID: fileKey,
	}, nil
}

// Delete removes a file from Cloudinary by its public_id.
//
// Cloudinary requires the full public_id (including folder) and the
// resource_type to delete a file.
func (cs *CloudinaryStorage) Delete(fileKey string) error {
	if fileKey == "" {
		return fmt.Errorf("file key tidak boleh kosong")
	}

	// Reconstruct the full Cloudinary public_id
	fullPublicID := cs.folder + "/" + fileKey

	// Try deleting as "image" first (most common), then as "raw"
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Attempt image delete
	_, err := cs.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID:     fullPublicID,
		ResourceType: "image",
	})
	if err == nil {
		return nil
	}

	// Attempt raw delete
	_, err = cs.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID:     fullPublicID,
		ResourceType: "raw",
	})
	if err != nil {
		// Cloudinary may return "not found" — treat as success
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "Invalid") {
			return nil
		}
		return fmt.Errorf("gagal menghapus dari Cloudinary: %w", err)
	}

	return nil
}

// GetURL returns the full public URL for a file on Cloudinary.
//
// Cloudinary URL format:
//   - Images: https://res.cloudinary.com/<cloud_name>/image/upload/<public_id>.<format>
//   - Raw:    https://res.cloudinary.com/<cloud_name>/raw/upload/<public_id>
//
// If a custom BaseURL is configured (e.g. a custom domain or CDN), it is used instead.
func (cs *CloudinaryStorage) GetURL(fileKey string) string {
	if fileKey == "" {
		return ""
	}

	// If a custom BaseURL is set (e.g. custom CDN domain), use it
	if cs.config.BaseURL != "" {
		normalised := strings.ReplaceAll(fileKey, "\\", "/")
		return fmt.Sprintf("%s/%s", strings.TrimSuffix(cs.config.BaseURL, "/"), normalised)
	}

	// Build the default Cloudinary URL
	fullPublicID := cs.folder + "/" + fileKey
	ext := strings.ToLower(filepath.Ext(fileKey))

	// For images, Cloudinary manages the format internally
	if isImageExtension(ext) {
		publicIDWithoutExt := strings.TrimSuffix(fullPublicID, ext)
		return fmt.Sprintf("https://res.cloudinary.com/%s/image/upload/%s%s",
			cs.config.Cloudinary.CloudName, publicIDWithoutExt, ext)
	}

	// Raw files keep the full path
	return fmt.Sprintf("https://res.cloudinary.com/%s/raw/upload/%s",
		cs.config.Cloudinary.CloudName, fullPublicID)
}

// ValidateFile checks if the uploaded file meets size and MIME type requirements.
func (cs *CloudinaryStorage) ValidateFile(file *multipart.FileHeader) error {
	return ValidateFileCommon(file, cs.maxSize, cs.allowTypes)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// determineCloudinaryResourceType returns the Cloudinary resource type
// for the given FileType.
func determineCloudinaryResourceType(ft FileType) string {
	switch ft {
	case FileTypeImage:
		return "image"
	default:
		return "raw"
	}
}

// isImageExtension checks if a file extension represents an image.
func isImageExtension(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp", ".tiff":
		return true
	default:
		return false
	}
}

// GetPhotoURL is a backward-compatible alias for GetURL.
func (cs *CloudinaryStorage) GetPhotoURL(fileKey string) string {
	return cs.GetURL(fileKey)
}

// Destroy is an alias for Delete (backward compatibility).
func (cs *CloudinaryStorage) Destroy(_ context.Context, fileKey string, _ FileType) error {
	return cs.Delete(fileKey)
}
