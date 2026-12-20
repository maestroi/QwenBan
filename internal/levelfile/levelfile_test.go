package levelfile

import (
	"strings"
	"testing"
)

func TestParseTwoLevelsWithHeadersAndTitles(t *testing.T) {
	data := "; 0\n#####\n#@$.#\n#####\n\nA title line\n######\n#@.$#\n######\n; comment\n"
	levels, err := Parse("x.xsb", []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(levels) != 2 {
		t.Fatalf("levels=%d want 2: %v", len(levels), levels)
	}
	if levels[0][1] != "#@$.#" || levels[1][1] != "#@.$#" {
		t.Fatalf("rows = %v", levels)
	}
}

func TestParseRaggedRows(t *testing.T) {
	// Last row is one cell short; the missing cell is sealed off
	// by walls, so the level is still closed.
	levels, err := Parse("x.sok", []byte("#####\n#@$.#\n####\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(levels) != 1 || len(levels[0]) != 3 {
		t.Fatalf("levels=%v", levels)
	}
}

func TestParseErrorsNameFileAndLevel(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
	}{
		{"empty", ""},
		{"only comments", "; nothing\n\nTitle\n"},
		{"not closed", "#####\n#@$. \n#####\n"},
		{"count mismatch", "#####\n#@$#\n#####\n"},
		{"no player", "#####\n# $#\n#####\n"},
	} {
		_, err := Parse("bad.xsb", []byte(tc.data))
		if err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
		if !strings.Contains(err.Error(), "bad.xsb") || !strings.Contains(err.Error(), "level") {
			t.Fatalf("%s: error %q should name file and level", tc.name, err)
		}
		if strings.Contains(err.Error(), "\n") {
			t.Fatalf("%s: error not one line: %q", tc.name, err)
		}
	}
}
