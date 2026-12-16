package levels

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestAllShape checks the built-in levels are 10x10 with one player,
// four boxes and four goals, the Boxoban shape.
func TestAllShape(t *testing.T) {
	all := All()
	if len(all) != Count {
		t.Fatalf("All() has %d levels, want %d", len(all), Count)
	}
	for i, rows := range all {
		if len(rows) != 10 {
			t.Fatalf("level %d has %d rows, want 10", i+1, len(rows))
		}
		player, boxes, goals := 0, 0, 0
		for r, row := range rows {
			if len(row) != 10 {
				t.Fatalf("level %d row %d has %d chars, want 10", i+1, r, len(row))
			}
			for _, ch := range row {
				switch ch {
				case '#', ' ':
				case '@':
					player++
				case '$':
					boxes++
				case '.':
					goals++
				case '*':
					boxes++
					goals++
				default:
					t.Fatalf("level %d row %d: character %q", i+1, r, ch)
				}
			}
		}
		if player != 1 || boxes != 4 || goals != 4 {
			t.Fatalf("level %d: player=%d boxes=%d goals=%d, want 1/4/4", i+1, player, boxes, goals)
		}
	}
}

// TestMatchesSourceFile re-parses the committed data/000.txt with
// independent code and compares it row for row with All().
func TestMatchesSourceFile(t *testing.T) {
	data, err := os.ReadFile("data/000.txt")
	if err != nil {
		t.Fatalf("read source file: %v", err)
	}
	all := All()
	var cur []string
	id := -1
	seen := 0
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(line, ";") {
			f := strings.Fields(line)
			if len(f) != 2 {
				t.Fatalf("bad header %q", line)
			}
			if _, err := strconv.Atoi(f[1]); err != nil {
				t.Fatalf("bad header %q: %v", line, err)
			}
			cur = nil
			continue
		}
		cur = append(cur, line)
		if len(cur) == 10 {
			id++
			if id >= Count {
				break
			}
			for r := 0; r < 10; r++ {
				if all[id][r] != cur[r] {
					t.Fatalf("level %d row %d: game %q, file %q", id+1, r, all[id][r], cur[r])
				}
			}
			seen++
			cur = nil
		}
	}
	if seen != Count {
		t.Fatalf("compared %d puzzles, want %d", seen, Count)
	}
}

func TestLevelRange(t *testing.T) {
	if _, err := Level(0); err == nil {
		t.Fatal("Level(0) accepted")
	}
	if _, err := Level(Count + 1); err == nil {
		t.Fatal("Level(101) accepted")
	}
	rows, err := Level(1)
	if err != nil {
		t.Fatalf("Level(1): %v", err)
	}
	// Puzzle 0 of 000.txt ends with the row #####@####.
	if rows[8] != "#####@####" {
		t.Fatalf("level 1 row 9 = %q, want #####@####", rows[8])
	}
}
