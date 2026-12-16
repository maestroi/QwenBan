package xsb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "levels.xsb")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParseWikiExample(t *testing.T) {
	path := writeFile(t, "#####\n#@$.#\n#####\n")
	lvs, err := Parse(path)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(lvs) != 1 {
		t.Fatalf("got %d levels; want 1", len(lvs))
	}
	want := []string{"#####", "#@$.#", "#####"}
	for i := range want {
		if lvs[0].Rows[i] != want[i] {
			t.Errorf("row %d = %q, want %q", i, lvs[0].Rows[i], want[i])
		}
	}
}

func TestParseBoxobanHeaders(t *testing.T) {
	path := writeFile(t, "; 0\n#####\n#@$.#\n#####\n\n; 1\n#######\n#@ $ .#\n#######\n")
	lvs, err := Parse(path)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(lvs) != 2 {
		t.Fatalf("got %d levels; want 2", len(lvs))
	}
	if lvs[1].Rows[0] != "#######" {
		t.Errorf("second level first row = %q", lvs[1].Rows[0])
	}
}

func TestParseTitlesAndBlankLines(t *testing.T) {
	path := writeFile(t, "Level one\n#####\n#@$.#\n#####\n\nSome title\n#####\n#@$ .#\n#####\n")
	lvs, err := Parse(path)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(lvs) != 2 {
		t.Fatalf("got %d levels; want 2", len(lvs))
	}
}

func TestParsePadsShortRows(t *testing.T) {
	path := writeFile(t, "######\n#@ $\n######\n")
	lvs, err := Parse(path)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for _, r := range lvs[0].Rows {
		if len(r) != 6 {
			t.Errorf("row %q is %d wide; want 6", r, len(r))
		}
	}
	// "#@ $" padded with three spaces to the width-6 rows around it.
	if want := "#@ $  "; lvs[0].Rows[1] != want {
		t.Errorf("padded row = %q, want %q", lvs[0].Rows[1], want)
	}
}

func TestParseNoLevels(t *testing.T) {
	path := writeFile(t, "; just a comment\n\n; and another\n")
	_, err := Parse(path)
	if err == nil {
		t.Fatal("want error for a file with no level")
	}
	if !strings.Contains(err.Error(), "levels.xsb") {
		t.Errorf("error %q does not name the file", err)
	}
}

func TestParseMissingFile(t *testing.T) {
	_, err := Parse(filepath.Join(t.TempDir(), "nope.xsb"))
	if err == nil {
		t.Fatal("want error for a missing file")
	}
}

func TestValidateOK(t *testing.T) {
	path := writeFile(t, "#####\n#@$.#\n#####\n")
	lvs, _ := Parse(path)
	if err := Validate(path, 1, lvs[0]); err != nil {
		t.Errorf("Validate: %v", err)
	}
}

func TestValidateNotClosed(t *testing.T) {
	path := writeFile(t, "#####\n#@$.#\n")
	lvs, _ := Parse(path)
	err := Validate(path, 1, lvs[0])
	if err == nil {
		t.Fatal("want error for a level not closed by walls")
	}
	if !strings.Contains(err.Error(), "levels.xsb") || !strings.Contains(err.Error(), "level 1") {
		t.Errorf("error %q does not name file and level", err)
	}
}

func TestValidateCountsDiffer(t *testing.T) {
	path := writeFile(t, "######\n#@$. .#\n######\n")
	lvs, _ := Parse(path)
	err := Validate(path, 1, lvs[0])
	if err == nil {
		t.Fatal("want error for one box and two goals")
	}
	if !strings.Contains(err.Error(), "levels.xsb") || !strings.Contains(err.Error(), "level 1") {
		t.Errorf("error %q does not name file and level", err)
	}
}

func TestValidateNoPlayer(t *testing.T) {
	path := writeFile(t, "#####\n# # #\n#####\n")
	lvs, _ := Parse(path)
	if err := Validate(path, 1, lvs[0]); err == nil {
		t.Fatal("want error for a board without a player")
	}
}
