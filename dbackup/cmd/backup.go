package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jumon000/dbackup/dbackup/internal/backup"
	"github.com/jumon000/dbackup/dbackup/internal/config"
	"github.com/jumon000/dbackup/dbackup/internal/logger"
)

var (
	backupType   string
	backupTables []string
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Run a database backup and upload it to configured storage",
	Long: `backup connects to the database configured in config.yaml, dumps it
(optionally compressed), and uploads the result to configured storage
(local disk by default).`,
	RunE: runBackup,
}

func init() {
	rootCmd.AddCommand(backupCmd)

	backupCmd.Flags().StringVar(&backupType, "type", "", "override backup.type from config (full, incremental, differential)")
	backupCmd.Flags().StringSliceVar(&backupTables, "tables", nil, "override backup.tables from config: limit backup to these tables/collections")
}

func runBackup(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if backupType != "" {
		cfg.Backup.Type = backupType
	}
	if cfg.Backup.Type == "" {
		cfg.Backup.Type = "full"
	}
	if len(backupTables) > 0 {
		cfg.Backup.Tables = backupTables
	}

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	log, err := logger.New(cfg.Logging.FilePath, cfg.Logging.Level)
	if err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	defer log.Close()

	return backup.Run(context.Background(), cfg, log)
}
