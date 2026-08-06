package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

// AzureStorage will back Storage with an Azure Blob container. Not yet
// implemented — wire up azure-sdk-for-go here when cloud storage support
// is needed.
type AzureStorage struct {
	cfg config.AzureConfig
}

func NewAzureStorage(cfg config.AzureConfig) (Storage, error) {
	if cfg.Container == "" {
		return nil, fmt.Errorf("azure storage: storage.azure.container is required")
	}
	return nil, fmt.Errorf("azure storage: not yet implemented")
}

func (a *AzureStorage) Name() string { return "azure" }

func (a *AzureStorage) Upload(ctx context.Context, key string, r io.Reader) error {
	return fmt.Errorf("azure storage: not yet implemented")
}

func (a *AzureStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("azure storage: not yet implemented")
}

func (a *AzureStorage) List(ctx context.Context) ([]string, error) {
	return nil, fmt.Errorf("azure storage: not yet implemented")
}
