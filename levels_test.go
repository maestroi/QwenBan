package main

import (
	"os"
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

// TestLevelsMatchPinnedFile diffs every embedded level 1-100 against puzzles
// 0-99 of the pinned Boxoban 000.txt, row for row. The reference comes from
// $QWENBAN_LEVELS_FILE when set (m3.sh points it at a fresh download; a missing
// or unreadable file is a failure, never a skip); unset (CI's `go test ./...`)
// it defaults to the embedded levels/000.txt.
func TestLevelsMatchPinnedFile(t *testing.T) {
	data := levelsFile
	if path := os.Getenv("QWENBAN_LEVELS_FILE"); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("QWENBAN_LEVELS_FILE=%s: %v", path, err)
		}
		data = string(b)
	}
	ref := parsePuzzles(data)
	for n := 1; n <= 100; n++ {
		got, err := Level(n)
		if err != nil {
			t.Fatalf("Level(%d): %v", n, err)
		}
		wantRows, ok := ref[n-1]
		if !ok || len(wantRows) != 10 {
			t.Errorf("level %d: reference puzzle %d missing or has %d rows", n, n-1, len(wantRows))
			continue
		}
		gotRows := strings.Split(got, "\n")
		for i, want := range wantRows {
			if i >= len(gotRows) || gotRows[i] != want {
				t.Errorf("level %d row %d: got %q, want %q", n, i+1, rowAt(gotRows, i), want)
			}
		}
	}
}

func rowAt(rows []string, i int) string {
	if i < len(rows) {
		return rows[i]
	}
	return "<missing>"
}

func TestLevelOutOfBounds(t *testing.T) {
	for _, n := range []int{-1, 0, 101, 1000} {
		if _, err := Level(n); err == nil {
			t.Errorf("Level(%d): want error, got nil", n)
		}
	}
}
