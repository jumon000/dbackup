package db

import (
	"context"
	"fmt"
	"io"

	"github.com/jumon000/dbackup/dbackup/internal/config"
	"github.com/jumon000/dbackup/dbackup/internal/db/sqlite"
)

// Connector is the contract every supported database type must satisfy.
// internal/backup and internal/restore only ever talk to this interface —
// they never know whether they're working with MySQL, Postgres, etc.
type Connector interface {
	// TestConnection verifies that the configured credentials can reach
	// the database. It should be fast and not produce any backup data.
	TestConnection(ctx context.Context) error

	// Dump streams a backup of the database (or selected tables) to w.
	// opts controls backup type (full/incremental/differential) and
	// which tables/collections to include.
	Dump(ctx context.Context, w io.Writer, opts DumpOptions) error

	// Restore reads a backup stream from r and applies it to the database.
	// opts controls which tables/collections to restore (selective restore).
	Restore(ctx context.Context, r io.Reader, opts RestoreOptions) error

	// Name returns a short identifier used in filenames and logs,
	// e.g. "mysql", "postgres".
	Name() string

	// Close releases any held resources (open connections, temp files).
	Close() error
}

// DumpOptions configures a single backup run.
type DumpOptions struct {
	// Type is "full", "incremental", or "differential".
	Type string

	// Tables restricts the dump to specific tables/collections.
	// An empty slice means "dump everything".
	Tables []string

	// Since is used for incremental/differential backups — only
	// rows/documents changed after this point are included.
	// The exact meaning is up to each connector implementation.
	Since string
}

// RestoreOptions configures a single restore run.
type RestoreOptions struct {
	// Tables restricts restoration to specific tables/collections.
	// An empty slice means "restore everything in the backup file".
	Tables []string

	// DropExisting, if true, drops/recreates target tables before
	// restoring (a "clean" restore vs. an additive one).
	DropExisting bool
}

// New is a factory function: given a DatabaseConfig, it returns the
// correct Connector implementation for cfg.Type, ready to use.
func New(cfg config.DatabaseConfig) (Connector, error) {
	switch cfg.Type {
	case "mysql":
		return NewMySQLConnector(cfg)
	case "postgres":
		return NewPostgresConnector(cfg)
	case "mongodb":
		return NewMongoConnector(cfg)
	case "sqlite":
		return NewSQLiteConnector(cfg)
	default:
		return nil, fmt.Errorf("unsupported database type: %q", cfg.Type)
	}
}
