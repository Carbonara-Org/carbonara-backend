// Package storage — S3Storage implements the Service interface using Amazon S3
// or any S3-compatible service (MinIO, DigitalOcean Spaces, Cloudflare R2, etc.)
//
// This provider requires the aws-sdk-go-v2 dependency.
// Install: go get github.com/aws/aws-sdk-go-v2/service/s3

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

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ---------------------------------------------------------------------------
// S3Storage Implementation
// ---------------------------------------------------------------------------

// S3Storage implements Service using Amazon S3 or S3-compatible storage.
type S3Storage struct {
	config     *Config
	client     *s3.Client
	bucket     string
	baseURL    string
	maxSize    int64
	allowTypes map[string]bool
}

// NewS3Storage creates a new S3-backed storage service.
func NewS3Storage(cfg *Config) *S3Storage {
	s3cfg := cfg.S3

	// Build AWS SDK config
	var awsCfg aws.Config

	// Use explicit credentials if provided, otherwise fall back to
	// the default credential chain (env vars, IAM role, etc.)
	if s3cfg.AccessKey != "" && s3cfg.SecretKey != "" {
		awsCfg = aws.Config{
			Region: s3cfg.Region,
			Credentials: credentials.NewStaticCredentialsProvider(
				s3cfg.AccessKey,
				s3cfg.SecretKey,
				"", // session token (optional)
			),
		}
	} else {
		awsCfg = aws.Config{
			Region: s3cfg.Region,
		}
	}

	// Create the S3 client
	var client *s3.Client

	if s3cfg.Endpoint != "" {
		// Custom endpoint (MinIO, R2, etc.) — use path-style and disable HTTPS check
		client = s3.NewFromConfig(awsCfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(s3cfg.Endpoint)
			o.UsePathStyle = s3cfg.UsePathStyle
		})
	} else {
		// Standard AWS S3
		client = s3.NewFromConfig(awsCfg)
	}

	return &S3Storage{
		config:     cfg,
		client:     client,
		bucket:     s3cfg.Bucket,
		baseURL:    cfg.BaseURL,
		maxSize:    cfg.MaxFileSize,
		allowTypes: cfg.AllowedTypes,
	}
}

// Upload stores a file in S3 with the same directory structure as local storage.
func (s *S3Storage) Upload(ctx context.Context, input UploadInput, reader io.Reader) (*UploadResult, error) {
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

	// Build the object key
	now := time.Now()
	fileName := buildFileName(input.UserID, input.FileName, now.UnixNano())

	key := strings.Join([]string{
		input.Folder,
		fmt.Sprintf("%d", now.Year()),
		fmt.Sprintf("%02d", now.Month()),
		fmt.Sprintf("%02d", now.Day()),
		fileName,
	}, "/")

	// Detect content type from the first 512 bytes without consuming the reader
	buf := make([]byte, 512)
	n, _ := io.ReadFull(reader, buf)
	contentType := http.DetectContentType(buf[:n])

	// Build the body: the peeked bytes + the rest of the reader
	var body io.Reader = io.MultiReader(bytes.NewReader(buf[:n]), reader)

	// Upload to S3
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return nil, fmt.Errorf("gagal mengunggah ke S3: %w", err)
	}

	return &UploadResult{FileKey: key, PublicID: key}, nil
}

// Delete removes a file from S3.
func (s *S3Storage) Delete(fileKey string) error {
	if fileKey == "" {
		return fmt.Errorf("file key tidak boleh kosong")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fileKey),
	})
	if err != nil {
		return fmt.Errorf("gagal menghapus dari S3: %w", err)
	}

	return nil
}

// GetURL returns the public URL for a file in S3.
func (s *S3Storage) GetURL(fileKey string) string {
	if fileKey == "" {
		return ""
	}
	normalised := strings.ReplaceAll(fileKey, "\\", "/")
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(s.baseURL, "/"), normalised)
}

// ValidateFile checks if the uploaded file meets size and MIME type requirements.
func (s *S3Storage) ValidateFile(file *multipart.FileHeader) error {
	return ValidateFileCommon(file, s.maxSize, s.allowTypes)
}

// GetPhotoURL is a backward-compatible alias for GetURL.
func (s *S3Storage) GetPhotoURL(fileKey string) string {
	return s.GetURL(fileKey)
}

// Destroy is an alias for Delete (backward compatibility).
func (s *S3Storage) Destroy(_ context.Context, fileKey string, _ FileType) error {
	return s.Delete(fileKey)
}
