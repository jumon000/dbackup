package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Database     DatabaseConfig     `mapstructure:"database"`
	Backup       BackupConfig       `mapstructure:"backup"`
	Storage      StorageConfig      `mapstructure:"storage"`
	Logging      LoggingConfig      `mapstructure:"logging"`
	Notification NotificationConfig `mapstructure:"notification"`
	Schedule     ScheduleConfig     `mapstructure:"schedule"`
}

type DatabaseConfig struct {
	Type     string `mapstructure:"type"` // mysql, postgres, mongodb, sqlite
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`    // database name, or file path for sqlite
	SSLMode  string `mapstructure:"sslmode"` // postgres-specific, e.g. "disable" or "require"
}

type BackupConfig struct {
	Type      string   `mapstructure:"type"` // full, incremental, differential
	Compress  bool     `mapstructure:"compress"`
	OutputDir string   `mapstructure:"output_dir"` // staging dir before upload to storage
	Tables    []string `mapstructure:"tables"`     // optional: limit backup to specific tables/collections
}

type StorageConfig struct {
	Type  string      `mapstructure:"type"` // local, s3, gcs, azure
	Local LocalConfig `mapstructure:"local"`
	S3    S3Config    `mapstructure:"s3"`
	GCS   GCSConfig   `mapstructure:"gcs"`
	Azure AzureConfig `mapstructure:"azure"`
}

type LocalConfig struct {
	Path string `mapstructure:"path"`
}

type S3Config struct {
	Bucket    string `mapstructure:"bucket"`
	Region    string `mapstructure:"region"`
	Prefix    string `mapstructure:"prefix"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
}

type GCSConfig struct {
	Bucket          string `mapstructure:"bucket"`
	Prefix          string `mapstructure:"prefix"`
	CredentialsFile string `mapstructure:"credentials_file"`
}

type AzureConfig struct {
	Container   string `mapstructure:"container"`
	AccountName string `mapstructure:"account_name"`
	AccountKey  string `mapstructure:"account_key"`
	Prefix      string `mapstructure:"prefix"`
}

type LoggingConfig struct {
	FilePath string `mapstructure:"file_path"`
	Level    string `mapstructure:"level"` // debug, info, warn, error
}

type NotificationConfig struct {
	SlackWebhookURL string `mapstructure:"slack_webhook_url"`
	Enabled         bool   `mapstructure:"enabled"`
}

type ScheduleConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Cron    string `mapstructure:"cron"` // e.g. "0 2 * * *" = every day at 2 AM
}

func Load() (*Config, error) {
	var cfg Config

	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	switch c.Database.Type {
	case "mysql", "postgres", "mongodb", "sqlite":
	case "":
		return fmt.Errorf("database.type is required (mysql, postgres, mongodb, sqlite)")
	default:
		return fmt.Errorf("unsupported database type: %q", c.Database.Type)
	}

	if c.Database.Type != "sqlite" && c.Database.Host == "" {
		return fmt.Errorf("database.host is required for %s", c.Database.Type)
	}

	if c.Database.Name == "" {
		return fmt.Errorf("database.name is required")
	}

	switch c.Storage.Type {
	case "local", "s3", "gcs", "azure", "":
	default:
		return fmt.Errorf("unsupported storage type: %q", c.Storage.Type)
	}

	return nil
}
