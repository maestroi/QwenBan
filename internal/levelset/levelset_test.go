package levelset

import (
	"strings"
	"testing"
)

func TestParseSplitsOnBlankLinesAndNonBoardLines(t *testing.T) {
	data := "; 0\n#####\n#@$.#\n#####\n\nTitle line\n; comment\n#####\n#@$.#\n#####\n"
	set, err := Parse(data, "levels.xsb")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(set.Levels) != 2 {
		t.Fatalf("got %d levels, want 2", len(set.Levels))
	}
	want := "#####\n#@$.#\n#####"
	if set.Levels[0] != want || set.Levels[1] != want {
		t.Errorf("levels = %q, %q, want %q twice", set.Levels[0], set.Levels[1], want)
	}
}

func TestParsePadsRaggedRows(t *testing.T) {
	set, err := Parse("######\n#@$.#\n#####\n", "ragged.xsb")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if set.Levels[0] != "######\n#@$.# \n##### " {
		t.Errorf("padded level = %q", set.Levels[0])
	}
}

func TestParseBoxobanHeaderStyle(t *testing.T) {
	data := "; 0\n##########\n###    . #\n## .   $.#\n##    .$ #\n#####    #\n####   ###\n##### $###\n#####$ ###\n#####@####\n##########\n"
	set, err := Parse(data, "000.txt")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(set.Levels) != 1 {
		t.Fatalf("got %d levels, want 1", len(set.Levels))
	}
}

func TestParseErrorsNameFileAndLevel(t *testing.T) {
	cases := []struct {
		label, file, data, want string
	}{
		{"no levels", "no.xsb", "; only a comment\n\n", "no.xsb: no levels in file"},
		{"not closed", "open.xsb", "#####\n#@$. \n#####\n", "open.xsb: level 1: not closed by walls"},
		{"boxes != goals", "mismatch.xsb", "######\n#@ $ #\n#    #\n######\n", "mismatch.xsb: level 1: 1 boxes, 0 goals"},
		{"second level bad", "two.xsb", "#####\n#@$.#\n#####\n\n#####\n#@$.#\n", "two.xsb: level 2: not closed by walls"},
	}
	for _, tc := range cases {
		_, err := Parse(tc.data, tc.file)
		if err == nil {
			t.Errorf("%s: Parse accepted a bad file", tc.label)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %q, want it to contain %q", tc.label, err.Error(), tc.want)
		}
	}
}

func TestBuiltinMatchesLevels(t *testing.T) {
	s := Builtin()
	if s.ID != "builtin" || len(s.Levels) != 100 {
		t.Fatalf("builtin set: id %q, %d levels", s.ID, len(s.Levels))
	}
	if s.Levels[0] != "##########\n###    . #\n## .   $.#\n##    .$ #\n#####    #\n####   ###\n##### $###\n#####$ ###\n#####@####\n##########" {
		t.Errorf("builtin level 1 differs from the pinned Boxoban puzzle 0:\n%s", s.Levels[0])
	}
}
