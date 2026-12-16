package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestParseWikiFile: the Sokoban Wiki example is one 5x3 level with the
// box, goal and player where the file says.
func TestParseWikiFile(t *testing.T) {
	levels := loadLevels(t, "testdata/wiki.xsb")
	if len(levels) != 1 {
		t.Fatalf("got %d levels, want 1", len(levels))
	}
	b := levels[0]
	if b.w != 5 || b.h != 3 {
		t.Errorf("board %dx%d, want 5x3", b.w, b.h)
	}
	if len(b.boxes) != 1 || b.boxes[0] != [2]int{2, 1} {
		t.Errorf("boxes %v, want [[2 1]]", b.boxes)
	}
	if !b.isGoal(3, 1) {
		t.Error("goal missing at (3,1)")
	}
	if b.px != 1 || b.py != 1 {
		t.Errorf("player at (%d,%d), want (1,1)", b.px, b.py)
	}
}

// TestParseBoxobanMini: a "; N"-header file yields its puzzles, and they
// are the unfiltered puzzles the headers name.
func TestParseBoxobanMini(t *testing.T) {
	levels := loadLevels(t, "testdata/boxoban-mini.xsb")
	if len(levels) != 2 {
		t.Fatalf("got %d levels, want 2", len(levels))
	}
	for i, want := range []string{"testdata/unfiltered-01.xsb", "testdata/unfiltered-02.xsb"} {
		if !boardsEqual(levels[i], loadLevels(t, want)[0]) {
			t.Errorf("boxoban-mini level %d differs from %s", i+1, want)
		}
	}
}

func boardsEqual(a, b Board) bool {
	if a.w != b.w || a.h != b.h || a.px != b.px || a.py != b.py {
		return false
	}
	if !slices.Equal(a.grid, b.grid) || !slices.Equal(a.goals, b.goals) {
		return false
	}
	if len(a.boxes) != len(b.boxes) {
		return false
	}
	for i := range a.boxes {
		if a.boxes[i] != b.boxes[i] {
			return false
		}
	}
	return true
}

// TestParseRaggedRows: rows may differ in length; shorter rows are padded.
func TestParseRaggedRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ragged.xsb")
	os.WriteFile(path, []byte("######\n#@$.#\n######\n"), 0o644)
	levels := loadLevels(t, path)
	if len(levels) != 1 {
		t.Fatalf("got %d levels, want 1", len(levels))
	}
	if levels[0].w != 6 || levels[0].h != 3 {
		t.Errorf("board %dx%d, want 6x3", levels[0].w, levels[0].h)
	}
}

// TestParseTitlesSplitLevels: lines that are not board rows (titles,
// comments) separate levels.
func TestParseTitlesSplitLevels(t *testing.T) {
	path := filepath.Join(t.TempDir(), "titled.xsb")
	os.WriteFile(path, []byte("My first level\n#####\n#@$.#\n#####\n\n; a comment\n#####\n#@$.#\n#####\n"), 0o644)
	levels := loadLevels(t, path)
	if len(levels) != 2 {
		t.Fatalf("got %d levels, want 2", len(levels))
	}
}

// TestParseLevelFileErrors: a file with no level, a level not closed by
// walls and a level whose boxes and goals differ each give a one-line
// error naming the file and the level.
func TestParseLevelFileErrors(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name, body, want string
	}{
		{"empty", "", "no levels in file"},
		{"blank", "\n\n   \n", "no levels in file"},
		{"open", "#####\n#@$. \n#####\n", "level 1: not closed by walls"},
		{"mismatch", "#######\n#@$. .#\n#######\n", "level 1: 1 boxes, 2 goals"},
	}
	for _, c := range cases {
		path := filepath.Join(dir, c.name+".xsb")
		os.WriteFile(path, []byte(c.body), 0o644)
		_, err := ParseLevelFile(path)
		if err == nil {
			t.Errorf("%s: parsed, want error %q", c.name, c.want)
			continue
		}
		if strings.Contains(err.Error(), "\n") {
			t.Errorf("%s: error is not one line: %q", c.name, err)
		}
		if !strings.Contains(err.Error(), c.name+".xsb") {
			t.Errorf("%s: error does not name the file: %q", c.name, err)
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q lacks %q", c.name, err, c.want)
		}
	}
}

// TestParseMissingFile: a file that is not there is a one-line error.
func TestParseMissingFile(t *testing.T) {
	_, err := ParseLevelFile(filepath.Join(t.TempDir(), "gone.xsb"))
	if err == nil || strings.Contains(err.Error(), "\n") {
		t.Errorf("missing file: err %v, want one line", err)
	}
}
