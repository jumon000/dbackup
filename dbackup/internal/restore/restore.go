package restore

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jumon000/dbackup/dbackup/internal/compress"
	"github.com/jumon000/dbackup/dbackup/internal/config"
	"github.com/jumon000/dbackup/dbackup/internal/db"
	"github.com/jumon000/dbackup/dbackup/internal/logger"
	"github.com/jumon000/dbackup/dbackup/internal/notify"
	"github.com/jumon000/dbackup/dbackup/internal/storage"
)

// Run performs a full restore cycle: download the named backup from
// storage, transparently decompress it if it was gzipped, and apply it to
// the database via the appropriate connector.
func Run(ctx context.Context, cfg *config.Config, log *logger.Logger, key string, opts db.RestoreOptions) error {
	if key == "" {
		return fmt.Errorf("no backup key given: pass --key, or use --list to see available backups")
	}

	result := logger.OperationResult{
		Operation:  "restore",
		DBType:     cfg.Database.Type,
		StartTime:  time.Now(),
		OutputPath: key,
	}

	err := run(ctx, cfg, log, key, opts)

	result.EndTime = time.Now()
	result.Success = err == nil
	result.Err = err

	log.LogResult(result)

	if cfg.Notification.Enabled {
		if notifyErr := notify.SlackResult(cfg.Notification.SlackWebhookURL, result); notifyErr != nil {
			log.Warn("failed to send Slack notification: %v", notifyErr)
		}
	}

	return err
}

func run(ctx context.Context, cfg *config.Config, log *logger.Logger, key string, opts db.RestoreOptions) error {
	log.Info("starting restore: db=%s key=%s", cfg.Database.Type, key)

	conn, err := db.New(cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to create connector: %w", err)
	}
	defer conn.Close()

	store, err := storage.New(cfg.Storage)
	if err != nil {
		return fmt.Errorf("failed to initialize storage: %w", err)
	}

	rc, err := store.Download(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to download backup %q: %w", key, err)
	}
	defer rc.Close()

	var src io.Reader = rc

	if strings.HasSuffix(key, ".gz") {
		gz, err := compress.NewGzipReader(rc)
		if err != nil {
			return fmt.Errorf("failed to open gzip backup: %w", err)
		}
		defer gz.Close()
		src = gz
	}

	if err := conn.Restore(ctx, src, opts); err != nil {
		return fmt.Errorf("restore failed: %w", err)
	}

	log.Info("restore completed: db=%s key=%s", cfg.Database.Type, key)
	return nil
}

// List returns the backup keys currently available in configured storage,
// most recent last (filenames embed a sortable timestamp).
func List(ctx context.Context, cfg *config.Config) ([]string, error) {
	store, err := storage.New(cfg.Storage)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}
	return store.List(ctx)
}
