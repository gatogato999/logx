package logx

import (
	"os"
	"path/filepath"
	"sync"
	"time"
)

// dailyWriter appends to <dir>/yyyy-mm-dd.log and switches to a new file
// when the date changes. The file stays open between writes.
type dailyWriter struct {
	mu     sync.Mutex
	dir    string
	now    func() time.Time
	day    string
	f      *os.File
	closed bool
}

const (
	dayLayout = "2006-01-02"
	dirPerm   = 0o750
	filePerm  = 0o640
)

func newDailyWriter(dir string, now func() time.Time) (*dailyWriter, error) {
	w := &dailyWriter{dir: dir, now: now}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return nil, err
	}
	if err := w.rotate(w.today()); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *dailyWriter) today() string { return w.now().Format(dayLayout) }

func (w *dailyWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f = nil
	return err
}

// Write never loses a record: if the file cannot be opened or written (disk
// full, directory removed, ...), the record goes to stderr instead.
func (w *dailyWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return 0, os.ErrClosed
	}
	if day := w.today(); day != w.day || w.f == nil {
		if err := w.rotate(day); err != nil {
			return os.Stderr.Write(b)
		}
	}
	if _, err := w.f.Write(b); err != nil {
		return os.Stderr.Write(b)
	}
	return len(b), nil
}

func (w *dailyWriter) rotate(day string) error {
	if w.f != nil {
		_ = w.f.Close()
		w.f = nil
	}
	if err := os.MkdirAll(w.dir, dirPerm); err != nil {
		return err
	}
	f, err := os.OpenFile(
		filepath.Join(w.dir, day+".log"),
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		filePerm,
	)
	if err != nil {
		return err
	}
	w.f, w.day = f, day
	return nil
}
