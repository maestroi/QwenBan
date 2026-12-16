package main

import (
	"strings"
	"testing"
)

// boardRows builds a board from rows, failing the test on error.
func boardRows(t *testing.T, rows ...string) *Board {
	t.Helper()
	b, err := NewBoard(rows)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}
	return b
}

// replay applies a solution line to a board and reports whether it ends
// solved; it fails the test on a letter that is no move.
func replay(t *testing.T, b *Board, sol string) {
	t.Helper()
	for i := 0; i < len(sol); i++ {
		d, ok := parseDir(sol[i])
		if !ok {
			t.Fatalf("solution letter %q is not l/u/r/d", sol[i])
		}
		if !b.Move(d) {
			t.Fatalf("move %d (%q) is blocked: solution is not playable", i, sol[i])
		}
	}
	if !b.Solved() {
		t.Errorf("solution does not solve: board after replay:\n%s", strings.Join(b.Draw(), "\n"))
	}
}

func TestSolveWikiExample(t *testing.T) {
	b := boardRows(t, "#####", "#@$.#", "#####")
	sol, pushes, ok := SolveBoard(b)
	if !ok {
		t.Fatal("the Wiki example is solvable")
	}
	if sol != "R" && sol != "r" {
		t.Errorf("solution = %q; want one right push (R)", sol)
	}
	if len(pushes) != 1 || pushes[0].dir != DirRight {
		t.Errorf("pushes = %v; want one right push", pushes)
	}
}

func TestSolveSealedLevel(t *testing.T) {
	// The box starts in a corner: no solution.
	b := boardRows(t, "#####", "#$@.#", "#####")
	if _, _, ok := SolveBoard(b); ok {
		t.Error("a sealed level must have no solution")
	}
}

func TestSolveWalkAroundBox(t *testing.T) {
	// The player must walk around the box to push it down.
	b := boardRows(t,
		"######",
		"#    #",
		"# @$ #",
		"#    #",
		"#  . #",
		"######",
	)
	sol, _, ok := SolveBoard(b)
	if !ok {
		t.Fatal("this level is solvable")
	}
	replay(t, b, sol)
}

func TestSolveFromMidGamePosition(t *testing.T) {
	// A hint from a position the player reached with their own moves.
	rows, err := Level(1)
	if err != nil {
		t.Fatal(err)
	}
	b := boardRows(t, rows...)
	for _, d := range []Dir{DirUp, DirUp, DirUp, DirUp} {
		if !b.Move(d) {
			t.Fatal("committed solution's first moves must play")
		}
	}
	sol, pushes, ok := SolveBoard(b)
	if !ok {
		t.Fatal("the position after UUUU is still solvable")
	}
	replay(t, b, sol)
	if len(pushes) == 0 {
		t.Fatal("no pushes reported")
	}
}

func TestSolveAllBuiltInLevels(t *testing.T) {
	for n := 1; n <= 100; n++ {
		rows, err := Level(n)
		if err != nil {
			t.Fatalf("level %d: %v", n, err)
		}
		b := boardRows(t, rows...)
		sol, pushes, ok := SolveBoard(b)
		if !ok {
			t.Errorf("level %d: solver found no solution", n)
			continue
		}
		r := boardRows(t, rows...)
		replay(t, r, sol)
		if r.Pushes() != len(pushes) {
			t.Errorf("level %d: replay made %d pushes, solver reported %d", n, r.Pushes(), len(pushes))
		}
	}
}

func TestSolveClassicLevels(t *testing.T) {
	levels, err := ParseLevelFile("testdata/classic.xsb")
	if err != nil {
		t.Fatal(err)
	}
	for n, rows := range levels {
		b := boardRows(t, rows...)
		sol, _, ok := SolveBoard(b)
		if !ok {
			t.Errorf("classic level %d: no solution", n+1)
			continue
		}
		r := boardRows(t, rows...)
		replay(t, r, sol)
	}
}
