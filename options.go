package logx

import (
	"time"
)

type config struct {
	dir string
	now func() time.Time
}

func defaults() config {
	return config{
		dir: "log",
		now: time.Now,
	}
}

// Option configures New / Init.
type Option func(*config)

// WithDir sets the log directory.
func WithDir(dir string) Option { return func(c *config) { c.dir = dir } }

// withClock is for tests.
func withClock(now func() time.Time) Option { return func(c *config) { c.now = now } }
