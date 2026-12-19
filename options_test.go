package logx

import (
	"errors"
	"log/slog"
	"testing"
)

func TestParseLevel(t *testing.T) {
	for in, want := range map[string]slog.Level{
		"debug":  slog.LevelDebug,
		"INFO":   slog.LevelInfo,
		" warn ": slog.LevelWarn,
		"Error":  slog.LevelError,
	} {
		if got, err := ParseLevel(in); err != nil || got != want {
			t.Errorf("ParseLevel(%q) = %v, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "loud", "warning2"} {
		if _, err := ParseLevel(in); err == nil {
			t.Errorf("ParseLevel(%q): expected an error", in)
		}
	}
}

func TestParseFormat(t *testing.T) {
	for in, want := range map[string]Format{
		"json":   FormatJSON,
		" JSON ": FormatJSON,
		"text":   FormatText,
		"Text":   FormatText,
	} {
		if got, err := ParseFormat(in); err != nil || got != want {
			t.Errorf("ParseFormat(%q) = %v, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "xml"} {
		if _, err := ParseFormat(in); err == nil {
			t.Errorf("ParseFormat(%q): expected an error", in)
		}
	}
}

func TestOptionErrorsAreReturnedByNew(t *testing.T) {
	bad := errors.New("bad setting")
	l, err := New(WithDir(t.TempDir()), func(c *config) { c.fail(bad) })
	if !errors.Is(err, bad) {
		t.Fatalf("err = %v, want it to wrap %v", err, bad)
	}
	if l == nil || l.Logger == nil {
		t.Fatal("logger must still be usable")
	}
	defer l.Close()
	l.Info("still works")
}

func TestSeveralErrorsAreJoined(t *testing.T) {
	a, b := errors.New("a"), errors.New("b")
	_, err := New(WithDir(t.TempDir()), func(c *config) { c.fail(a); c.fail(b) })
	if !errors.Is(err, a) || !errors.Is(err, b) {
		t.Fatalf("err = %v, want both a and b", err)
	}
}
