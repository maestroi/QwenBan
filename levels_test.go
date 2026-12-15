package main

import (
	"strings"
	"testing"
)

// wantPuzzle0 is puzzle 0 of the pinned Boxoban 000.txt (commit 78011d8),
// transcribed from the reference file, not from our own output.
const wantPuzzle0 = "##########\n" +
	"###    . #\n" +
	"## .   $.#\n" +
	"##    .$ #\n" +
	"#####    #\n" +
	"####   ###\n" +
	"##### $###\n" +
	"#####$ ###\n" +
	"#####@####\n" +
	"##########"

func TestLevelOneIsPuzzleZero(t *testing.T) {
	got, err := Level(1)
	if err != nil {
		t.Fatalf("Level(1): %v", err)
	}
	if got != wantPuzzle0 {
		t.Errorf("Level(1) != puzzle 0 of pinned 000.txt:\ngot:\n%s\nwant:\n%s", got, wantPuzzle0)
	}
}

func TestLevel100IsPuzzleNinetyNine(t *testing.T) {
	got, err := Level(100)
	if err != nil {
		t.Fatalf("Level(100): %v", err)
	}
	if rows := strings.Split(got, "\n"); len(rows) != 10 {
		t.Errorf("Level(100) has %d rows, want 10", len(rows))
	}
}

func TestLevelOutOfBounds(t *testing.T) {
	for _, n := range []int{-1, 0, 101, 1000} {
		if _, err := Level(n); err == nil {
			t.Errorf("Level(%d): want error, got nil", n)
		}
	}
}
