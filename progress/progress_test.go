package progress

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirUsesXDGDataHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", home)
	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "qwenban"); dir != want {
		t.Errorf("Dir = %s, want %s", dir, want)
	}
}

func TestDirDefaultsToHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", home)
	dir, err := Dir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".local", "share", "qwenban"); dir != want {
		t.Errorf("Dir = %s, want %s", dir, want)
	}
}

func TestRecordKeepsTheBest(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	s, err := Open("test")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Record(1, Best{Moves: 30, Pushes: 20}) {
		t.Error("first result not recorded")
	}
	if s.Record(1, Best{Moves: 40, Pushes: 5}) {
		t.Error("worse result recorded as best")
	}
	if !s.Record(1, Best{Moves: 25, Pushes: 30}) {
		t.Error("better result not recorded")
	}
	if !s.Record(1, Best{Moves: 25, Pushes: 10}) {
		t.Error("same moves, fewer pushes not recorded")
	}
	b, ok := s.Best(1)
	if !ok || b.Moves != 25 || b.Pushes != 10 {
		t.Errorf("best = %v %v, want 25/10", b, ok)
	}
	if _, ok := s.Best(2); ok {
		t.Error("level 2 has a best")
	}
}

func TestSaveAndOpenRoundTrip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	s, err := Open("test")
	if err != nil {
		t.Fatal(err)
	}
	s.Record(3, Best{Moves: 7, Pushes: 4})
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open("test")
	if err != nil {
		t.Fatal(err)
	}
	b, ok := s2.Best(3)
	if !ok || b.Moves != 7 || b.Pushes != 4 {
		t.Errorf("reloaded best = %v %v, want 7/4", b, ok)
	}
}

func TestKeyForFileSeparatesSameNames(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	f1 := filepath.Join(dir1, "levels.xsb")
	f2 := filepath.Join(dir2, "levels.xsb")
	os.WriteFile(f1, []byte("x"), 0o644)
	os.WriteFile(f2, []byte("x"), 0o644)
	k1, err := KeyForFile(f1)
	if err != nil {
		t.Fatal(err)
	}
	k2, err := KeyForFile(f2)
	if err != nil {
		t.Fatal(err)
	}
	if k1 == k2 {
		t.Errorf("same key %q for two files", k1)
	}
}
