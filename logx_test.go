package logx

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTest builds a logger writing into a temp dir with a fixed clock and
// returns a function that reads today's file.
func newTest(t *testing.T, opts ...Option) (*Logger, func() string) {
	t.Helper()
	dir := t.TempDir()
	clk := newClock(2026, 12, 10, 12, 0)
	all := append([]Option{WithDir(dir), withClock(clk.now)}, opts...)
	l, err := New(all...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	name := clk.t.Format("2006-01-02") + ".log"
	return l, func() string { return read(t, filepath.Join(dir, name)) }
}

func TestNewWritesJSONToDailyFile(t *testing.T) {
	l, file := newTest(t)
	l.Info("hello", "k", "v")
	out := file()
	for _, want := range []string{`"level":"INFO"`, `"msg":"hello"`, `"k":"v"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
}

func TestSetLevelAtRuntime(t *testing.T) {
	l, file := newTest(t)
	l.Debug("hidden")
	l.SetLevel(slog.LevelDebug)
	l.Debug("shown")
	if l.Level() != slog.LevelDebug {
		t.Errorf("Level() = %v", l.Level())
	}
	if out := file(); strings.Contains(out, "hidden") || !strings.Contains(out, "shown") {
		t.Fatalf("level switch failed: %s", out)
	}
}

func TestWithLevelAndSource(t *testing.T) {
	l, file := newTest(t, WithLevel(slog.LevelWarn), WithAddSource(true))
	l.Info("hidden")
	l.Warn("shown")
	out := file()
	if strings.Contains(out, "hidden") || !strings.Contains(out, `"source"`) {
		t.Errorf("unexpected: %s", out)
	}
}

func TestConsoleDoesNotAffectFile(t *testing.T) {
	l, file := newTest(t, WithConsole(true))
	l.Info("both places")
	if !strings.Contains(file(), "both places") {
		t.Error("file sink lost the record")
	}
}

func TestExtraWriterAndTextFormat(t *testing.T) {
	var buf bytes.Buffer
	l, file := newTest(t, WithFileFormat(FormatText), WithWriter(&buf, FormatJSON))
	l.Info("hi")
	if !strings.Contains(file(), "level=INFO") {
		t.Errorf("file should be text: %s", file())
	}
	if !strings.Contains(buf.String(), `"msg":"hi"`) {
		t.Errorf("extra writer should get JSON: %s", buf.String())
	}
}

func TestFileCanBeDisabled(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	l, err := New(WithDir(dir), WithFile(false), WithWriter(&buf, FormatJSON))
	if err != nil {
		t.Fatal(err)
	}
	l.Info("only in buffer")
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("no file expected, got %v", entries)
	}
	if !strings.Contains(buf.String(), "only in buffer") {
		t.Error("buffer sink got nothing")
	}
}

func TestStandardFields(t *testing.T) {
	l, file := newTest(t, WithService("svc"), WithVersion("v1"), WithHostname(true))
	host, err := os.Hostname()
	if err != nil {
		t.Fatal("couldn't get the hostname")
	}
	l.Info("x")
	out := file()
	for _, want := range []string{`"service":"svc"`, `"version":"v1"`, fmt.Sprintf(`"host":"%s"`, host)} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
}

func TestFileFailureStillReturnsUsableLogger(t *testing.T) {
	// a regular file where the log directory should be
	bad := filepath.Join(t.TempDir(), "afile")
	_ = os.WriteFile(bad, []byte("x"), 0o600)
	l, err := New(WithDir(filepath.Join(bad, "sub")))
	if err == nil {
		t.Fatal("expected an error")
	}
	if l == nil || l.Logger == nil {
		t.Fatal("logger must still be usable")
	}
	l.Info("goes to stderr, must not panic")
}

func TestInitSetsDefaultLogger(t *testing.T) {
	prev := slog.Default()
	defer slog.SetDefault(prev)

	dir := t.TempDir()
	clk := newClock(2026, 12, 10, 12, 0)
	l, err := Init(WithDir(dir), withClock(clk.now))
	if err != nil {
		t.Fatal(err)
	}
	slog.Info("via default")
	_ = l.Close()
	if !strings.Contains(read(t, filepath.Join(dir, "2026-12-10.log")), "via default") {
		t.Error("slog.Info should reach the log file")
	}
}

func TestDefaultDirEndsWithLog(t *testing.T) {
	if got := defaultDir(); filepath.Base(got) != "log" || !filepath.IsAbs(got) {
		t.Errorf("defaultDir() = %q", got)
	}
}

func TestRedaction(t *testing.T) {
	l, file := newTest(t, WithRedactKeys("iban"))
	l.Info("login", "Password", "hunter2", "API_KEY", "k", "iban", "SD123", "user", "ann")
	out := file()
	for _, secret := range []string{"hunter2", "SD123", `"k"`} {
		if strings.Contains(out, secret) {
			t.Errorf("secret %q leaked: %s", secret, out)
		}
	}
	if !strings.Contains(out, `"user":"ann"`) {
		t.Errorf("normal field lost: %s", out)
	}
	if strings.Count(out, "[REDACTED]") != 3 {
		t.Errorf("expected 3 redactions: %s", out)
	}
}

func TestMaskBody(t *testing.T) {
	in := `{"mdn":"249912345678","otp":"1234","nested":{"Password":"p","n":12345678901234567890},"list":[{"token":"t"}]}`
	out := MaskBody([]byte(in), 0, "otp")
	// t.Logf("\n\n\n output is %s \n\n\n", out)
	for _, leak := range []string{`"1234"`, `"p"`, `"t"`} {
		if strings.Contains(out, leak) {
			t.Errorf("leak %s in %s", leak, out)
		}
	}
	if !strings.Contains(out, "249912345678") || !strings.Contains(out, "12345678901234567890") {
		t.Errorf("non-secret data altered: %s", out)
	}
	cut := MaskBody([]byte(strings.Repeat("é", 100)), 11)
	if !strings.Contains(cut, "more bytes") {
		t.Errorf("not truncated: %s", cut)
	}
	if got := MaskBody([]byte("not json"), 0); got != "not json" {
		t.Errorf("plain body changed: %s", got)
	}
}

func TestErrorAttrs(t *testing.T) {
	l, file := newTest(t)
	err := WithAttrs(fmt.Errorf("wrap: %w", errors.New("boom")), "refrence", "qwertyuiop999")
	l.Error("failed", "error", err)
	// t.Logf("\n\n\n output is %s \n\n\n", file())
	if want := `"error":{"message":"wrap: boom","refrence":"qwertyuiop999"}`; !strings.Contains(
		file(),
		want,
	) {
		t.Errorf("missing %s in:\n%s", want, file())
	}
	if WithAttrs(nil, "k", "v") != nil {
		t.Error("WithAttrs(nil) must be nil")
	}
	if !errors.Is(err, errors.Unwrap(errors.Unwrap(err))) {
		t.Error("errors.Is chain broken")
	}
}

func TestJoinedErrors(t *testing.T) {
	l, file := newTest(t)
	l.Error("joined", "error", errors.Join(errors.New("a"), errors.New("b")))
	out := file()
	// t.Logf("\n\n\n output is %s \n\n\n", file())
	for _, want := range []string{`"error_1":{"message":"a"}`, `"error_2":{"message":"b"}`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in:\n%s", want, out)
		}
	}
}

type stackErr struct{}

func (*stackErr) Error() string      { return "with stack" }
func (*stackErr) StackTrace() string { return "frame1\nframe2" }

func TestStackTraceDetectedWithoutImport(t *testing.T) {
	l, file := newTest(t)
	l.Error("x", "error", &stackErr{})
	if !strings.Contains(file(), "stack_trace") {
		t.Fatalf("no stack_trace: %s", file())
	}
}
