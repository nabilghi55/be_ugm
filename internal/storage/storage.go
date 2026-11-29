package storage

import (
	"context"
	"log"

	"samplegadai-backend/internal/config"
)

// ObjectStorage hands out time-limited URLs for uploading (PUT) and viewing (GET) KTP and asset photos.
type ObjectStorage interface {
	GeneratePresignedUploadURL(ctx context.Context, objectKey string, expiresMinutes int) (string, error)
	GeneratePresignedViewURL(ctx context.Context, objectKey string, expiresMinutes int) (string, error)
}

// New picks the backend from STORAGE_DRIVER: "disk" (default, files under UPLOAD_DIR) or "minio".
func New(cfg *config.Config) ObjectStorage {
	if cfg.StorageDriver == "minio" {
		log.Println("Object storage: MinIO", cfg.MinioEndpoint)
		return NewMinioStorage(cfg)
	}
	log.Println("Object storage: disk", cfg.UploadDir)
	return NewDiskStorage(cfg.UploadDir, cfg.JWTSecret)
}
