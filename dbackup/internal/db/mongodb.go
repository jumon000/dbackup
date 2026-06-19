package db

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

// MongoConnector implements Connector for MongoDB databases.
type MongoConnector struct {
	cfg    config.DatabaseConfig
	client *mongo.Client
}

func NewMongoConnector(cfg config.DatabaseConfig) (Connector, error) {
	if cfg.Host == "" {
		return nil, fmt.Errorf("mongodb: database.host is required")
	}
	if cfg.Name == "" {
		return nil, fmt.Errorf("mongodb: database.name is required")
	}
	if cfg.Port == 0 {
		cfg.Port = 27017
	}
	return &MongoConnector{cfg: cfg}, nil
}

func (m *MongoConnector) Name() string {
	return "mongodb"
}

// uri builds a mongodb:// connection string from our config fields.
func (m *MongoConnector) uri() string {
	if m.cfg.Username != "" {
		return fmt.Sprintf("mongodb://%s:%s@%s:%d", m.cfg.Username, m.cfg.Password, m.cfg.Host, m.cfg.Port)
	}
	return fmt.Sprintf("mongodb://%s:%d", m.cfg.Host, m.cfg.Port)
}

func (m *MongoConnector) connect(ctx context.Context) (*mongo.Client, error) {
	if m.client != nil {
		return m.client, nil
	}

	clientOpts := options.Client().ApplyURI(m.uri())

	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, fmt.Errorf("mongodb: failed to connect: %w", err)
	}

	m.client = client
	return client, nil
}

func (m *MongoConnector) TestConnection(ctx context.Context) error {
	client, err := m.connect(ctx)
	if err != nil {
		return err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx, nil); err != nil {
		return fmt.Errorf("mongodb: ping failed: %w", err)
	}

	return nil
}

func (m *MongoConnector) Dump(ctx context.Context, w io.Writer, opts DumpOptions) error {
	switch opts.Type {
	case "incremental", "differential":
		return fmt.Errorf("mongodb: %s backups require oplog tailing; not yet supported by this tool. Use 'full' for now", opts.Type)
	}

	args := []string{
		"--host", m.cfg.Host,
		"--port", fmt.Sprintf("%d", m.cfg.Port),
		"--db", m.cfg.Name,
		"--archive", // write the BSON archive to stdout instead of a directory
	}

	if m.cfg.Username != "" {
		args = append(args, "--username", m.cfg.Username, "--password", m.cfg.Password)
	}

	if len(opts.Tables) == 1 {
		// mongodump supports exactly one --collection per invocation.
		args = append(args, "--collection", opts.Tables[0])
	} else if len(opts.Tables) > 1 {
		return fmt.Errorf("mongodb: only one collection can be specified per dump; got %d", len(opts.Tables))
	}

	cmd := exec.CommandContext(ctx, "mongodump", args...)
	cmd.Stdout = w

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mongodb: mongodump failed: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

func (m *MongoConnector) Restore(ctx context.Context, r io.Reader, opts RestoreOptions) error {
	args := []string{
		"--host", m.cfg.Host,
		"--port", fmt.Sprintf("%d", m.cfg.Port),
		"--db", m.cfg.Name,
		"--archive",
	}

	if m.cfg.Username != "" {
		args = append(args, "--username", m.cfg.Username, "--password", m.cfg.Password)
	}

	if opts.DropExisting {
		args = append(args, "--drop")
	}

	if len(opts.Tables) == 1 {
		args = append(args, "--nsInclude", fmt.Sprintf("%s.%s", m.cfg.Name, opts.Tables[0]))
	} else if len(opts.Tables) > 1 {
		for _, t := range opts.Tables {
			args = append(args, "--nsInclude", fmt.Sprintf("%s.%s", m.cfg.Name, t))
		}
	}

	cmd := exec.CommandContext(ctx, "mongorestore", args...)
	cmd.Stdin = r

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mongodb: mongorestore failed: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

func (m *MongoConnector) Close() error {
	if m.client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := m.client.Disconnect(ctx)
		m.client = nil
		return err
	}
	return nil
}

var _ = strings.TrimSpace
