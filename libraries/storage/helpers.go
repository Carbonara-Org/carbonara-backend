// Package storage — Shared helpers used by all storage providers.
package storage

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

// ValidateFileCommon performs file validation that is shared across all providers.
// It checks file size and MIME type (via content sniffing + extension fallback).
//
// Each provider calls this from its own ValidateFile method.
func ValidateFileCommon(file *multipart.FileHeader, maxSize int64, allowedTypes map[string]bool) error {
	// 1. Check file size
	if maxSize > 0 && file.Size > maxSize {
		return fmt.Errorf("ukuran file %d byte melebihi batas maksimum %d byte", file.Size, maxSize)
	}

	// 2. Open the file to read its header for MIME detection
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("gagal membuka file yang diunggah: %w", err)
	}
	defer src.Close()

	// 3. Read first 512 bytes for content type detection (standard sniff size)
	header := make([]byte, 512)
	n, err := src.Read(header)
	if err != nil && n == 0 {
		return fmt.Errorf("gagal membaca header file: %w", err)
	}
	header = header[:n]

	// 4. Detect MIME type from content bytes
	mimeType := http.DetectContentType(header)

	// 5. If detection yields a generic type, fall back to file extension matching
	if mimeType == "" || mimeType == "application/octet-stream" {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != "" {
			ext = ext[1:] // remove leading dot
			for allowedType := range allowedTypes {
				if strings.Contains(allowedType, ext) {
					return nil // extension matches an allowed type
				}
			}
		}
		return fmt.Errorf("tipe file tidak diizinkan (terdeteksi: %s)", mimeType)
	}

	// 6. Verify detected MIME type is in the allowed list
	if !allowedTypes[mimeType] {
		return fmt.Errorf("tipe MIME %s tidak diizinkan", mimeType)
	}

	return nil
}
