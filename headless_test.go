package main

import (
	"strings"
	"testing"
)

// solution0 is puzzle 0's winning sequence, derived with a BFS solver and
// verified by TestHeadlessSolvedLevel1 below.
const solution0 = "uuuudddruuuurdrulullldr"

func TestApplyMovesPush(t *testing.T) {
	rows, solved, err := applyMoves(1, "u")
	if err != nil {
		t.Fatal(err)
	}
	if solved {
		t.Error("one push: want not solved")
	}
	// Puzzle 0: player (5,8), box above it at (5,7); 'u' pushes the box to
	// (5,6) and the player steps to (5,7). Rows 6-8 of the level change:
	want := []string{
		"##########",
		"###    . #",
		"## .   $.#",
		"##    .$ #",
		"#####    #",
		"####   ###",
		"#####$$###",
		"#####@ ###",
		"##### ####",
		"##########",
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Errorf("row %d after u: %q, want %q", i, rows[i], want[i])
		}
	}
}

func TestApplyMovesCaseAndBlocked(t *testing.T) {
	upper, _, err := applyMoves(1, "U")
	if err != nil {
		t.Fatal(err)
	}
	lower, _, err := applyMoves(1, "u")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(upper, "\n") != strings.Join(lower, "\n") {
		t.Errorf("U and u differ:\n%s\n%s", upper, lower)
	}
	// 'd' walks into the wall below the player: nothing changes, no move.
	unchanged, _, err := applyMoves(1, "d")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Level(1)
	if strings.Join(unchanged, "\n") != strings.Join(b.Render(), "\n") {
		t.Errorf("blocked d changed the board:\n%s", unchanged)
	}
}

func TestApplyMovesBadLetter(t *testing.T) {
	if _, _, err := applyMoves(1, "lx"); err == nil {
		t.Error("bad letter: want error")
	}
	if _, _, err := applyMoves(101, "u"); err == nil {
		t.Error("level out of range: want error")
	}
}

func TestHeadlessSolvedLevel1(t *testing.T) {
	rows, solved, err := applyMoves(1, solution0)
	if err != nil {
		t.Fatal(err)
	}
	if !solved {
		t.Error("puzzle 0 solution: want solved")
	}
	// All four boxes sit on goals; the board shows them as '*' or the goal
	// stays covered by a box. Row check: no '$' left anywhere.
	for i, r := range rows {
		if strings.ContainsRune(r, '$') {
			t.Errorf("row %d still has a loose box: %q", i, r)
		}
	}
}

func TestMoveDir(t *testing.T) {
	for _, c := range "lLuUrRdD" {
		if _, _, ok := moveDir(byte(c)); !ok {
			t.Errorf("moveDir(%q): not a move", c)
		}
	}
	for _, c := range "xX#1 .@" {
		if _, _, ok := moveDir(byte(c)); ok {
			t.Errorf("moveDir(%q): should not be a move", c)
		}
	}
}
