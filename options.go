package logx

import (
	"io"
	"log/slog"
	"time"
)

// Format selects how a log sink encodes records.
type Format int

const (
	// FormatJSON writes one JSON object per line (default for files).
	FormatJSON Format = iota
	// FormatText writes slog's key=value text format (used for the console).
	FormatText
)

type sink struct {
	w      io.Writer
	format Format
}

type config struct {
	dir        string
	now        func() time.Time
	level      slog.Level
	addSource  bool
	console    bool
	fileFormat Format
	extra      []sink
	file       bool
	service    string
	version    string
	hostname   bool
	redactKeys []string
}

func defaults() config {
	return config{
		now:        time.Now,
		level:      slog.LevelInfo,
		file:       true,
		fileFormat: FormatJSON,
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

// WithFile turns file logging on or off (default on).
// Turn it off when the log need to stdout/stderr only.
func WithFile(b bool) Option { return func(c *config) { c.file = b } }

// WithFileFormat selects the file encoding (default FormatJSON).
func WithFileFormat(f Format) Option { return func(c *config) { c.fileFormat = f } }

// WithWriter adds an extra sink. Useful for tests or shipping logs elsewhere.
func WithWriter(w io.Writer, f Format) Option {
	return func(c *config) { c.extra = append(c.extra, sink{w, f}) }
}

// WithService adds a "service" field to every record.
func WithService(name string) Option { return func(c *config) { c.service = name } }

// WithVersion adds a "version" field.
// If omitted, the VCS revision from the build info is used when available.
func WithVersion(name string) Option { return func(c *config) { c.version = name } }

// WithHostname turns the "host" field on or off (default off).
func WithHostname(b bool) Option { return func(c *config) { c.hostname = b } }

// WithRedactKeys extends the built-in list of attribute keys whose values are
// replaced by <first-4-chars>+[REDACTED]. Matching ignores case, '_', '-' and spaces.
func WithRedactKeys(keys ...string) Option {
	return func(c *config) { c.redactKeys = append(c.redactKeys, keys...) }
}
