package db

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"os/exec"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

// MySQLConnector implements Connector for MySQL/MariaDB databases.
type MySQLConnector struct {
	cfg  config.DatabaseConfig
	conn *sql.DB
}

func NewMySQLConnector(cfg config.DatabaseConfig) (Connector, error) {
	if cfg.Host == "" {
		return nil, fmt.Errorf("mysql: database.host is required")
	}
	if cfg.Name == "" {
		return nil, fmt.Errorf("mysql: database.name is required")
	}
	if cfg.Port == 0 {
		cfg.Port = 3306
	}
	return &MySQLConnector{cfg: cfg}, nil
}

func (m *MySQLConnector) Name() string {
	return "mysql"
}

// dsn builds the driver-specific connection string from our config fields.
func (m *MySQLConnector) dsn() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
		m.cfg.Username, m.cfg.Password, m.cfg.Host, m.cfg.Port, m.cfg.Name)
}

func (m *MySQLConnector) open() (*sql.DB, error) {
	if m.conn != nil {
		return m.conn, nil
	}

	conn, err := sql.Open("mysql", m.dsn())
	if err != nil {
		return nil, fmt.Errorf("mysql: failed to open connection: %w", err)
	}

	m.conn = conn
	return conn, nil
}

func (m *MySQLConnector) TestConnection(ctx context.Context) error {
	conn, err := m.open()
	if err != nil {
		return err
	}

	if err := conn.PingContext(ctx); err != nil {
		return fmt.Errorf("mysql: ping failed: %w", err)
	}

	return nil
}

func (m *MySQLConnector) Dump(ctx context.Context, w io.Writer, opts DumpOptions) error {
	args := []string{
		"-h", m.cfg.Host,
		"-P", fmt.Sprintf("%d", m.cfg.Port),
		"-u", m.cfg.Username,
		"--single-transaction",
		"--routines",
		"--triggers",
	}

	if m.cfg.Password != "" {
		args = append(args, fmt.Sprintf("-p%s", m.cfg.Password))
	}

	switch opts.Type {
	case "incremental", "differential":
		return fmt.Errorf("mysql: %s backups require binary log access; not yet supported by this tool. Use 'full' for now", opts.Type)
	}

	args = append(args, m.cfg.Name)

	if len(opts.Tables) > 0 {
		for _, t := range opts.Tables {
			if err := validateIdentifier(t); err != nil {
				return err
			}
		}
		args = append(args, opts.Tables...)
	}

	cmd := exec.CommandContext(ctx, "mysqldump", args...)
	cmd.Stdout = w

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mysql: mysqldump failed: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

func (m *MySQLConnector) Restore(ctx context.Context, r io.Reader, opts RestoreOptions) error {
	args := []string{
		"-h", m.cfg.Host,
		"-P", fmt.Sprintf("%d", m.cfg.Port),
		"-u", m.cfg.Username,
	}

	if m.cfg.Password != "" {
		args = append(args, fmt.Sprintf("-p%s", m.cfg.Password))
	}

	args = append(args, m.cfg.Name)

	if len(opts.Tables) > 0 {
		return m.restoreSelective(ctx, r, opts.Tables)
	}

	cmd := exec.CommandContext(ctx, "mysql", args...)
	cmd.Stdin = r

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mysql: restore failed: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

// restoreSelective reads the full dump and only pipes through statements
// that reference the requested tables, since the mysql CLI itself has no
// "restore only these tables" flag.
func (m *MySQLConnector) restoreSelective(ctx context.Context, r io.Reader, tables []string) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("mysql: failed to read backup stream: %w", err)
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
		"-h", m.cfg.Host,
		"-P", fmt.Sprintf("%d", m.cfg.Port),
		"-u", m.cfg.Username,
	}
	if m.cfg.Password != "" {
		args = append(args, fmt.Sprintf("-p%s", m.cfg.Password))
	}
	args = append(args, m.cfg.Name)

	cmd := exec.CommandContext(ctx, "mysql", args...)
	cmd.Stdin = strings.NewReader(filtered.String())

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mysql: selective restore failed: %w (stderr: %s)", err, stderr.String())
	}

	return nil
}

func (m *MySQLConnector) Close() error {
	if m.conn != nil {
		err := m.conn.Close()
		m.conn = nil
		return err
	}
	return nil
}
