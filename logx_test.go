package logx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewWritesJSONToTodaysFile(t *testing.T) {
	// New() writes to ./log, so run in a temporary working directory.
	wd, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	l, err := New()
	if err != nil {
		t.Fatal(err)
	}
	l.Info("hello", "k", "v")
	_ = l.Close()

	b, err := os.ReadFile(filepath.Join("log", time.Now().Format("2006-01-02")+".log"))
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	for _, want := range []string{`"level":"INFO"`, `"msg":"hello"`, `"k":"v"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
}
