package httplog_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatogato999/logx/httplog"
	"github.com/gatogato999/logx/logxtest"
)

func serve(
	t *testing.T,
	h http.Handler,
	method, path string,
	hdr map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	h.ServeHTTP(rr, req)
	return rr
}

func TestOneLinePerRequest(t *testing.T) {
	lg, buf := logxtest.New()
	h := httplog.Middleware(lg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hi"))
	}))
	serve(t, h, "GET", "/ok?token=secret", nil)

	lines := logxtest.Lines(buf)
	if len(lines) != 1 {
		t.Fatalf("want 1 line, got %v", lines)
	}
	l := lines[0]
	if l["msg"] != "request served" || l["method"] != "GET" || l["status"] != float64(200) {
		t.Errorf("unexpected line: %v", l)
	}
	if l["path"] != "/ok" {
		t.Errorf("query string must not be logged: %v", l["path"])
	}
	if _, ok := l["duration_ms"]; !ok {
		t.Error("duration_ms missing")
	}
	for _, banned := range []string{"client_ip", "request_body_bytes", "response_body_bytes"} {
		if _, ok := l[banned]; ok {
			t.Errorf("%s must not be logged", banned)
		}
	}
}

func TestLevelFollowsStatus(t *testing.T) {
	lg, buf := logxtest.New()
	mux := http.NewServeMux()
	mux.HandleFunc(
		"/bad",
		func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 400) },
	)
	mux.HandleFunc("/boom", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) })
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {})
	h := httplog.Middleware(lg)(mux)
	serve(t, h, "GET", "/ok", nil)
	serve(t, h, "POST", "/bad", nil)
	serve(t, h, "GET", "/boom", nil)

	want := []struct {
		level  string
		status float64
	}{{"INFO", 200}, {"WARN", 400}, {"ERROR", 503}}
	lines := logxtest.Lines(buf)
	if len(lines) != 3 {
		t.Fatalf("want 3 lines, got %v", lines)
	}
	for i, w := range want {
		if lines[i]["level"] != w.level || lines[i]["status"] != w.status {
			t.Errorf("line %d: %v", i, lines[i])
		}
	}
}
