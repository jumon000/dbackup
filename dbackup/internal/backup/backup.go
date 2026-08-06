package backup

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/jumon000/dbackup/dbackup/internal/compress"
	"github.com/jumon000/dbackup/dbackup/internal/config"
	"github.com/jumon000/dbackup/dbackup/internal/db"
	"github.com/jumon000/dbackup/dbackup/internal/logger"
	"github.com/jumon000/dbackup/dbackup/internal/notify"
	"github.com/jumon000/dbackup/dbackup/internal/storage"
)

type countingWriter struct {
	w     io.Writer
	count int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.count += int64(n)
	return n, err
}

// Run performs a full backup/upload cycle: connect to the database, stream
// a dump through optional gzip compression straight into storage, and log
// (and, if enabled, Slack-notify) the result.
func Run(ctx context.Context, cfg *config.Config, log *logger.Logger) error {
	result := logger.OperationResult{
		Operation: "backup",
		DBType:    cfg.Database.Type,
		StartTime: time.Now(),
	}

	err := run(ctx, cfg, log, &result)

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

func run(ctx context.Context, cfg *config.Config, log *logger.Logger, result *logger.OperationResult) error {
	log.Info("starting backup: db=%s type=%s", cfg.Database.Type, cfg.Backup.Type)

	conn, err := db.New(cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to create connector: %w", err)
	}
	defer conn.Close()

	if err := conn.TestConnection(ctx); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}
	log.Debug("connection verified")

	store, err := storage.New(cfg.Storage)
	if err != nil {
		return fmt.Errorf("failed to initialize storage: %w", err)
	}

	key := buildBackupKey(cfg)
	if cfg.Backup.Compress {
		key += ".gz"
	}
	result.OutputPath = key

	// Stream: connector.Dump -> (optional gzip) -> countingWriter -> pipe -> storage.Upload.
	// io.Pipe means the dump never touches disk as a whole file; it's
	// produced and consumed concurrently.
	pr, pw := io.Pipe()
	counter := &countingWriter{w: pw}

	opts := db.DumpOptions{
		Type:   cfg.Backup.Type,
		Tables: cfg.Backup.Tables,
	}

	errCh := make(chan error, 1)

	go func() {
		var dumpErr error
		if cfg.Backup.Compress {
			gz := compress.NewGzipWriter(counter)
			dumpErr = conn.Dump(ctx, gz, opts)
			if closeErr := gz.Close(); dumpErr == nil {
				dumpErr = closeErr
			}
		} else {
			dumpErr = conn.Dump(ctx, counter, opts)
		}
		pw.CloseWithError(dumpErr)
		errCh <- dumpErr
	}()

	uploadErr := store.Upload(ctx, key, pr)
	dumpErr := <-errCh

	if dumpErr != nil {
		return fmt.Errorf("dump failed: %w", dumpErr)
	}
	if uploadErr != nil {
		return fmt.Errorf("upload failed: %w", uploadErr)
	}

	result.BytesOut = counter.count
	log.Info("backup uploaded: key=%s store=%s size=%d bytes", key, store.Name(), counter.count)
	return nil
}

func buildBackupKey(cfg *config.Config) string {
	timestamp := time.Now().Format("2006-01-02T15-04-05")
	ext := extensionFor(cfg.Database.Type)
	return fmt.Sprintf("%s_%s_%s%s", cfg.Database.Name, cfg.Backup.Type, timestamp, ext)
}

func extensionFor(dbType string) string {
	switch dbType {
	case "mongodb":
		return ".archive"
	case "sqlite":
		return ".db"
	default:
		return ".sql"
	}
}
