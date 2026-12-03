# Storage Library

A lightweight local file storage library for Go with support for:

* File upload and deletion (images, PDFs, documents, archives, etc.)
* File validation (size and MIME type)
* URL generation
* Organized storage structure (`folder/year/month/day/filename`)
* Directory traversal protection
* OS-agnostic deletion with Windows file-lock retry
* Dependency injection via Uber Fx

## Features

* **Any file type** — images, PDFs, Word, Excel, PowerPoint, CSV, JSON, ZIP, etc.
* Local filesystem storage with automatic directory creation
* Configurable maximum file size and allowed MIME types
* MIME type validation via content sniffing (not just extension)
* Safe file deletion with rename + retry for Windows file locking
* Background cleanup fallback for stubbornly locked files
* URL generation for stored files
* Clean `Service` interface with **4 provider backends**: Local, S3, GCS, Azure

---

## Configuration

```go
cfg := storage.Config{
	BaseURL:     "http://localhost:8080",
	StoragePath: "storage/uploads",
	MaxFileSize: 10 * 1024 * 1024, // 10 MB
}
```

### Configuration Fields

| Field        | Description                                                     |
| ------------ | --------------------------------------------------------------- |
| BaseURL      | Public base URL used when generating file URLs                  |
| StoragePath  | Root directory where files are stored on disk                   |
| MaxFileSize  | Maximum allowed file size in bytes (default: 10 MB)            |
| AllowedTypes | Map of allowed MIME types (default: images + docs + archives)  |

---

## Default Allowed MIME Types

```go
// Images
"image/jpeg", "image/png", "image/gif", "image/webp"

// Documents
"application/pdf", "application/msword", ".docx", ".xls", ".xlsx", ".ppt", ".pptx"

// Text & Archives
"text/plain", "text/csv", "application/json", "application/zip"
```

---

## Storage Structure

Uploaded files are stored using the following structure:

```text
storage/uploads/
├── profile/
│   └── 2026/
│       └── 06/
│           └── 26/
│               └── 1719400000000000000_abc123_photo.jpg
└── documents/
    └── 2026/
        └── 06/
            └── 26/
                └── 1719400000000000000_abc123_report.pdf
```

Generated file keys look like:

```text
profile/2026/06/26/1719400000000000000_abc123_photo.jpg
documents/2026/06/26/1719400000000000000_abc123_report.pdf
```

---

## Basic Usage

### Create Storage Service

```go
cfg := storage.Config{
	BaseURL:     "http://localhost:8080",
	StoragePath: "storage/uploads",
}

service := storage.NewLocalStorage(cfg)
manager := storage.NewManager(service)
```

---

## Upload File

### Upload an Image

```go
result, err := manager.Upload(ctx, storage.UploadInput{
	Folder:   "profile",
	FileType: storage.FileTypeImage,
	UserID:   "abc123",
	FileName: "photo.jpg",
}, fileReader)
if err != nil {
    return err
}

fmt.Println(result.FileKey)
// profile/2026/06/26/1719400000000000000_abc123_photo.jpg
```

### Upload a Document (PDF, Word, Excel, etc.)

```go
result, err := manager.Upload(ctx, storage.UploadInput{
	Folder:   "documents",
	FileType: storage.FileTypeDocument,
	UserID:   "abc123",
	FileName: "report.pdf",
}, fileReader)
if err != nil {
    return err
}

fmt.Println(result.FileKey)
// documents/2026/06/26/1719400000000000000_abc123_report.pdf
```

---

## Generate File URL

```go
url := manager.GetURL(fileKey)
```

Example:

```text
http://localhost:8080/storage/profile/2026/06/26/1719400000000000000_abc123_photo.jpg
```

---

## Delete File

```go
err := manager.Delete(fileKey)
if err != nil {
    return err
}
```

On Windows, if the file is locked by the HTTP static handler, the library
automatically handles this with a rename + retry strategy.

---

## Validate File

```go
err := manager.ValidateFile(fileHeader)
if err != nil {
    return err
}
```

Validation includes:

* Maximum file size check
* MIME type verification via content sniffing (first 512 bytes)
* Extension fallback detection

---

## Service Interface

```go
type Service interface {
	Upload(ctx context.Context, input UploadInput, reader io.Reader) (*UploadResult, error)
	Delete(fileKey string) error
	GetURL(fileKey string) string
	Destroy(ctx context.Context, fileKey string, fileType FileType) error
	ValidateFile(file *multipart.FileHeader) error
}
```

All providers implement the same interface — switch backends with **config only**, zero code changes.

---

## Storage Providers

The library supports **4 storage backends**, selectable via the `storage_provider` config field:

| Provider      | Config Value  | Description | Dependencies |
| ------------- | ------------- | ----------- | ------------ |
| **Local**     | `local` (default) | Local filesystem | None |
| **S3**        | `s3` | Amazon S3 or S3-compatible (MinIO, R2, Spaces) | `aws-sdk-go-v2` |
| **GCS**       | `gcs` | Google Cloud Storage | `cloud.google.com/go/storage` |
| **Azure**     | `azure` | Microsoft Azure Blob Storage | `azure-sdk-for-go` |
| **Cloudinary**| `cloudinary` | Cloudinary CDN + media management | `cloudinary-go/v2` |

The factory in `module.go` auto-selects the correct backend:

```
Config.Provider → "s3"  → NewS3Storage(cfg)   → S3Storage
Config.Provider → "gcs" → NewGCSStorage(cfg)  → GCSStorage
Config.Provider → "azure" → NewAzureStorage(cfg) → AzureStorage
Config.Provider → "cloudinary" → NewCloudinaryStorage(cfg) → CloudinaryStorage
Config.Provider → "local" → NewLocalStorage(cfg) → LocalStorage
```

---

## Switching Providers

**No code changes required.** Just change the config:

### Local (default)
```json
{
  "storage_provider": "local",
  "storage_base_url": "http://localhost:8080",
  "storage_path": "storage/uploads"
}
```

### Amazon S3
```json
{
  "storage_provider": "s3",
  "storage_base_url": "https://mybucket.s3.amazonaws.com",
  "s3_region": "us-east-1",
  "s3_bucket": "mybucket",
  "s3_access_key": "AKIA...",
  "s3_secret_key": "..."
}
```

### MinIO (S3-compatible)
```json
{
  "storage_provider": "s3",
  "storage_base_url": "http://localhost:9000/mybucket",
  "s3_region": "us-east-1",
  "s3_bucket": "mybucket",
  "s3_access_key": "minioadmin",
  "s3_secret_key": "minioadmin",
  "s3_endpoint": "http://localhost:9000",
  "s3_use_path_style": true
}
```

### Google Cloud Storage
```json
{
  "storage_provider": "gcs",
  "storage_base_url": "https://storage.googleapis.com/mybucket",
  "gcs_project_id": "my-project",
  "gcs_bucket": "mybucket",
  "gcs_credentials_file": "/path/to/service-account.json"
}
```

### Azure Blob Storage
```json
{
  "storage_provider": "azure",
  "storage_base_url": "https://myaccount.blob.core.windows.net/mycontainer",
  "azure_account_name": "myaccount",
  "azure_account_key": "...",
  "azure_container": "mycontainer"
}
```

### Cloudinary
```json
{
  "storage_provider": "cloudinary",
  "cloudinary_cloud_name": "my-cloud",
  "cloudinary_api_key": "123456789012345",
  "cloudinary_api_secret": "abcdefg...",
  "cloudinary_folder": "carbonara/uploads"
}
```

### Environment Variables (all providers)
```bash
# Provider selection
APP_STORAGE_PROVIDER=s3

# S3
APP_S3_REGION=us-east-1
APP_S3_BUCKET=mybucket
APP_S3_ACCESS_KEY=AKIA...
APP_S3_SECRET_KEY=...

# GCS
APP_GCS_PROJECT_ID=my-project
APP_GCS_BUCKET=mybucket
APP_GCS_CREDENTIALS_FILE=/path/to/key.json

# Azure
APP_AZURE_ACCOUNT_NAME=myaccount
APP_AZURE_ACCOUNT_KEY=...
APP_AZURE_CONTAINER=mycontainer

# Cloudinary
APP_CLOUDINARY_CLOUD_NAME=my-cloud
APP_CLOUDINARY_API_KEY=123456789012345
APP_CLOUDINARY_API_SECRET=abcdefg...
APP_CLOUDINARY_FOLDER=carbonara/uploads
```

---

## Provider Details

### Local Storage

Files are stored on disk with the directory structure:

```text
storage/uploads/
└── profile/
    └── 2026/
        └── 06/
            └── 26/
                └── 1719400000_abc123_photo.jpg
```

Fiber serves these via `app.Static("/storage", "./storage/uploads")`.

Features:
* No external dependencies
* OS-agnostic delete with Windows file-lock retry
* Background cleanup fallback for locked files

### Amazon S3 / S3-Compatible

Works with any S3-compatible service:

| Service       | Endpoint                              |
| ------------- | ------------------------------------- |
| AWS S3        | *(leave empty — uses default)*        |
| MinIO         | `http://localhost:9000`               |
| DigitalOcean Spaces | `https://<region>.digitaloceanspaces.com` |
| Cloudflare R2 | `https://<account_id>.r2.cloudflarestage.com` |
| Wasabi        | `https://s3.<region>.wasabisys.com`   |

```json
{
  "s3_use_path_style": true  // Required for MinIO
}
```

### Google Cloud Storage

Authentication options:
1. **Service Account JSON** — set `gcs_credentials_file`
2. **Application Default Credentials (ADC)** — leave empty (uses `GOOGLE_APPLICATION_CREDENTIALS` env, GCE metadata, etc.)

### Azure Blob Storage

Authentication options:
1. **Shared Key** — set `azure_account_key`
2. **DefaultAzureCredential** — leave empty (uses managed identity, env vars, Azure CLI, etc.)

### Cloudinary

Cloudinary provides a managed CDN, automatic format optimization, and on-the-fly
image transformations (resize, crop, watermark, etc.) out of the box.

```json
{
  "cloudinary_cloud_name": "my-cloud",
  "cloudinary_api_key": "123456789012345",
  "cloudinary_api_secret": "abcdefg...",
  "cloudinary_folder": "carbonara/uploads"
}
```

Key features:
* **Automatic CDN delivery** — files served via `res.cloudinary.com`
* **On-the-fly transformations** — resize/crop images via URL parameters
* **Automatic format optimization** — serves WebP/AVIF when supported
* **Image vs Raw** — images uploaded as `"image"` resource type (transformable);
  documents (PDF, DOC, etc.) uploaded as `"raw"` resource type

Custom CDN domain: set `storage_base_url` to your custom domain.

The `FileKey` in the database is the Cloudinary `public_id` (without the base folder prefix).
Deleting always tries `"image"` resource type first, then falls back to `"raw"`.

---

## Uber Fx Integration

```go
app := fx.New(
    storage.Module,  // auto-selects provider from config
)
```

Inject the `Service` interface — works with any provider:

```go
type UseCase struct {
    storage storage.Service
}

func NewUseCase(storage storage.Service) *UseCase {
    return &UseCase{storage: storage}
}
```

---

## Example Upload Handler (Fiber)

```go
func (h *Handler) UploadDocument(c *fiber.Ctx) error {
    file, err := c.FormFile("file")
    if err != nil {
        return err
    }

    // Validate before uploading
    if err := h.storage.ValidateFile(file); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }

    src, _ := file.Open()
    defer src.Close()

    result, err := h.storage.Upload(c.Context(), storage.UploadInput{
        Folder:   "documents",
        UserID:   userID,
        FileName: file.Filename,
    }, src)
    if err != nil {
        return err
    }

    return c.JSON(fiber.Map{
        "file_key": result.FileKey,
        "url":      h.storage.GetURL(result.FileKey),
    })
}
```

---

## Security

### Directory Traversal Protection
Path traversal attempts like `../../etc/passwd` are automatically rejected.

### MIME Type Validation
Files are validated using `http.DetectContentType()` (content sniffing),
not trusting file extensions alone.

### Path Sanitization
Folder names and file paths are sanitized before being used.

---

## Backward Compatibility

The following deprecated aliases are maintained for existing callers:

| Deprecated              | Use Instead             |
| ----------------------- | ----------------------- |
| `ResourceType`          | `FileType`              |
| `ResourceTypeImage`     | `FileTypeImage`         |
| `DetectResourceType()`  | `DetectFileType()`      |
| `GetPhotoURL()`         | `GetURL()`              |
| `ValidatePhoto()`       | `ValidateFile()`        |
| `UploadInput.ResourceType` | `UploadInput.FileType` |
| `UploadResult.PublicID` | `UploadResult.FileKey`  |

---

## License

MIT License
