package levels

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "t.xsb")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseWikiExample(t *testing.T) {
	p := writeFile(t, "#####\n#@$.#\n#####\n")
	ls, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) != 1 {
		t.Fatalf("levels = %d, want 1", len(ls))
	}
	want := []string{"#####", "#@$.#", "#####"}
	if strings.Join(ls[0], "|") != strings.Join(want, "|") {
		t.Fatalf("rows = %q, want %q", ls[0], want)
	}
}

func TestSplitLevelsBoxesStyle(t *testing.T) {
	// Boxoban "; N" headers and blank lines separate levels.
	data := "; 0\n#####\n#@$.#\n#####\n\n; 1\n#####$#..#\n#@    #\n########\n"
	ls := SplitLevels(data)
	if len(ls) != 2 {
		t.Fatalf("levels = %d, want 2", len(ls))
	}
	if ls[0][1] != "#@$.#" {
		t.Fatalf("first level = %q", ls[0])
	}
	if len(ls[1]) != 3 {
		t.Fatalf("second level = %q", ls[1])
	}
}

func TestSplitLevelsPadsRows(t *testing.T) {
	ls := SplitLevels("#####\n#@  #\n####\n")
	if len(ls) != 1 {
		t.Fatalf("levels = %d, want 1", len(ls))
	}
	if ls[0][2] != "#### " {
		t.Fatalf("row = %q, want %q", ls[0][2], "#### ")
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{"empty", "", "level 1: file holds no levels"},
		{"open", "#####\n#@$.#\n", "level 1: not closed by walls"},
		{"counts", "#######\n#@$$.#\n#######\n", "level 1: 2 boxes, 1 goals"},
		{"second level bad", "#####\n#@$.#\n#####\n\n#####\n#@$.#\n", "level 2: not closed by walls"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := writeFile(t, tc.content)
			_, err := ParseFile(p)
			if err == nil {
				t.Fatal("no error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.want)
			}
			if !strings.Contains(err.Error(), "t.xsb") {
				t.Fatalf("error = %q, want it to name the file", err)
			}
		})
	}
}

func TestParseMultipleLevels(t *testing.T) {
	content := "#####\n#@$.#\n#####\n\ntitle line\n######\n#@ $.#\n######\n"
	p := writeFile(t, content)
	ls, err := ParseFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) != 2 {
		t.Fatalf("levels = %d, want 2", len(ls))
	}
}
