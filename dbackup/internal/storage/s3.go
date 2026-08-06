package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

// S3Storage will back Storage with an AWS S3 bucket. Not yet implemented —
// wire up aws-sdk-go-v2 here when cloud storage support is needed.
type S3Storage struct {
	cfg config.S3Config
}

func NewS3Storage(cfg config.S3Config) (Storage, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("s3 storage: storage.s3.bucket is required")
	}
	return nil, fmt.Errorf("s3 storage: not yet implemented")
}

func (s *S3Storage) Name() string { return "s3" }

func (s *S3Storage) Upload(ctx context.Context, key string, r io.Reader) error {
	return fmt.Errorf("s3 storage: not yet implemented")
}

func (s *S3Storage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("s3 storage: not yet implemented")
}

func (s *S3Storage) List(ctx context.Context) ([]string, error) {
	return nil, fmt.Errorf("s3 storage: not yet implemented")
}
