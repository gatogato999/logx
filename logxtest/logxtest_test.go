package logxtest_test

import (
	"testing"

	"github.com/gatogato999/logx/logxtest"
)

func TestNewAndLines(t *testing.T) {
	lg, buf := logxtest.New()
	lg.Info("hello", "k", "v")
	lg.Debug("debug is on")

	lines := logxtest.Lines(buf)
	if len(lines) != 2 {
		t.Fatalf("want 2 lines, got %v", lines)
	}
	if lines[0]["msg"] != "hello" || lines[0]["k"] != "v" {
		t.Errorf("unexpected line: %v", lines[0])
	}
	if _, ok := lines[0]["time"]; ok {
		t.Error("time must be dropped")
	}
}
