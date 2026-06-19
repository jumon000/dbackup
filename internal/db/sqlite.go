package db

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/jumon000/dbackup/dbackup/internal/config"
)

type SQLiteConnector struct {
	cfg  config.DatabaseConfig
	conn *sql.DB
}

func NewSQLiteConnector(cfg config.DatabaseConfig) (*SQLiteConnector, error) {
	if cfg.Name == "" {
		return nil, fmt.Errorf("database.name is required for sqlite")
	}

	return &SQLiteConnector{cfg: cfg}, nil
}
func (s *SQLiteConnector) Name() string {
	return "sqlite"
}

func (s *SQLiteConnector) open() (*sql.DB, error) {
	if s.conn != nil {
		return s.conn, nil
	}

	conn, err := sql.Open("sqlite", s.cfg.Name)
	if err != nil {
		return nil, fmt.Errorf("sqlite: failed to open database: %w", err)
	}

	s.conn = conn
	return conn, nil
}

func (s *SQLiteConnector) TestConnection(ctx context.Context) error {
	if _, err := os.Stat(s.cfg.Name); err != nil {
		return fmt.Errorf("sqlite: database file not found: %w", err)
	}

	conn, err := s.open()
	if err != nil {
		return err
	}

	if err := conn.PingContext(ctx); err != nil {
		return fmt.Errorf("sqlite: ping failed: %w", err)
	}

	return nil
}

func (s *SQLiteConnector) Dump(ctx context.Context, w io.Writer, opts DumpOptions) error {
	conn, err := s.open()
	if err != nil {
		return err
	}

	if len(opts.Tables) > 0 {
		return s.dumpTables(ctx, conn, w, opts.Tables)
	}

	return s.dumpFull(ctx, conn, w)
}

func (s *SQLiteConnector) dumpFull(ctx context.Context, conn *sql.DB, w io.Writer) error {
	tmpFile, err := os.CreateTemp("", "dbackup-sqlite-*.db")
	if err != nil {
		return fmt.Errorf("sqlite: failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	vacuumSQL := fmt.Sprintf("VACUUM INTO '%s'", tmpPath)
	if _, err := conn.ExecContext(ctx, vacuumSQL); err != nil {
		return fmt.Errorf("sqlite: VACUUM INTO failed: %w", err)
	}

	f, err := os.Open(tmpPath)
	if err != nil {
		return fmt.Errorf("sqlite: failed to open snapshot: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(w, f); err != nil {
		return fmt.Errorf("sqlite: failed to write snapshot: %w", err)
	}

	return nil
}

func (s *SQLiteConnector) dumpTables(ctx context.Context, conn *sql.DB, w io.Writer, tables []string) error {
	for _, table := range tables {
		if err := validateIdentifier(table); err != nil {
			return err
		}

		var createSQL string
		row := conn.QueryRowContext(ctx,
			"SELECT sql FROM sqlite_master WHERE type='table' AND name=?", table)
		if err := row.Scan(&createSQL); err != nil {
			return fmt.Errorf("sqlite: table %q not found: %w", table, err)
		}

		if _, err := fmt.Fprintf(w, "%s;\n", createSQL); err != nil {
			return err
		}

		if err := dumpTableRows(ctx, conn, w, table); err != nil {
			return err
		}
	}

	return nil
}

func dumpTableRows(ctx context.Context, conn *sql.DB, w io.Writer, table string) error {
	rows, err := conn.QueryContext(ctx, fmt.Sprintf("SELECT * FROM %s", table))
	if err != nil {
		return fmt.Errorf("sqlite: failed to query table %q: %w", table, err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("sqlite: failed to read columns: %w", err)
	}

	values := make([]interface{}, len(cols))
	ptrs := make([]interface{}, len(cols))
	for i := range values {
		ptrs[i] = &values[i]
	}

	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("sqlite: failed to scan row: %w", err)
		}

		valStrs := make([]string, len(values))
		for i, v := range values {
			valStrs[i] = formatSQLValue(v)
		}

		_, err := fmt.Fprintf(w, "INSERT INTO %s (%s) VALUES (%s);\n",
			table, strings.Join(cols, ", "), strings.Join(valStrs, ", "))
		if err != nil {
			return err
		}
	}

	return rows.Err()
}

func formatSQLValue(v interface{}) string {
	switch val := v.(type) {
	case nil:
		return "NULL"
	case []byte:
		return "'" + strings.ReplaceAll(string(val), "'", "''") + "'"
	case string:
		return "'" + strings.ReplaceAll(val, "'", "''") + "'"
	case int64:
		return fmt.Sprintf("%d", val)
	case float64:
		return fmt.Sprintf("%v", val)
	default:
		return fmt.Sprintf("'%v'", val)
	}
}

func validateIdentifier(name string) error {
	if name == "" {
		return fmt.Errorf("table name cannot be empty")
	}
	for _, r := range name {
		isLetter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		isDigit := r >= '0' && r <= '9'
		if !isLetter && !isDigit && r != '_' {
			return fmt.Errorf("invalid table name: %q", name)
		}
	}
	return nil
}

func (s *SQLiteConnector) Restore(ctx context.Context, r io.Reader, opts RestoreOptions) error {
	if len(opts.Tables) == 0 {
		return s.restoreFull(r, opts)
	}
	return s.restoreTables(ctx, r, opts.Tables)
}

func (s *SQLiteConnector) restoreFull(r io.Reader, opts RestoreOptions) error {
	if s.conn != nil {
		s.conn.Close()
		s.conn = nil
	}

	if opts.DropExisting {
		if err := os.Remove(s.cfg.Name); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("sqlite: failed to remove existing database: %w", err)
		}
	}

	tmpPath := s.cfg.Name + ".restoring"
	out, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("sqlite: failed to create restore target: %w", err)
	}

	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("sqlite: failed to write restored data: %w", err)
	}
	out.Close()

	if err := os.Rename(tmpPath, s.cfg.Name); err != nil {
		return fmt.Errorf("sqlite: failed to finalize restored database: %w", err)
	}

	return nil
}

func (s *SQLiteConnector) restoreTables(ctx context.Context, r io.Reader, tables []string) error {
	conn, err := s.open()
	if err != nil {
		return err
	}

	wanted := make(map[string]bool, len(tables))
	for _, t := range tables {
		wanted[t] = true
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("sqlite: failed to read backup stream: %w", err)
	}

	statements := strings.Split(string(data), ";\n")

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		if !statementTargetsTable(stmt, wanted) {
			continue
		}

		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("sqlite: failed to execute statement: %w\nstatement: %s", err, stmt)
		}
	}

	return nil
}

func statementTargetsTable(stmt string, wanted map[string]bool) bool {
	upper := strings.ToUpper(stmt)
	for table := range wanted {
		if strings.Contains(upper, strings.ToUpper(table)) {
			return true
		}
	}
	return false
}

func (s *SQLiteConnector) Close() error {
	if s.conn != nil {
		err := s.conn.Close()
		s.conn = nil
		return err
	}
	return nil
}
