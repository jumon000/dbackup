package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

// Storage is the contract every supported backend (local disk, S3, GCS,
// Azure Blob) must satisfy. internal/backup and internal/restore only
// ever talk to this interface.
type Storage interface {
	Upload(ctx context.Context, key string, r io.Reader) error
	Download(ctx context.Context, key string) (io.ReadCloser, error)
	List(ctx context.Context) ([]string, error)
	Name() string
}

// New is a factory function: given a StorageConfig, it returns the correct
// Storage implementation for cfg.Type, ready to use.
func New(cfg config.StorageConfig) (Storage, error) {
	switch cfg.Type {
	case "", "local":
		return NewLocalStorage(cfg.Local)
	case "s3":
		return NewS3Storage(cfg.S3)
	case "gcs":
		return NewGCSStorage(cfg.GCS)
	case "azure":
		return NewAzureStorage(cfg.Azure)
	default:
		return nil, fmt.Errorf("unsupported storage type: %q", cfg.Type)
	}
}
