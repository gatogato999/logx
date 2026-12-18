package logx

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeClock lets tests cross midnight without sleeping. Times are in the
// local zone, which is the writer's default day boundary.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func newClock(year int, month time.Month, day, hour, min int) *fakeClock {
	return &fakeClock{t: time.Date(year, month, day, hour, min, 0, 0, time.Local)}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// openTestWriter hides the constructor signature, which grows over time.
func openTestWriter(dir string, clk *fakeClock, keepDays int) (*dailyWriter, error) {
	return newDailyWriter(dir, clk.now)
}

func newTestWriter(t *testing.T, dir string, clk *fakeClock, keepDays int) *dailyWriter {
	t.Helper()
	w, err := openTestWriter(dir, clk, keepDays)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

func TestWriterSwitchesFileAtMidnight(t *testing.T) {
	dir := t.TempDir()
	clk := newClock(2026, 12, 10, 23, 59)
	w := newTestWriter(t, dir, clk, 0)

	_, _ = w.Write([]byte("before midnight\n"))
	clk.t = clk.t.Add(2 * time.Minute)
	_, _ = w.Write([]byte("after midnight\n"))

	if got := read(t, filepath.Join(dir, "2026-12-10.log")); got != "before midnight\n" {
		t.Errorf("day 1 file = %q", got)
	}
	if got := read(t, filepath.Join(dir, "2026-12-11.log")); got != "after midnight\n" {
		t.Errorf("day 2 file = %q", got)
	}
}

func TestWriterAppendsToExistingFile(t *testing.T) {
	dir := t.TempDir()
	clk := newClock(2026, 12, 10, 10, 0)
	for _, line := range []string{"first run\n", "second run\n"} {
		w, err := openTestWriter(dir, clk, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(line))
		_ = w.Close()
	}
	if got := read(t, filepath.Join(dir, "2026-12-10.log")); got != "first run\nsecond run\n" {
		t.Errorf("file = %q", got)
	}
}

func TestNewWriterFailsWhenDirIsAFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "afile")
	_ = os.WriteFile(f, []byte("x"), 0o600)
	if _, err := openTestWriter(
		filepath.Join(f, "sub"),
		newClock(2026, 12, 10, 10, 0),
		0,
	); err == nil {
		t.Error("expected an error")
	}
}

func TestWriteAfterCloseFails(t *testing.T) {
	w := newTestWriter(t, t.TempDir(), newClock(2026, 12, 10, 10, 0), 0)
	_ = w.Close()
	if _, err := w.Write([]byte("x")); err == nil {
		t.Error("write after Close should fail")
	}
}
