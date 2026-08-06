package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jumon000/dbackup/dbackup/internal/config"
	"github.com/jumon000/dbackup/dbackup/internal/db"
	"github.com/jumon000/dbackup/dbackup/internal/logger"
	"github.com/jumon000/dbackup/dbackup/internal/restore"
)

var (
	restoreKey          string
	restoreTables       []string
	restoreDropExisting bool
	restoreList         bool
)

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore a database from a backup in configured storage",
	Long: `restore downloads a backup (named by --key) from configured storage,
decompresses it if needed, and applies it to the database configured in
config.yaml. Use --list to see available backups first.`,
	RunE: runRestore,
}

func init() {
	rootCmd.AddCommand(restoreCmd)

	restoreCmd.Flags().StringVar(&restoreKey, "key", "", "backup file name to restore (see --list)")
	restoreCmd.Flags().StringSliceVar(&restoreTables, "tables", nil, "restore only these tables/collections")
	restoreCmd.Flags().BoolVar(&restoreDropExisting, "drop-existing", false, "drop/recreate target tables before restoring")
	restoreCmd.Flags().BoolVar(&restoreList, "list", false, "list available backups and exit")
}

func runRestore(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if restoreList {
		keys, err := restore.List(context.Background(), cfg)
		if err != nil {
			return fmt.Errorf("failed to list backups: %w", err)
		}
		if len(keys) == 0 {
			fmt.Println("no backups found")
			return nil
		}
		for _, k := range keys {
			fmt.Println(k)
		}
		return nil
	}

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	log, err := logger.New(cfg.Logging.FilePath, cfg.Logging.Level)
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	defer log.Close()

	opts := db.RestoreOptions{
		Tables:       restoreTables,
		DropExisting: restoreDropExisting,
	}

	return restore.Run(context.Background(), cfg, log, restoreKey, opts)
}
