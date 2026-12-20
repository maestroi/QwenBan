package progress

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecordAndReload(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	s, err := Open(filepath.Join(dir, "levels.xsb"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Best(1); ok {
		t.Error("fresh store has a best")
	}
	saved, err := s.Record(1, 63, 15)
	if err != nil || !saved {
		t.Fatalf("Record: %v %v", saved, err)
	}
	// a worse result is not saved, a better one is
	if saved, _ := s.Record(1, 70, 20); saved {
		t.Error("worse result saved")
	}
	if saved, _ := s.Record(1, 50, 12); !saved {
		t.Error("better result not saved")
	}
	// the store survives a reopen: progress between sessions
	s2, err := Open(filepath.Join(filepath.Join(dir, "levels.xsb")))
	if err != nil {
		t.Fatal(err)
	}
	b, ok := s2.Best(1)
	if !ok || b.Moves != 50 || b.Pushes != 12 {
		t.Errorf("reloaded best = %+v %v, want 50/12", b, ok)
	}
	// the file lives under $XDG_DATA_HOME/qwenban/
	if _, err := os.Stat(filepath.Join(dir, "qwenban")); err != nil {
		t.Errorf("data dir missing: %v", err)
	}
}

func TestPerFileStores(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	a, err := Open("/tmp/a.xsb")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open("/tmp/b.xsb")
	if err != nil {
		t.Fatal(err)
	}
	a.Record(1, 10, 2)
	if _, ok := b.Best(1); ok {
		t.Error("progress leaked between level files")
	}
	builtin, err := Open("builtin")
	if err != nil {
		t.Fatal(err)
	}
	builtin.Record(1, 23, 15)
	// the builtin store keeps its own level 1; the file store is untouched
	bb, ok := builtin.Best(1)
	if !ok || bb.Moves != 23 {
		t.Errorf("builtin best = %+v %v, want 23", bb, ok)
	}
	ab, ok := a.Best(1)
	if !ok || ab.Moves != 10 {
		t.Errorf("file best = %+v %v, want 10", ab, ok)
	}
}

func TestDirDefault(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	d, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".local", "share", "qwenban"); d != want {
		t.Errorf("Dir = %q, want %q", d, want)
	}
}
