// Package storage — GCSStorage implements the Service interface using
// Google Cloud Storage.
//
// This provider requires the Google Cloud Storage client dependency.
// Install: go get cloud.google.com/go/storage

package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

// ---------------------------------------------------------------------------
// GCSStorage Implementation
// ---------------------------------------------------------------------------

// GCSStorage implements Service using Google Cloud Storage.
type GCSStorage struct {
	config     *Config
	client     *storage.Client
	bucket     string
	bucketURL  string
	maxSize    int64
	allowTypes map[string]bool
}

// NewGCSStorage creates a new GCS-backed storage service.
func NewGCSStorage(cfg *Config) *GCSStorage {
	gcsCfg := cfg.GCS

	ctx := context.Background()

	// Build client options
	var opts []option.ClientOption
	if gcsCfg.CredentialsFile != "" {
		opts = append(opts, option.WithCredentialsFile(gcsCfg.CredentialsFile))
	}
	// If no credentials file is specified, the client uses
	// Application Default Credentials (ADC) automatically.

	client, err := storage.NewClient(ctx, opts...)
	if err != nil {
		panic(fmt.Sprintf("failed to create GCS client: %v", err))
	}

	return &GCSStorage{
		config:     cfg,
		client:     client,
		bucket:     gcsCfg.Bucket,
		bucketURL:  fmt.Sprintf("https://storage.googleapis.com/%s", gcsCfg.Bucket),
		maxSize:    cfg.MaxFileSize,
		allowTypes: cfg.AllowedTypes,
	}
}

// Upload stores a file in GCS with the same directory structure as local storage.
func (g *GCSStorage) Upload(ctx context.Context, input UploadInput, reader io.Reader) (*UploadResult, error) {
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

	// Sanitise folder path
	input.Folder = filepath.Clean(input.Folder)
	input.Folder = strings.ReplaceAll(input.Folder, "..", "")
	input.Folder = strings.Trim(input.Folder, "/\\")

	// Build the object name
	now := time.Now()
	fileName := buildFileName(input.UserID, input.FileName, now.UnixNano())

	objectName := strings.Join([]string{
		input.Folder,
		fmt.Sprintf("%d", now.Year()),
		fmt.Sprintf("%02d", now.Month()),
		fmt.Sprintf("%02d", now.Day()),
		fileName,
	}, "/")

	// Detect content type
	buf := make([]byte, 512)
	n, _ := io.ReadFull(reader, buf)
	contentType := http.DetectContentType(buf[:n])
	var body io.Reader = io.MultiReader(bytes.NewReader(buf[:n]), reader)

	// Upload to GCS
	obj := g.client.Bucket(g.bucket).Object(objectName)
	writer := obj.NewWriter(ctx)
	writer.ContentType = contentType

	if _, err := io.Copy(writer, body); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("gagal mengunggah ke GCS: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("gagal menyelesaikan upload GCS: %w", err)
	}

	return &UploadResult{FileKey: objectName, PublicID: objectName}, nil
}

// Delete removes a file from GCS.
func (g *GCSStorage) Delete(fileKey string) error {
	if fileKey == "" {
		return fmt.Errorf("file key tidak boleh kosong")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	obj := g.client.Bucket(g.bucket).Object(fileKey)
	if err := obj.Delete(ctx); err != nil {
		// GCS returns a 404 if the object doesn't exist — treat as success
		if err == storage.ErrObjectNotExist {
			return nil
		}
		return fmt.Errorf("gagal menghapus dari GCS: %w", err)
	}

	return nil
}

// GetURL returns the public URL for a file in GCS.
func (g *GCSStorage) GetURL(fileKey string) string {
	if fileKey == "" {
		return ""
	}
	normalised := strings.ReplaceAll(fileKey, "\\", "/")
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(g.bucketURL, "/"), normalised)
}

// GetPhotoURL is a backward-compatible alias for GetURL.
func (g *GCSStorage) GetPhotoURL(fileKey string) string {
	return g.GetURL(fileKey)
}

// Destroy is an alias for Delete (backward compatibility).
func (g *GCSStorage) Destroy(_ context.Context, fileKey string, _ FileType) error {
	return g.Delete(fileKey)
}

// ValidateFile checks if the uploaded file meets size and MIME type requirements.
func (g *GCSStorage) ValidateFile(file *multipart.FileHeader) error {
	return ValidateFileCommon(file, g.maxSize, g.allowTypes)
}
