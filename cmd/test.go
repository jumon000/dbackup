package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jumon000/dbackup/dbackup/internal/config"
	"github.com/jumon000/dbackup/dbackup/internal/db"
)

var (
	testDBType string
	testHost   string
	testPort   int
	testUser   string
	testPass   string
	testDBName string
)

var testCmd = &cobra.Command{
	Use:   "test-connection",
	Short: "Test connectivity to a database before running a backup",
	Long: `test-connection validates that dbackup can successfully connect to
the configured database. It does not read or modify any data.

Connection details can come from flags (--type, --host, etc.) or, if
omitted, from the config file's "database" section.`,
	RunE: runTestConnection,
}

func init() {
	rootCmd.AddCommand(testCmd)

	testCmd.Flags().StringVar(&testDBType, "type", "", "database type: mysql, postgres, mongodb, sqlite")
	testCmd.Flags().StringVar(&testHost, "host", "", "database host (ignored for sqlite)")
	testCmd.Flags().IntVar(&testPort, "port", 0, "database port (ignored for sqlite)")
	testCmd.Flags().StringVar(&testUser, "username", "", "database username (ignored for sqlite)")
	testCmd.Flags().StringVar(&testPass, "password", "", "database password (ignored for sqlite)")
	testCmd.Flags().StringVar(&testDBName, "name", "", "database name, or file path for sqlite")
}

func runTestConnection(cmd *cobra.Command, args []string) error {
	dbCfg, err := resolveDatabaseConfig()
	if err != nil {
		return err
	}

	conn, err := db.New(dbCfg)
	if err != nil {
		return fmt.Errorf("could not create connector: %w", err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	start := time.Now()
	if err := conn.TestConnection(ctx); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	fmt.Printf("Connection successful (%s, %v)\n", conn.Name(), time.Since(start).Round(time.Millisecond))
	return nil
}

// resolveDatabaseConfig builds a DatabaseConfig from CLI flags if any were
// given, otherwise falls back to whatever was loaded from the config file.
func resolveDatabaseConfig() (config.DatabaseConfig, error) {
	if testDBType != "" {
		return config.DatabaseConfig{
			Type:     testDBType,
			Host:     testHost,
			Port:     testPort,
			Username: testUser,
			Password: testPass,
			Name:     testDBName,
		}, nil
	}

	cfg, err := config.Load()
	if err != nil {
		return config.DatabaseConfig{}, fmt.Errorf("no --type flag given and failed to load config file: %w", err)
	}

	if cfg.Database.Type == "" {
		return config.DatabaseConfig{}, fmt.Errorf("no database configured: pass --type or set database.type in config.yaml")
	}

	return cfg.Database, nil
}
