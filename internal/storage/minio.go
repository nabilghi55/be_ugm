package storage

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"samplegadai-backend/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioStorage struct {
	Client *minio.Client
	// PresignClient membuat link upload/lihat dengan alamat yang bisa dibuka browser
	// (MINIO_PUBLIC_ENDPOINT). Region di-set agar tidak perlu menghubungi server saat presign.
	PresignClient *minio.Client
	BucketName    string
}

func NewMinioStorage(cfg *config.Config) *MinioStorage {
	minioClient, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: cfg.MinioUseSSL,
	})
	if err != nil {
		log.Printf("Warning: Failed to initialize MinIO client: %v", err)
		return &MinioStorage{Client: nil, BucketName: cfg.MinioBucketName}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	exists, err := minioClient.BucketExists(ctx, cfg.MinioBucketName)
	if err == nil && !exists {
		err = minioClient.MakeBucket(ctx, cfg.MinioBucketName, minio.MakeBucketOptions{})
		if err != nil {
			log.Printf("Warning: Failed to create bucket %s: %v", cfg.MinioBucketName, err)
		} else {
			log.Printf("Created MinIO private bucket %s", cfg.MinioBucketName)
		}
	} else if err != nil {
		log.Printf("MinIO ping warning (%s): %v. Using fallback mode for local development.", cfg.MinioEndpoint, err)
	}

	presignClient := minioClient
	if cfg.MinioPublicEndpoint != "" && cfg.MinioPublicEndpoint != cfg.MinioEndpoint {
		if pc, errP := minio.New(cfg.MinioPublicEndpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
			Secure: cfg.MinioUseSSL,
			Region: "us-east-1",
		}); errP == nil {
			presignClient = pc
			log.Printf("MinIO presign memakai alamat publik %s", cfg.MinioPublicEndpoint)
		}
	}

	return &MinioStorage{
		Client:        minioClient,
		PresignClient: presignClient,
		BucketName:    cfg.MinioBucketName,
	}
}

func (m *MinioStorage) GeneratePresignedUploadURL(ctx context.Context, objectKey string, expiresMinutes int) (string, error) {
	if m.Client == nil || m.PresignClient == nil {
		return "", fmt.Errorf("MinIO client tidak tersedia")
	}

	presignedURL, err := m.PresignClient.PresignedPutObject(ctx, m.BucketName, objectKey, time.Duration(expiresMinutes)*time.Minute)
	if err != nil {
		return "", fmt.Errorf("membuat URL upload MinIO: %w", err)
	}
	return presignedURL.String(), nil
}

func (m *MinioStorage) GeneratePresignedViewURL(ctx context.Context, objectKey string, expiresMinutes int) (string, error) {
	if objectKey == "" {
		return "", nil
	}
	if m.Client == nil || m.PresignClient == nil {
		return "", fmt.Errorf("MinIO client tidak tersedia")
	}

	reqParams := make(url.Values)
	presignedURL, err := m.PresignClient.PresignedGetObject(ctx, m.BucketName, objectKey, time.Duration(expiresMinutes)*time.Minute, reqParams)
	if err != nil {
		return "", fmt.Errorf("membuat URL tampilan MinIO: %w", err)
	}
	return presignedURL.String(), nil
}
