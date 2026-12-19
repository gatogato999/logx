package logx

import (
	"log/slog"
	"reflect"
	"testing"
)

func mapGetter(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestWithLookupAppliesSettings(t *testing.T) {
	c := defaults()
	WithLookup(mapGetter(map[string]string{
		"level":       "debug",
		"console":     "yes",
		"file":        "off",
		"dir":         "/var/log/app",
		"format":      "text",
		"add_source":  "1",
		"hostname":    "TRUE",
		"redact_keys": "iban, nid,,",
	}))(&c)

	if len(c.errs) != 0 {
		t.Fatalf("unexpected errors: %v", c.errs)
	}
	if c.level != slog.LevelDebug || !c.console || c.file || c.dir != "/var/log/app" ||
		c.fileFormat != FormatText || !c.addSource || !c.hostname {
		t.Fatalf("settings not applied: %+v", c)
	}
	if want := []string{"iban", "nid"}; !reflect.DeepEqual(c.redactKeys, want) {
		t.Fatalf("redactKeys = %v, want %v", c.redactKeys, want)
	}
}

func TestWithLookupEmptyKeepsDefaults(t *testing.T) {
	c := defaults()
	WithLookup(mapGetter(map[string]string{"level": "  ", "dir": ""}))(&c)
	d := defaults()
	if len(c.errs) != 0 || c.level != d.level || c.console != d.console || c.file != d.file ||
		c.dir != d.dir || c.fileFormat != d.fileFormat {
		t.Fatalf("defaults changed: %+v", c)
	}
}

func TestWithLookupBadValuesAreReportedAndSkipped(t *testing.T) {
	c := defaults()
	WithLookup(mapGetter(map[string]string{
		"level":   "loud",
		"console": "maybe",
		"format":  "xml",
	}))(&c)

	if len(c.errs) != 3 {
		t.Fatalf("got %d errors, want 3: %v", len(c.errs), c.errs)
	}
	d := defaults()
	if c.level != d.level || c.console != d.console || c.fileFormat != d.fileFormat {
		t.Fatalf("bad values must not be applied: %+v", c)
	}
}

func TestWithLookupNilIsIgnored(t *testing.T) {
	c := defaults()
	WithLookup(nil)(&c)
	if len(c.errs) != 0 {
		t.Fatalf("unexpected errors: %v", c.errs)
	}
}

func TestWithLookupOrderDecidesWhoWins(t *testing.T) {
	get := mapGetter(map[string]string{"level": "debug"})

	c := defaults()
	WithLevel(slog.LevelError)(&c)
	WithLookup(get)(&c)
	if c.level != slog.LevelDebug {
		t.Errorf("lookup last: level = %v, want debug", c.level)
	}

	c = defaults()
	WithLookup(get)(&c)
	WithLevel(slog.LevelError)(&c)
	if c.level != slog.LevelError {
		t.Errorf("code last: level = %v, want error", c.level)
	}
}

func TestNewWithBadLookupValueStillLogs(t *testing.T) {
	l, err := New(
		WithDir(t.TempDir()),
		WithLookup(mapGetter(map[string]string{"level": "loud"})),
	)
	if err == nil {
		t.Fatal("expected an error for the bad level")
	}
	if l == nil || l.Logger == nil {
		t.Fatal("logger must still be usable")
	}
	defer l.Close()
	if l.Level() != slog.LevelInfo {
		t.Errorf("level = %v, want the default info", l.Level())
	}
	l.Info("still logging")
}
