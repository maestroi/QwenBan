package levels

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pinnedFile is the vendored copy of the pinned Boxoban file
// (unfiltered/test/000.txt at commit 78011d8c…), so the fidelity test works
// offline.
var pinnedFile = filepath.Join("testdata", "000.txt")

// parseBoxoban reads a Boxoban file into puzzles: each puzzle is its 10 grid
// rows, taken from after its "; N" header up to the next blank line.
func parseBoxoban(t *testing.T, path string) [][]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var puzzles [][]string
	var cur []string
	n := -1
	flush := func() {
		if cur == nil {
			return
		}
		if len(cur) != 10 {
			t.Fatalf("puzzle ; %d has %d rows, want 10", n, len(cur))
		}
		puzzles = append(puzzles, cur)
		cur = nil
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, ";") {
			flush()
			if _, err := fmt.Sscanf(line, "; %d", &n); err != nil {
				t.Fatalf("bad header %q: %v", line, err)
			}
			continue
		}
		if line == "" {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return puzzles
}

// TestAllMatchPinnedBoxobanFile: every built-in level is the Boxoban puzzle it
// claims to be — level N equals puzzle N-1 of the pinned file, row for row.
func TestAllMatchPinnedBoxobanFile(t *testing.T) {
	puzzles := parseBoxoban(t, pinnedFile)
	if len(puzzles) != 1000 {
		t.Fatalf("pinned file has %d puzzles, want 1000", len(puzzles))
	}
	all := All()
	if len(all) != 100 {
		t.Fatalf("All() has %d levels, want 100", len(all))
	}
	for i, got := range all {
		want := strings.Join(puzzles[i], "\n")
		if got != want {
			t.Errorf("level %d is not puzzle ; %d row for row:\n got %q\nwant %q", i+1, i, got, want)
		}
	}
}

// TestLevelShape checks the Boxoban shape of every built-in level: 10×10 grid,
// four boxes, four goals, one player.
func TestLevelShape(t *testing.T) {
	for i, lvl := range All() {
		rows := strings.Split(lvl, "\n")
		if len(rows) != 10 {
			t.Errorf("level %d: %d rows, want 10", i+1, len(rows))
			continue
		}
		boxes, goals, players := 0, 0, 0
		for r, row := range rows {
			if len(row) != 10 {
				t.Errorf("level %d row %d: width %d, want 10", i+1, r+1, len(row))
			}
			for _, c := range row {
				switch c {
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
				}
			}
		}
		if boxes != 4 {
			t.Errorf("level %d: %d boxes, want 4", i+1, boxes)
		}
		if goals != 4 {
			t.Errorf("level %d: %d goals, want 4", i+1, goals)
		}
		if players != 1 {
			t.Errorf("level %d: %d players, want 1", i+1, players)
		}
	}
}
