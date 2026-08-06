package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "INFO"
	}
}

func parseLevel(s string) Level {
	switch s {
	case "debug":
		return LevelDebug
	case "warn":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

// Logger writes leveled log lines to stdout and, optionally, a log file.
type Logger struct {
	minLevel Level
	out      io.Writer
	file     *os.File
}

// New creates a Logger. If filePath is empty, logging goes to stdout only.
func New(filePath string, levelStr string) (*Logger, error) {
	l := &Logger{minLevel: parseLevel(levelStr), out: os.Stdout}

	if filePath != "" {
		if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
			return nil, fmt.Errorf("logger: failed to create log directory: %w", err)
		}
		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, fmt.Errorf("logger: failed to open log file: %w", err)
		}
		l.file = f
	}

	return l, nil
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	if level < l.minLevel {
		return
	}
	msg := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("[%s] %s %s\n", time.Now().Format(time.RFC3339), level.String(), msg)
	fmt.Fprint(l.out, line)
	if l.file != nil {
		fmt.Fprint(l.file, line)
	}
}

func (l *Logger) Debug(format string, args ...interface{}) { l.log(LevelDebug, format, args...) }
func (l *Logger) Info(format string, args ...interface{})  { l.log(LevelInfo, format, args...) }
func (l *Logger) Warn(format string, args ...interface{})  { l.log(LevelWarn, format, args...) }
func (l *Logger) Error(format string, args ...interface{}) { l.log(LevelError, format, args...) }

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// OperationResult summarizes a single backup or restore run, for logging
// and Slack notification purposes.
type OperationResult struct {
	Operation  string // "backup" or "restore"
	DBType     string
	StartTime  time.Time
	EndTime    time.Time
	Success    bool
	Err        error
	BytesOut   int64
	OutputPath string
}

func (r OperationResult) Duration() time.Duration {
	return r.EndTime.Sub(r.StartTime)
}

func (l *Logger) LogResult(r OperationResult) {
	if r.Success {
		l.Info("%s completed: db=%s output=%s size=%d bytes duration=%s",
			r.Operation, r.DBType, r.OutputPath, r.BytesOut, r.Duration().Round(time.Millisecond))
		return
	}
	l.Error("%s failed: db=%s duration=%s error=%v",
		r.Operation, r.DBType, r.Duration().Round(time.Millisecond), r.Err)
}
