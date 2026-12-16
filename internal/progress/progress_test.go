package progress

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultHonoursXDG(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	s, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "qwenban"); s.Dir != want {
		t.Errorf("dir = %q, want %q", s.Dir, want)
	}
}

func TestDefaultFallsBackToHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", dir)
	s, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, ".local", "share", "qwenban"); s.Dir != want {
		t.Errorf("dir = %q, want %q", s.Dir, want)
	}
}

func TestRecordKeepsBestAndReloads(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	if err := s.Record("file-abcd", 2, Result{Moves: 63, Pushes: 30}); err != nil {
		t.Fatal(err)
	}
	if err := s.Record("file-abcd", 2, Result{Moves: 70, Pushes: 20}); err != nil {
		t.Fatal(err) // worse: ignored
	}
	if err := s.Record("file-abcd", 2, Result{Moves: 61, Pushes: 31}); err != nil {
		t.Fatal(err)
	}
	if err := s.Record("file-abcd", 1, Result{Moves: 23, Pushes: 15}); err != nil {
		t.Fatal(err)
	}
	best := s.Load("file-abcd")
	if best[2].Moves != 61 || best[2].Pushes != 31 {
		t.Errorf("level 2 best = %+v, want 61/31", best[2])
	}
	if len(best) != 2 || best[1].Moves != 23 {
		t.Errorf("best = %v", best)
	}
	// A fresh store over the same directory sees the same marks.
	s2 := &Store{Dir: s.Dir}
	if s2.Load("file-abcd")[2].Moves != 61 {
		t.Error("reload lost the best result")
	}
	if got := s2.Levels("file-abcd"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("levels = %v", got)
	}
}

func TestLoadMissingAndCorruptAreEmpty(t *testing.T) {
	dir := t.TempDir()
	s := &Store{Dir: dir}
	if best := s.Load("nope"); len(best) != 0 {
		t.Errorf("missing file: %v", best)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if best := s.Load("bad"); len(best) != 0 {
		t.Errorf("corrupt file: %v", best)
	}
	var nilStore *Store
	if best := nilStore.Load("x"); len(best) != 0 {
		t.Errorf("nil store: %v", best)
	}
	if err := nilStore.Record("x", 1, Result{Moves: 1}); err != nil {
		t.Errorf("nil store record: %v", err)
	}
}

func TestBetter(t *testing.T) {
	a, b := Result{Moves: 10, Pushes: 5}, Result{Moves: 12, Pushes: 1}
	if !a.Better(b) || b.Better(a) {
		t.Error("moves decide")
	}
	c := Result{Moves: 10, Pushes: 4}
	if !c.Better(a) || a.Better(c) {
		t.Error("pushes break the tie")
	}
}
