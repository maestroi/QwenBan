package xsb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "levels.xsb")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseWikiExample(t *testing.T) {
	p := write(t, "#####\n#@$.#\n#####\n")
	f, err := Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Levels) != 1 {
		t.Fatalf("got %d levels, want 1", len(f.Levels))
	}
	want := []string{"#####", "#@$.#", "#####"}
	if strings.Join(f.Levels[0], "|") != strings.Join(want, "|") {
		t.Errorf("rows = %q, want %q", f.Levels[0], want)
	}
}

func TestParseMultipleLevels(t *testing.T) {
	// blank lines, titles and ';' comments all separate levels; rows may be
	// shorter than the widest and are padded with spaces
	p := write(t, "; comment\n#####\n#@$.#\n#####\n\nA title\n#####\n#@$ #.#\n#####\n")
	f, err := Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Levels) != 2 {
		t.Fatalf("got %d levels, want 2", len(f.Levels))
	}
	if f.Levels[1][1] != "#@$ #.#" {
		t.Errorf("row = %q", f.Levels[1][1])
	}
}

func TestParseBoxobanHeaders(t *testing.T) {
	p := write(t, "; 0\n####\n#@$.#\n####\n\n; 1\n####\n#@$.#\n####\n")
	f, err := Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Levels) != 2 {
		t.Errorf("got %d levels, want 2", len(f.Levels))
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name, content, want string
	}{
		{"no levels", "; only a comment\n\n", "no levels"},
		{"unclosed", "####\n#@$.  #\n####\n", "not closed by walls"},
		{"box goal count", "#####\n#@$.#\n#####\n\n#####\n#@$$.\n#####\n", "2 boxes, 1 goals"},
		{"no player", "####\n#$..#\n####\n", "no player"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := write(t, c.content)
			_, err := Parse(p)
			if err == nil {
				t.Fatal("want error")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %q, want it to contain %q", err, c.want)
			}
			if !strings.Contains(err.Error(), filepath.Base(p)) {
				t.Errorf("error %q does not name the file", err)
			}
			if strings.Contains(err.Error(), "\n") {
				t.Errorf("error is not one line: %q", err)
			}
		})
	}
}

func TestParseMissingFile(t *testing.T) {
	_, err := Parse(filepath.Join(t.TempDir(), "gone.xsb"))
	if err == nil || !strings.Contains(err.Error(), "gone.xsb") {
		t.Errorf("error = %v, want one naming the file", err)
	}
}
