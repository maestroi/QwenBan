package progress

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKey(t *testing.T) {
	if Key("") != "builtin" {
		t.Fatalf("Key(\"\") = %q, want builtin", Key(""))
	}
	abs, _ := filepath.Abs("t.xsb")
	if Key("t.xsb") != abs {
		t.Fatalf("Key(t.xsb) = %q, want %q", Key("t.xsb"), abs)
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)

	s := Open()
	if _, ok := s.Best("builtin", 1); ok {
		t.Fatal("fresh store reports a best")
	}
	s.Record("builtin", 1, 42, 17)
	s.Record("builtin", 1, 50, 20) // worse, must not replace
	if b, ok := s.Best("builtin", 1); !ok || b.Moves != 42 || b.Pushes != 17 {
		t.Fatalf("best = %+v, %v", b, ok)
	}
	s.Record(dir+"/t.xsb", 2, 7, 3)

	// A new store reads the same file back.
	s2 := Open()
	if b, ok := s2.Best("builtin", 1); !ok || b.Moves != 42 {
		t.Fatalf("reopened best = %+v, %v", b, ok)
	}
	if b, ok := s2.Best(dir+"/t.xsb", 2); !ok || b.Moves != 7 {
		t.Fatalf("reopened file best = %+v, %v", b, ok)
	}
	if _, err := os.Stat(filepath.Join(dir, "qwenban", "progress.json")); err != nil {
		t.Fatalf("progress.json: %v", err)
	}
}

func TestStoreBrokenFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	if err := os.MkdirAll(filepath.Join(dir, "qwenban"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "qwenban", "progress.json"), []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := Open()
	if _, ok := s.Best("builtin", 1); ok {
		t.Fatal("broken store reports a best")
	}
	s.Record("builtin", 1, 5, 2) // and still works
	if b, ok := Open().Best("builtin", 1); !ok || b.Moves != 5 {
		t.Fatalf("record after broken read lost: %+v, %v", b, ok)
	}
}
