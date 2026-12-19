package httplog_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gatogato999/logx"
	"github.com/gatogato999/logx/httplog"
)

func levelCall(t *testing.T, l *logx.Logger, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, "/loglevel", strings.NewReader(body))
	rec := httptest.NewRecorder()
	httplog.LevelHandler(l).ServeHTTP(rec, req)
	return rec
}

func newLevelLogger(t *testing.T) *logx.Logger {
	t.Helper()
	l, err := logx.New(logx.WithDir(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

func TestLevelHandlerGet(t *testing.T) {
	rec := levelCall(t, newLevelLogger(t), http.MethodGet, "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "INFO" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestLevelHandlerPutChangesLevel(t *testing.T) {
	l := newLevelLogger(t)
	rec := levelCall(t, l, http.MethodPut, "debug\n")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "DEBUG" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	if l.Level() != slog.LevelDebug {
		t.Fatalf("level = %v, want debug", l.Level())
	}
}

func TestLevelHandlerRejectsBadInput(t *testing.T) {
	l := newLevelLogger(t)
	for name, body := range map[string]string{
		"unknown level": "loud",
		"empty":         "",
		"too large":     strings.Repeat("x", 1000),
	} {
		if rec := levelCall(t, l, http.MethodPut, body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: code = %d, want 400", name, rec.Code)
		}
	}
	if l.Level() != slog.LevelInfo {
		t.Fatalf("level changed to %v", l.Level())
	}
}

func TestLevelHandlerRejectsOtherMethods(t *testing.T) {
	rec := levelCall(t, newLevelLogger(t), http.MethodPost, "debug")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, PUT" {
		t.Fatalf("got %d, Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}
