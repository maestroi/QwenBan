package levels

import (
	"os"
	"strings"
	"testing"
)

// TestMatchesPinnedFile is milestone M3: every built-in level must be
// puzzle N-1 of the pinned Boxoban file, row for row. The pinned file
// (first fetch of
// https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt)
// is committed as testdata/000.txt.
func TestMatchesPinnedFile(t *testing.T) {
	data, err := os.ReadFile("testdata/000.txt")
	if err != nil {
		t.Fatalf("reading pinned file: %v", err)
	}
	pinned := parse(string(data), count)
	if len(pinned) != count {
		t.Fatalf("pinned file has %d puzzles, want %d", len(pinned), count)
	}
	built := Levels()
	if len(built) != count {
		t.Fatalf("built file has %d levels, want %d", len(built), count)
	}
	for i := range built {
		for r := range built[i] {
			if built[i][r] != pinned[i][r] {
				t.Fatalf("level %d row %d: built %q, pinned %q", i+1, r+1, built[i][r], pinned[i][r])
			}
		}
	}
}

// TestLevelOneKnown checks level 1 against the ground truth recorded in
// ACCEPTANCE.md (puzzle 0 of the pinned file).
func TestLevelOneKnown(t *testing.T) {
	want := []string{
		"##########",
		"###    . #",
		"## .   $.#",
		"##    .$ #",
		"#####    #",
		"####   ###",
		"##### $###",
		"#####$ ###",
		"#####@####",
		"##########",
	}
	got, err := Level(1)
	if err != nil {
		t.Fatal(err)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("row %d: got %q, want %q", i+1, got[i], want[i])
		}
	}
}

func TestLevelRange(t *testing.T) {
	for _, n := range []int{0, -1, 101, 1000} {
		if _, err := Level(n); err == nil {
			t.Fatalf("Level(%d) should fail", n)
		}
	}
	for _, n := range []int{1, 50, 100} {
		if _, err := Level(n); err != nil {
			t.Fatalf("Level(%d): %v", n, err)
		}
	}
	if Count() != 100 {
		t.Fatalf("Count()=%d", Count())
	}
}

// TestEveryLevelWellFormed checks the Boxoban shape of all levels: 10
// rows of 10 chars, exactly four boxes, four goals, one player.
func TestEveryLevelWellFormed(t *testing.T) {
	for i, rows := range Levels() {
		if len(rows) != 10 {
			t.Fatalf("level %d: %d rows", i+1, len(rows))
		}
		boxes, goals, players := 0, 0, 0
		for r, row := range rows {
			if len(row) != 10 {
				t.Fatalf("level %d row %d: %d chars", i+1, r+1, len(row))
			}
			for c := 0; c < len(row); c++ {
				switch row[c] {
				case '$':
					boxes++
				case '*':
					boxes++
					goals++
				case '.':
					goals++
				case '@':
					players++
				case '+':
					players++
					goals++
				case '#', ' ':
				default:
					t.Fatalf("level %d row %d: bad char %q", i+1, r+1, row[c])
				}
			}
		}
		if boxes != 4 || goals != 4 || players != 1 {
			t.Fatalf("level %d: %d boxes, %d goals, %d players; want 4/4/1", i+1, boxes, goals, players)
		}
	}
}

// TestParseKeepsTrailingSpaces checks the parser does not trim rows.
func TestParseKeepsTrailingSpaces(t *testing.T) {
	text := "; 0\n" + strings.Repeat("          \n", 10)
	got := parse(text, 1)
	if len(got) != 1 || len(got[0]) != 10 {
		t.Fatalf("parse: %v", got)
	}
}
