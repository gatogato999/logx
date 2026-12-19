// Package logxtest helps assert on log output in tests.
package logxtest

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/gatogato999/logx"
)

// New returns a logger that writes JSON to the returned buffer only.
func New(opts ...logx.Option) (*slog.Logger, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	all := append([]logx.Option{
		logx.WithFile(false), logx.WithHostname(false),
		logx.WithWriter(buf, logx.FormatJSON),
		logx.WithLevel(slog.LevelDebug),
	}, opts...)
	l, _ := logx.New(all...)
	return l.Logger, buf
}

// Lines decodes the JSON lines in buf and drops the "time" field, so the
// result can be compared directly.
func Lines(buf *bytes.Buffer) []map[string]any {
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		m := map[string]any{}
		if err := json.Unmarshal([]byte(line), &m); err == nil {
			delete(m, "time")
			out = append(out, m)
		}
	}
	return out
}
