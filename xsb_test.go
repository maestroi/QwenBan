package main

import (
	"os"
	"path/filepath"
	"testing"
)

// writeXSB writes content to a temp .xsb file and returns its path.
func writeXSB(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "t.xsb")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

// TestParseLevelsWikiExample parses the ACCEPTANCE.md M2 Wiki example, its
// trailing space included, into exactly one level with the padding trimmed.
func TestParseLevelsWikiExample(t *testing.T) {
	got, err := ParseLevels(writeXSB(t, "#####\n#@$.# \n#####\n"))
	if err != nil {
		t.Fatalf("ParseLevels(wiki): %v", err)
	}
	want := []string{"#####\n#@$.#\n#####"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Errorf("ParseLevels(wiki) = %q, want %q", got, want)
	}
}

// TestParseLevelsTwoLevels splits levels on the blank line between them.
func TestParseLevelsTwoLevels(t *testing.T) {
	got, err := ParseLevels(writeXSB(t, "#####\n#@$.#\n#####\n\n#####\n#@$.#\n#####\n"))
	if err != nil {
		t.Fatalf("ParseLevels(two): %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("ParseLevels(two) returned %d levels, want 2: %q", len(got), got)
	}
}

// TestParseLevelsBoxGoalMismatch rejects a level whose box count differs from
// its goal count (ARCHITECTURE: xsb validates box=goal counts).
func TestParseLevelsBoxGoalMismatch(t *testing.T) {
	if _, err := ParseLevels(writeXSB(t, "#####\n#@$  #\n#####\n")); err == nil {
		t.Error("ParseLevels(1 box, 0 goals): want error, got nil")
	}
}

// TestParseLevelsEmptyFile rejects a file with no level rows at all.
func TestParseLevelsEmptyFile(t *testing.T) {
	if _, err := ParseLevels(writeXSB(t, "\n\n")); err == nil {
		t.Error("ParseLevels(empty): want error, got nil")
	}
}
