package logx

import (
	"log/slog"
	"time"
)

type config struct {
	dir       string
	now       func() time.Time
	level     slog.Level
	addSource bool
	console   bool
}

func defaults() config {
	return config{
		dir:   "log",
		now:   time.Now,
		level: slog.LevelInfo,
	}
}

// Option configures New / Init.
type Option func(*config)

// WithDir sets the log directory.
func WithDir(dir string) Option { return func(c *config) { c.dir = dir } }

// withClock is for tests.
func withClock(now func() time.Time) Option { return func(c *config) { c.now = now } }

// WithLevel sets the minimum level (default Info).
// It can be changed later with Logger.SetLevel.
func WithLevel(lvl slog.Level) Option { return func(c *config) { c.level = lvl } }

// WithAddSource adds file:line of the log call to every record.
func WithAddSource(b bool) Option { return func(c *config) { c.addSource = b } }

// WithConsole turns human-readable stderr output on or off (default off).
func WithConsole(b bool) Option { return func(c *config) { c.console = b } }
