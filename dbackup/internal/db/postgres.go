package db

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	_ "github.com/lib/pq"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

// PostgresConnector implements Connector for PostgreSQL databases.
type PostgresConnector struct {
	cfg  config.DatabaseConfig
	conn *sql.DB
}

func NewPostgresConnector(cfg config.DatabaseConfig) (Connector, error) {
	if cfg.Host == "" {
		return nil, fmt.Errorf("postgres: database.host is required")
	}
	if cfg.Name == "" {
		return nil, fmt.Errorf("postgres: database.name is required")
	}
	if cfg.Port == 0 {
		cfg.Port = 5432
	}
	if cfg.SSLMode == "" {
		cfg.SSLMode = "disable"
	}
	return &PostgresConnector{cfg: cfg}, nil
}

func (p *PostgresConnector) Name() string {
	return "postgres"
}

func (p *PostgresConnector) dsn() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		p.cfg.Host, p.cfg.Port, p.cfg.Username, p.cfg.Password, p.cfg.Name, p.cfg.SSLMode)
}

func (p *PostgresConnector) open() (*sql.DB, error) {
	if p.conn != nil {
		return p.conn, nil
	}

	conn, err := sql.Open("postgres", p.dsn())
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to open connection: %w", err)
	}

	p.conn = conn
	return conn, nil
}

func (p *PostgresConnector) TestConnection(ctx context.Context) error {
	conn, err := p.open()
	if err != nil {
		return err
	}

	if err := conn.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres: ping failed: %w", err)
	}

	return nil
}

// env builds the environment for pg_dump/psql subprocesses, passing the
// password via PGPASSWORD rather than a command-line flag (command-line
// args are visible to other users on the system via `ps`, env vars of a
// child process generally are not).
func (p *PostgresConnector) env() []string {
	env := os.Environ()
	if p.cfg.Password != "" {
		env = append(env, "PGPASSWORD="+p.cfg.Password)
	}
	return env
}

func (p *PostgresConnector) Dump(ctx context.Context, w io.Writer, opts DumpOptions) error {
	switch opts.Type {
	case "incremental", "differential":
		return fmt.Errorf("postgres: %s backups require WAL archiving; not yet supported by this tool. Use 'full' for now", opts.Type)
	}

	args := []string{
		"-h", p.cfg.Host,
		"-p", fmt.Sprintf("%d", p.cfg.Port),
		"-U", p.cfg.Username,
		"-d", p.cfg.Name,
		"--no-password",
		"--format=plain",
	}

	if len(opts.Tables) > 0 {
		for _, t := range opts.Tables {
			if err := validateIdentifier(t); err != nil {
				return err
			}
			args = append(args, "-t", t)
		}
	}

	cmd := exec.CommandContext(ctx, "pg_dump", args...)
	cmd.Env = p.env()
	cmd.Stdout = w

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("postgres: pg_dump failed: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

func (p *PostgresConnector) Restore(ctx context.Context, r io.Reader, opts RestoreOptions) error {
	if len(opts.Tables) > 0 {
		return p.restoreSelective(ctx, r, opts.Tables)
	}

	args := []string{
		"-h", p.cfg.Host,
		"-p", fmt.Sprintf("%d", p.cfg.Port),
		"-U", p.cfg.Username,
		"-d", p.cfg.Name,
		"--no-password",
	}

	cmd := exec.CommandContext(ctx, "psql", args...)
	cmd.Env = p.env()
	cmd.Stdin = r

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("postgres: restore failed: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

// restoreSelective filters a plain-format SQL dump down to statements
// touching the requested tables before piping it into psql.
func (p *PostgresConnector) restoreSelective(ctx context.Context, r io.Reader, tables []string) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("postgres: failed to read backup stream: %w", err)
	}

	wanted := make(map[string]bool, len(tables))
	for _, t := range tables {
		wanted[t] = true
	}

	var filtered strings.Builder
	for _, stmt := range strings.Split(string(data), ";\n") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if statementTargetsTable(stmt, wanted) {
			filtered.WriteString(stmt)
			filtered.WriteString(";\n")
		}
	}

	args := []string{
		"-h", p.cfg.Host,
		"-p", fmt.Sprintf("%d", p.cfg.Port),
		"-U", p.cfg.Username,
		"-d", p.cfg.Name,
		"--no-password",
	}

	cmd := exec.CommandContext(ctx, "psql", args...)
	cmd.Env = p.env()
	cmd.Stdin = strings.NewReader(filtered.String())

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("postgres: selective restore failed: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

func (p *PostgresConnector) Close() error {
	if p.conn != nil {
		err := p.conn.Close()
		p.conn = nil
		return err
	}
	return nil
}
