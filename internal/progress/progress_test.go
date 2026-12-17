package progress

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRecordKeepsBest checks the store keeps the fewest moves per level
// and writes one file per set under the data directory.
func TestRecordKeepsBest(t *testing.T) {
	dir := t.TempDir()
	s := Load(dir)
	s.Record("levels.xsb", 1, 63)
	s.Record("levels.xsb", 1, 80) // worse, ignored
	s.Record("levels.xsb", 1, 40) // better, kept
	s.Record("levels.xsb", 2, 12)
	s.Save()
	if got := s.Best("levels.xsb"); got[1] != 40 || got[2] != 12 {
		t.Fatalf("in-memory best %v, want 1->40 2->12", got)
	}
	// A fresh store reads the same numbers back.
	s2 := Load(dir)
	if got := s2.Best("levels.xsb"); got[1] != 40 || got[2] != 12 {
		t.Fatalf("loaded best %v, want 1->40 2->12", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("data dir has %d entries (%v), want 1", len(entries), err)
	}
	if entries[0].Name() != "levels.xsb" {
		t.Fatalf("data file %q, want levels.xsb", entries[0].Name())
	}
}

// TestPathKeepsInsideDir checks odd file names cannot escape the data
// directory.
func TestPathKeepsInsideDir(t *testing.T) {
	s := Load(filepath.Join(t.TempDir(), "d"))
	p := s.path("../../etc/passwd")
	rel, err := filepath.Rel(s.dir, p)
	if err != nil || rel != ".._.._etc_passwd" {
		t.Fatalf("path %q rel %q (%v), want the label flattened", p, rel, err)
	}
}

// TestMissingStartsEmpty checks a missing file and a missing directory
// are no error.
func TestMissingStartsEmpty(t *testing.T) {
	s := Load(filepath.Join(t.TempDir(), "nope"))
	if got := s.Best("x"); len(got) != 0 {
		t.Fatalf("best %v, want empty", got)
	}
	s.Save() // must not panic on the missing directory... it creates it
	s2 := Load(filepath.Join(t.TempDir(), "nope2"))
	s2.Record("x", 1, 5)
	s2.Save()
	if _, err := os.Stat(filepath.Join(filepath.Dir(s2.dir), "nope2", "x")); err != nil {
		t.Fatalf("saved file missing: %v", err)
	}
}
