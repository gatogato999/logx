package logx

import (
	"io"
	"log/slog"
)

// Logger is a *slog.Logger plus lifecycle helpers.
type Logger struct {
	*slog.Logger
	closers []io.Closer
	level   *slog.LevelVar
}

// SetLevel changes the minimum level at runtime.
func (l *Logger) SetLevel(lvl slog.Level) {
	l.level.Set(lvl)
}

// Level returns the current minimum level.
func (l *Logger) Level() slog.Level {
	return l.level.Level()
}

// New builds a logger from the defaults and the given options.
// If the log file cannot be opened it returns an error.
func New(opts ...Option) (*Logger, error) {
	cfg := defaults()
	for _, o := range opts {
		o(&cfg)
	}
	lv := new(slog.LevelVar)
	lv.Set(cfg.level)
	hopts := &slog.HandlerOptions{
		Level:     lv,
		AddSource: cfg.addSource,
	}

	l := &Logger{}
	l.level = lv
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
