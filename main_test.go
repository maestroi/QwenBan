package main

import (
	"testing"

	"qwenban/internal/sokoban"
)

func TestParseMoves(t *testing.T) {
	got, err := parseMoves("uUlLdDrR")
	if err != nil {
		t.Fatalf("parseMoves: %v", err)
	}
	want := []sokoban.Dir{
		sokoban.Up, sokoban.Up,
		sokoban.Left, sokoban.Left,
		sokoban.Down, sokoban.Down,
		sokoban.Right, sokoban.Right,
	}
	if len(got) != len(want) {
		t.Fatalf("parseMoves: %d moves, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("move %d: got %d, want %d", i, got[i], want[i])
		}
	}
	if got, err := parseMoves(""); err != nil || len(got) != 0 {
		t.Errorf("empty moves: %v %d", err, len(got))
	}
	for _, bad := range []string{"x", "u x", "1", "U!"} {
		if _, err := parseMoves(bad); err == nil {
			t.Errorf("parseMoves(%q) accepted a bad letter", bad)
		}
	}
}
