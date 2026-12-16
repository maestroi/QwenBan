package progress

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecordKeepsBestAndRoundTrips(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)

	s := Open("builtin")
	if _, ok := s.Best(1); ok {
		t.Error("fresh store has a mark for level 1")
	}
	s.Record(1, 63)
	s.Record(1, 70) // worse: ignored
	s.Record(1, 42) // better: kept
	if best, ok := s.Best(1); !ok || best != 42 {
		t.Errorf("Best(1) = %d, %v; want 42, true", best, ok)
	}
	if err := s.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// The data file lives under the directory.
	entries, err := os.ReadDir(filepath.Join(dir, "qwenban"))
	if err != nil {
		t.Fatalf("no qwenban dir under XDG_DATA_HOME: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("qwenban dir has %d files; want 1", len(entries))
	}

	s2 := Open("builtin")
	if best, ok := s2.Best(1); !ok || best != 42 {
		t.Errorf("reopened Best(1) = %d, %v; want 42, true", best, ok)
	}
	// A different source key is a different store.
	s3 := Open("/some/other/file.xsb")
	if _, ok := s3.Best(1); ok {
		t.Error("other source key shares the builtin marks")
	}
}

func TestOpenMissingFileIsEmpty(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	s := Open("nothing-here")
	if _, ok := s.Best(7); ok {
		t.Error("missing file: want no marks")
	}
}

func TestDataDirDefault(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", "/home/x")
	dir, err := DataDir()
	if err != nil {
		t.Fatalf("DataDir: %v", err)
	}
	if dir != "/home/x/.local/share/qwenban" {
		t.Errorf("DataDir = %q", dir)
	}
}
