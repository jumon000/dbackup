package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

// GCSStorage will back Storage with a Google Cloud Storage bucket. Not yet
// implemented — wire up cloud.google.com/go/storage here when cloud
// storage support is needed.
type GCSStorage struct {
	cfg config.GCSConfig
}

func NewGCSStorage(cfg config.GCSConfig) (Storage, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("gcs storage: storage.gcs.bucket is required")
	}
	return nil, fmt.Errorf("gcs storage: not yet implemented")
}

func (g *GCSStorage) Name() string { return "gcs" }

func (g *GCSStorage) Upload(ctx context.Context, key string, r io.Reader) error {
	return fmt.Errorf("gcs storage: not yet implemented")
}

func (g *GCSStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("gcs storage: not yet implemented")
}

func (g *GCSStorage) List(ctx context.Context) ([]string, error) {
	return nil, fmt.Errorf("gcs storage: not yet implemented")
}
