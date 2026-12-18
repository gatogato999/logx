package logx

import (
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// Logger is a *slog.Logger plus lifecycle helpers.
type Logger struct {
	*slog.Logger
	file *os.File
}

// New opens log/yyyy-mm-dd.log (creating it if needed) and returns a logger
// that appends JSON records to it.
func New() (*Logger, error) {
	if err := os.MkdirAll("log", 0o750); err != nil {
		return nil, err
	}
	name := time.Now().Format("2006-01-02") + ".log"
	f, err := os.OpenFile(filepath.Join("log", name), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, err
	}
	return &Logger{Logger: slog.New(slog.NewJSONHandler(f, nil)), file: f}, nil
}

// Close closes the log file.
func (l *Logger) Close() error {
	return l.file.Close()
}
