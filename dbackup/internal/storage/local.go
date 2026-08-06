package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

// LocalStorage stores backups as files in a directory on disk.
type LocalStorage struct {
	dir string
}

func NewLocalStorage(cfg config.LocalConfig) (Storage, error) {
	dir := cfg.Path
	if dir == "" {
		dir = "./backups"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("local storage: failed to create directory %q: %w", dir, err)
	}
	return &LocalStorage{dir: dir}, nil
}

func (l *LocalStorage) Name() string { return "local" }

// Upload writes to a temp file in the same directory and renames it into
// place once the write succeeds, so an interrupted upload never leaves a
// half-written backup at the final path.
func (l *LocalStorage) Upload(ctx context.Context, key string, r io.Reader) error {
	dest := filepath.Join(l.dir, key)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("local storage: failed to create directory: %w", err)
	}

	tmpPath := dest + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("local storage: failed to create file: %w", err)
	}

	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("local storage: write failed: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("local storage: failed to close file: %w", err)
	}
	if err := os.Rename(tmpPath, dest); err != nil {
		return fmt.Errorf("local storage: failed to finalize file: %w", err)
	}
	return nil
}

func (l *LocalStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	f, err := os.Open(filepath.Join(l.dir, key))
	if err != nil {
		return nil, fmt.Errorf("local storage: failed to open %q: %w", key, err)
	}
	return f, nil
}

func (l *LocalStorage) List(ctx context.Context) ([]string, error) {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return nil, fmt.Errorf("local storage: failed to list directory: %w", err)
	}
	var keys []string
	for _, e := range entries {
		if !e.IsDir() {
			keys = append(keys, e.Name())
		}
	}
	sort.Strings(keys)
	return keys, nil
}
