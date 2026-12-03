// Package storage — AzureStorage implements the Service interface using
// Microsoft Azure Blob Storage.
//
// This provider requires the Azure SDK for Go dependency.
// Install: go get github.com/Azure/azure-sdk-for-go/sdk/storage/azblob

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

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	azblobblock "github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/bloberror"
)

// ---------------------------------------------------------------------------
// AzureStorage Implementation
// ---------------------------------------------------------------------------

// AzureStorage implements Service using Azure Blob Storage.
type AzureStorage struct {
	config     *Config
	client     *azblob.Client
	container  string
	baseURL    string
	maxSize    int64
	allowTypes map[string]bool
}

// NewAzureStorage creates a new Azure Blob Storage-backed service.
func NewAzureStorage(cfg *Config) *AzureStorage {
	azCfg := cfg.Azure

	// Build the service URL
	serviceURL := fmt.Sprintf("https://%s.blob.core.windows.net", azCfg.AccountName)
	if azCfg.Endpoint != "" {
		serviceURL = azCfg.Endpoint
	}

	var client *azblob.Client
	var err error

	if azCfg.AccountKey != "" {
		// Use shared key (SAS-style) authentication
		cred, credErr := azblob.NewSharedKeyCredential(azCfg.AccountName, azCfg.AccountKey)
		if credErr != nil {
			panic(fmt.Sprintf("failed to create Azure credential: %v", credErr))
		}
		client, err = azblob.NewClientWithSharedKeyCredential(serviceURL, cred, nil)
	} else {
		// Use DefaultAzureCredential (managed identity, env vars, CLI, etc.)
		cred, credErr := azidentity.NewDefaultAzureCredential(nil)
		if credErr != nil {
			panic(fmt.Sprintf("failed to create Azure credential: %v", credErr))
		}
		client, err = azblob.NewClient(serviceURL, cred, nil)
	}

	if err != nil {
		panic(fmt.Sprintf("failed to create Azure Blob client: %v", err))
	}

	return &AzureStorage{
		config:     cfg,
		client:     client,
		container:  azCfg.Container,
		baseURL:    cfg.BaseURL,
		maxSize:    cfg.MaxFileSize,
		allowTypes: cfg.AllowedTypes,
	}
}

// Upload stores a file in Azure Blob Storage.
func (a *AzureStorage) Upload(ctx context.Context, input UploadInput, reader io.Reader) (*UploadResult, error) {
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

	// Build the blob name
	now := time.Now()
	fileName := buildFileName(input.UserID, input.FileName, now.UnixNano())

	blobName := strings.Join([]string{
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

	// Upload to Azure Blob Storage via streaming
	headers := azblobblock.HTTPHeaders{
		BlobContentType: &contentType,
	}
	_, err := a.client.UploadStream(ctx, a.container, blobName, body, &azblob.UploadStreamOptions{
		HTTPHeaders: &headers,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal mengunggah ke Azure Blob: %w", err)
	}

	return &UploadResult{FileKey: blobName, PublicID: blobName}, nil
}

// Delete removes a file from Azure Blob Storage.
func (a *AzureStorage) Delete(fileKey string) error {
	if fileKey == "" {
		return fmt.Errorf("file key tidak boleh kosong")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := a.client.DeleteBlob(ctx, a.container, fileKey, nil)
	if err != nil {
		// If the blob doesn't exist, treat as success
		if bloberror.HasCode(err, bloberror.BlobNotFound) {
			return nil
		}
		return fmt.Errorf("gagal menghapus dari Azure Blob: %w", err)
	}

	return nil
}

// GetURL returns the public URL for a file in Azure Blob Storage.
func (a *AzureStorage) GetURL(fileKey string) string {
	if fileKey == "" {
		return ""
	}
	normalised := strings.ReplaceAll(fileKey, "\\", "/")
	endpoint := a.baseURL
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.blob.core.windows.net/%s", a.config.Azure.AccountName, a.container)
	}
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(endpoint, "/"), normalised)
}

// GetPhotoURL is a backward-compatible alias for GetURL.
func (a *AzureStorage) GetPhotoURL(fileKey string) string {
	return a.GetURL(fileKey)
}

// Destroy is an alias for Delete (backward compatibility).
func (a *AzureStorage) Destroy(_ context.Context, fileKey string, _ FileType) error {
	return a.Delete(fileKey)
}

// ValidateFile checks if the uploaded file meets size and MIME type requirements.
func (a *AzureStorage) ValidateFile(file *multipart.FileHeader) error {
	return ValidateFileCommon(file, a.maxSize, a.allowTypes)
}
