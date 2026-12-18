package logx

import (
	"io"
	"log/slog"
	"time"
)

// Logger is a *slog.Logger plus lifecycle helpers.
type Logger struct {
	*slog.Logger
	closers []io.Closer
}

// New returns a logger that appends JSON records to log/yyyy-mm-dd.log and
// switches to a new file when the date changes.
func New() (*Logger, error) {
	w, err := newDailyWriter("log", time.Now)
	if err != nil {
		return nil, err
	}
	return &Logger{Logger: slog.New(slog.NewJSONHandler(w, nil)), closers: []io.Closer{w}}, nil
}

// Close closes the log file. Safe to call more than once.
func (l *Logger) Close() error {
	var first error
	for _, c := range l.closers {
		if err := c.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}
