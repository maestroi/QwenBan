package main

import (
	"strings"
	"testing"
)

// puzzle0 and puzzle99 are rows of the pinned Boxoban file
// (unfiltered/test/000.txt at the commit in REFERENCES.md): level 1 is puzzle
// 0 and level 100 is puzzle 99, row for row.
var puzzle0 = []string{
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

var puzzle99 = []string{
	"##########",
	"##### .  #",
	"### @ $$ #",
	"#####    #",
	"## #    ##",
	"##  $. $ #",
	"##   . .##",
	"##########",
	"##########",
	"##########",
}

func TestLevelsAreWellFormed(t *testing.T) {
	if len(parsedLevels) != numLevels {
		t.Fatalf("embedded levels: %d puzzles, want %d", len(parsedLevels), numLevels)
	}
	for n := 1; n <= numLevels; n++ {
		rows, err := LevelRows(n)
		if err != nil {
			t.Fatalf("level %d: %v", n, err)
		}
		if len(rows) != 10 {
			t.Fatalf("level %d: %d rows, want 10", n, len(rows))
		}
		player, boxes, goals := 0, 0, 0
		for _, row := range rows {
			if len(row) != 10 {
				t.Fatalf("level %d: row %q is %d chars, want 10", n, row, len(row))
			}
			for _, c := range row {
				switch c {
				case '#', '@', '+', '$', '*', '.', ' ':
				default:
					t.Fatalf("level %d: unknown character %q in %q", n, c, row)
				}
				if c == '@' || c == '+' {
					player++
				}
				if c == '$' || c == '*' {
					boxes++
				}
				if c == '.' || c == '+' || c == '*' {
					goals++
				}
			}
		}
		if player != 1 || boxes != 4 || goals != 4 {
			t.Fatalf("level %d: player=%d boxes=%d goals=%d, want 1/4/4", n, player, boxes, goals)
		}
	}
}

func TestLevelOneIsPuzzleZero(t *testing.T) {
	got, err := LevelRows(1)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, "\n") != strings.Join(puzzle0, "\n") {
		t.Fatalf("level 1:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(puzzle0, "\n"))
	}
}

func TestLevelHundredIsPuzzleNinetyNine(t *testing.T) {
	got, err := LevelRows(100)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, "\n") != strings.Join(puzzle99, "\n") {
		t.Fatalf("level 100:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(puzzle99, "\n"))
	}
}

func TestLevelRange(t *testing.T) {
	for _, n := range []int{0, -1, 101, 1000} {
		if _, err := LevelRows(n); err == nil {
			t.Fatalf("LevelRows(%d): nil error, want error", n)
		}
	}
	if _, err := LevelRows(numLevels); err != nil {
		t.Fatalf("LevelRows(%d): %v", numLevels, err)
	}
}
