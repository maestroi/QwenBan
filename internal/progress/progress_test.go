package progress

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecordBestAndPerSource(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	s := Open("builtin")
	s.Record(1, 23)
	s.Record(1, 30) // worse: ignored
	s.Record(1, 20) // better
	s.Record(2, 40)
	got, ok := s.Best(1)
	if !ok || got != 20 {
		t.Fatalf("Best(1)=%d,%v want 20,true", got, ok)
	}
	reopened := Open("builtin")
	if got, _ := reopened.Best(1); got != 20 {
		t.Fatalf("reopened Best(1)=%d want 20", got)
	}
	if _, ok := Open("other.xsb").Best(1); ok {
		t.Fatal("different source should have no progress")
	}
	// A file exists under $XDG_DATA_HOME/qwenban/.
	entries, err := os.ReadDir(filepath.Join(dir, "qwenban"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("no progress file: entries=%v err=%v", entries, err)
	}
}

func TestDirDefault(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".local", "share", "qwenban")
	if got := Dir(); got != want {
		t.Fatalf("Dir()=%q want %q", got, want)
	}
}
