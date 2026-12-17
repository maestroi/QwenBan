package levels

import (
	"os"
	"strings"
	"testing"
)

// writeTemp writes text to a temp file and returns its path.
func writeTemp(t *testing.T, text string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "levels*.xsb")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

// TestParseWikiExample is the Sokoban Wiki example from GOAL.md.
func TestParseWikiExample(t *testing.T) {
	path := writeTemp(t, "#####\n#@$.#\n#####\n")
	got, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"#####", "#@$.#", "#####"}
	if len(got) != 1 || strings.Join(got[0], "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParseFileRejects(t *testing.T) {
	for name, text := range map[string]string{
		"no levels":    "\n\n",
		"open level":   "#####\n#@$.#\n",
		"box mismatch": "######\n#@$.#.\n######\n",
		"no player":    "#####\n# $ .#\n#####\n",
		"two players":  "#######\n#@$#.@#\n#  . .#\n#######\n",
		"bad char":     "#####\n#@x.#\n#####\n",
		"too big":      strings.Repeat("#", 65),
	} {
		path := writeTemp(t, text)
		_, err := ParseFile(path)
		if err == nil {
			t.Fatalf("%s: should fail", name)
		}
		if !strings.Contains(err.Error(), path) {
			t.Fatalf("%s: error %q must name the file %q", name, err, path)
		}
		if strings.Contains(err.Error(), "panic") {
			t.Fatalf("%s: error mentions panic: %v", name, err)
		}
	}
}

// TestParseTitlesAndComments checks levels are split by blank lines,
// titles and ; comments (the Boxoban "; N" headers included).
func TestParseTitlesAndComments(t *testing.T) {
	text := "My levels\n; a comment\n#####\n#@$.#\n#####\n\nTitle 2\n; 0\n#####\n#@$.#\n#####\n"
	path := writeTemp(t, text)
	got, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d levels, want 2: %q", len(got), got)
	}
}

// TestParsePadsRaggedRows checks rows may differ in length.
func TestParsePadsRaggedRows(t *testing.T) {
	path := writeTemp(t, "######\n#@$.#\n######\n")
	got, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got[0][1] != "#@$.#  "[:6] {
		t.Fatalf("row not padded to the widest: %q", got[0][1])
	}
	for _, row := range got[0] {
		if len(row) != 6 {
			t.Fatalf("row %q has %d columns, want 6", row, len(row))
		}
	}
}

// TestParseBoxobanFile checks the Boxoban "; N" format parses to the
// same levels as the embedded/built-in ones, and that the pinned hard
// testdata file parses too.
func TestParseBoxobanFile(t *testing.T) {
	got, err := ParseFile("testdata/000.txt")
	if err != nil {
		t.Fatal(err)
	}
	built := Levels()
	if len(got) < len(built) {
		t.Fatalf("got %d levels, want at least %d", len(got), len(built))
	}
	for i := range built {
		for r := range built[i] {
			if got[i][r] != built[i][r] {
				t.Fatalf("level %d row %d: file %q, built %q", i+1, r+1, got[i][r], built[i][r])
			}
		}
	}
	hard, err := ParseFile("testdata/hard000.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(hard) != 10 {
		t.Fatalf("hard file has %d levels, want 10", len(hard))
	}
}
