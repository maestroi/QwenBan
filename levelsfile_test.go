package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseWikiExample(t *testing.T) {
	levels, err := ParseLevelFile("testdata/wiki.xsb")
	if err != nil {
		t.Fatalf("ParseLevelFile: %v", err)
	}
	if len(levels) != 1 {
		t.Fatalf("got %d levels; want 1", len(levels))
	}
	want := []string{"#####", "#@$.#", "#####"}
	if strings.Join(levels[0], "\n") != strings.Join(want, "\n") {
		t.Errorf("level 1 =\n%s\nwant\n%s", levels[0], want)
	}
}

func TestParseClassicFile(t *testing.T) {
	levels, err := ParseLevelFile("testdata/classic.xsb")
	if err != nil {
		t.Fatalf("ParseLevelFile: %v", err)
	}
	if len(levels) != 2 {
		t.Fatalf("got %d levels; want 2", len(levels))
	}
	if levels[0][1] != "#@$.#" {
		t.Errorf("level 1 row 2 = %q; want #@$.#", levels[0][1])
	}
	if len(levels[1]) != 10 || len(levels[1][0]) != 20 {
		t.Errorf("level 2 is %d rows of %d; want 10 of 20", len(levels[1]), len(levels[1][0]))
	}
	for n, rows := range levels {
		if _, err := NewBoard(rows); err != nil {
			t.Errorf("level %d: NewBoard: %v", n+1, err)
		}
	}
}

func TestParseBoxobanFile(t *testing.T) {
	levels, err := ParseLevelFile("levels/boxoban000.txt")
	if err != nil {
		t.Fatalf("ParseLevelFile: %v", err)
	}
	if len(levels) != 100 {
		t.Fatalf("got %d levels; want 100", len(levels))
	}
	// The first level of the file is the built-in level 1.
	builtin, err := Level(1)
	if err != nil {
		t.Fatal(err)
	}
	for r := range builtin {
		if levels[0][r] != builtin[r] {
			t.Errorf("row %d: file level 1 %q != built-in level 1 %q", r, levels[0][r], builtin[r])
		}
	}
}

func TestParsePadsRaggedRows(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ragged.xsb")
	// Row 2 is one column short: padding must keep the level closed.
	os.WriteFile(path, []byte("#####\n#@$.#\n#####\n"), 0o644)
	levels, err := ParseLevelFile(path)
	if err != nil {
		t.Fatalf("ParseLevelFile: %v", err)
	}
	if levels[0][1] != "#@$.#" {
		t.Errorf("level = %q", levels[0][1])
	}
	// A short row is padded with walls, not floors.
	os.WriteFile(path, []byte("######\n#@$.##\n#####\n"), 0o644)
	levels, err = ParseLevelFile(path)
	if err != nil {
		t.Fatalf("ragged with padding: %v", err)
	}
	if levels[0][2] != "######" {
		t.Errorf("padded row = %q; want ######", levels[0][2])
	}
}

func TestParseLevelFileErrors(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name, content, wantSub string
	}{
		{"empty", "", "no levels"},
		{"comments only", "; nothing here\n\n", "no levels"},
		{"open border", "#####\n#@   \n#####\n", "not closed by walls"},
		{"box goal mismatch", "######\n#@ $ . .#\n######\n", "boxes but"},
		{"no player", "#####\n#$ .#\n#####\n", "players"},
	}
	for _, tc := range cases {
		path := filepath.Join(dir, tc.name+".xsb")
		if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := ParseLevelFile(path)
		if err == nil {
			t.Errorf("%s: expected an error", tc.name)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, tc.wantSub) {
			t.Errorf("%s: error %q does not mention %q", tc.name, msg, tc.wantSub)
		}
		if !strings.Contains(msg, tc.name+".xsb") {
			t.Errorf("%s: error %q does not name the file", tc.name, msg)
		}
		if strings.Contains(msg, "level 1") == false && tc.name != "empty" && tc.name != "comments only" {
			t.Errorf("%s: error %q does not name the level", tc.name, msg)
		}
	}
	// The level number in the message is the level's position in the file.
	path := filepath.Join(dir, "second.xsb")
	os.WriteFile(path, []byte("#####\n#@$.#\n#####\n\n######\n#@ $ . .#\n######\n"), 0o644)
	_, err := ParseLevelFile(path)
	if err == nil || !strings.Contains(err.Error(), "level 2") {
		t.Errorf("bad second level: %v; want an error naming level 2", err)
	}
}
