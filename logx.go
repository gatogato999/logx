package logx

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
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

// Init is New followed by slog.SetDefault, so slog.Info(...) and the standard
// log package use the configured logger everywhere in the program.
func Init(opts ...Option) (*Logger, error) {
	l, err := New(opts...)
	slog.SetDefault(l.Logger)
	return l, err
}

// New builds a logger from the defaults and the given options.
// The returned logger is always usable: if the log file cannot be opened,
// records go to stderr, and if an option reports a bad setting that setting
// keeps its default. In both cases the error is returned so the caller can
// decide whether to care. Several problems are combined with errors.Join.
func New(opts ...Option) (*Logger, error) {
	cfg := defaults()
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.dir == "" {
		cfg.dir = defaultDir()
	}
	lv := new(slog.LevelVar)
	lv.Set(cfg.level)
	hopts := &slog.HandlerOptions{
		Level:       lv,
		AddSource:   cfg.addSource,
		ReplaceAttr: newReplacer(cfg.redactKeys),
	}

	l := &Logger{}
	l.level = lv
	var handlers []slog.Handler
	errs := cfg.errs
	if cfg.file {
		w, err := openWriter(cfg)
		if err != nil {
			errs = append(errs, err)
			cfg.console = true // never lose logs silently
		} else {
			l.closers = append(l.closers, w)
			handlers = append(handlers, newHandler(w, cfg.fileFormat, hopts))
		}
	}
	if cfg.console {
		handlers = append(handlers, newHandler(os.Stderr, FormatText, hopts))
	}
	for _, s := range cfg.extra {
		handlers = append(handlers, newHandler(s.w, s.format, hopts))
	}

	lg := slog.New(combine(handlers))

	var attrs []any
	if cfg.service != "" {
		attrs = append(attrs, "service", cfg.service)
	}
	ver := cfg.version
	if ver == "" {
		ver = buildVersion()
	}
	if ver != "" {
		attrs = append(attrs, "version", ver)
	}
	if cfg.hostname {
		if host, err := os.Hostname(); err == nil {
			attrs = append(attrs, "host", host)
		}
	}
	if len(attrs) > 0 {
		lg = lg.With(attrs...)
	}
	l.Logger = lg

	return l, joinErrs(errs)
}

// joinErrs returns nil, the single error itself, or errors.Join of several.
func joinErrs(errs []error) error {
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	}
	return errors.Join(errs...)
}

func newHandler(w io.Writer, f Format, o *slog.HandlerOptions) slog.Handler {
	if f == FormatText {
		return slog.NewTextHandler(w, o)
	}
	return slog.NewJSONHandler(w, o)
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

// combine returns one handler that feeds all the given handlers.
func combine(handlers []slog.Handler) slog.Handler {
	switch len(handlers) {
	case 0:
		return slog.NewTextHandler(io.Discard, nil)
	case 1:
		return handlers[0]
	}
	return &multiHandler{handlers: handlers}
}

// multiHandler records out to several handlers.
type multiHandler struct{ handlers []slog.Handler }

func (m *multiHandler) Enabled(ctx context.Context, l slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, l) {
			return true
		}
	}
	return false
}

func (m *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	var first error
	for _, h := range m.handlers {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}

func (m *multiHandler) WithAttrs(a []slog.Attr) slog.Handler {
	hs := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		hs[i] = h.WithAttrs(a)
	}
	return &multiHandler{hs}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	hs := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		hs[i] = h.WithGroup(name)
	}
	return &multiHandler{hs}
}

func buildVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range bi.Settings {
		if s.Key == "vcs.revision" && s.Value != "" {
			if len(s.Value) > 8 {
				return s.Value[:8]
			}
			return s.Value
		}
	}
	if v := bi.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	return ""
}

// defaultDir is "<executable dir>/log", falling back to the working directory
// for `go run` builds. It does not depend on the process working directory,
// which is often "/" under systemd.
func defaultDir() string {
	dir := "."
	if exe, err := os.Executable(); err == nil {
		dir = filepath.Dir(exe)
		if strings.HasPrefix(dir, os.TempDir()) || strings.Contains(dir, "go-build") {
			if wd, err := os.Getwd(); err == nil {
				dir = wd
			}
		}
	}
	return filepath.Join(dir, "log")
}
