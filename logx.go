package logx

import (
	"io"
	"log/slog"
)

// Logger is a *slog.Logger plus lifecycle helpers.
type Logger struct {
	*slog.Logger
	closers []io.Closer
}

// New builds a logger from the defaults and the given options.
// If the log file cannot be opened it returns an error.
func New(opts ...Option) (*Logger, error) {
	cfg := defaults()
	for _, o := range opts {
		o(&cfg)
	}
	hopts := &slog.HandlerOptions{}
	l := &Logger{}
	w, err := openWriter(cfg)
	if err != nil {
		return nil, err
	}
	l.closers = append(l.closers, w)
	l.Logger = slog.New(slog.NewJSONHandler(w, hopts))
	return l, nil
}

// openWriter creates the daily file writer from the configuration.
func openWriter(cfg config) (*dailyWriter, error) {
	return newDailyWriter(cfg.dir, cfg.now)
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
