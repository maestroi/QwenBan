package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// loadLevels parses a testdata level file with the product's parser.
func loadLevels(t *testing.T, path string) []Board {
	t.Helper()
	levels, err := ParseLevelFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return levels
}

// replay plays sol on b and reports whether it ends solved.
func replay(t *testing.T, b Board, sol string) bool {
	t.Helper()
	g := NewGame(b)
	for i := 0; i < len(sol); i++ {
		dx, dy, ok := moveDir(sol[i])
		if !ok {
			t.Fatalf("solution letter %q is no move", sol[i])
		}
		g.Move(dx, dy)
	}
	return g.Solved()
}

// TestSolveWiki: the Sokoban Wiki example solves with the single right push.
func TestSolveWiki(t *testing.T) {
	levels := loadLevels(t, "testdata/wiki.xsb")
	if len(levels) != 1 {
		t.Fatalf("wiki.xsb holds %d levels, want 1", len(levels))
	}
	sol, first, ok := Solve(levels[0])
	if !ok {
		t.Fatal("wiki.xsb: no solution")
	}
	if sol != "R" {
		t.Errorf("wiki.xsb solution: %q, want R", sol)
	}
	if first == nil || first.bx != 2 || first.by != 1 || first.dx != 1 || first.dy != 0 {
		t.Errorf("wiki.xsb first push: %+v, want box (2,1) right", first)
	}
}

// TestSolveUnsolvable: a box in a dead corner has no solution.
func TestSolveUnsolvable(t *testing.T) {
	levels := loadLevels(t, "testdata/unsolvable.xsb")
	if _, _, ok := Solve(levels[0]); ok {
		t.Error("unsolvable.xsb: solver found a solution")
	}
}

// TestSolveReplaysSolves replays every solver output on its own board:
// the first ten unfiltered puzzles, the first ten hard puzzles, and both
// levels of the classic file must all end solved.
func TestSolveReplaysSolves(t *testing.T) {
	var files []string
	for i := 1; i <= 10; i++ {
		files = append(files, fmt.Sprintf("testdata/unfiltered-%02d.xsb", i),
			fmt.Sprintf("testdata/hard-%02d.xsb", i))
	}
	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			b := loadLevels(t, f)[0]
			sol, _, ok := Solve(b)
			if !ok {
				t.Fatalf("%s: no solution", f)
			}
			if !replay(t, b, sol) {
				t.Errorf("%s: solution %q does not solve", f, sol)
			}
		})
	}
	t.Run("classic", func(t *testing.T) {
		for i, b := range loadLevels(t, "testdata/classic.xsb") {
			sol, _, ok := Solve(b)
			if !ok {
				t.Fatalf("classic.xsb level %d: no solution", i+1)
			}
			if !replay(t, b, sol) {
				t.Errorf("classic.xsb level %d: solution %q does not solve", i+1, sol)
			}
		}
	})
}

// TestSolveDeterministic: the same board always yields the same solution.
func TestSolveDeterministic(t *testing.T) {
	b := loadLevels(t, "testdata/hard-03.xsb")[0]
	a, _, ok1 := Solve(b)
	c, _, ok2 := Solve(b)
	if !ok1 || !ok2 {
		t.Fatal("hard-03: no solution")
	}
	if a != c {
		t.Errorf("hard-03 solved differently: %q vs %q", a, c)
	}
}

// TestFirstPushIsTheFirstPush: the hint's first push is the solution's
// first push, on the box it names.
func TestFirstPushIsTheFirstPush(t *testing.T) {
	for _, f := range []string{"testdata/hard-05.xsb", "testdata/unfiltered-01.xsb"} {
		b := loadLevels(t, f)[0]
		sol, first, ok := Solve(b)
		if !ok || first == nil {
			t.Fatalf("%s: no solution or no first push", f)
		}
		// Replay: the first upper-case letter is the first push; the
		// box it pushes stands in front of the player and must be the
		// box the hint names.
		g := NewGame(b)
		found := false
		for i := 0; i < len(sol) && !found; i++ {
			dx, dy, _ := moveDir(sol[i])
			isPush := sol[i] >= 'A' && sol[i] <= 'Z'
			bx, by := g.b.px+dx, g.b.py+dy
			g.Move(dx, dy)
			if isPush {
				if bx != first.bx || by != first.by {
					t.Errorf("%s: hint names box (%d,%d), solution's first push is (%d,%d)",
						f, first.bx+1, first.by+1, bx+1, by+1)
				}
				found = true
			}
		}
		if !found {
			t.Errorf("%s: solution %q has no push", f, sol)
		}
	}
}

// TestSolveSolvedAtStart: a solved board needs no moves.
func TestSolveSolvedAtStart(t *testing.T) {
	b, err := Parse([]string{"#####", "#*@*#", "#####"})
	if err != nil {
		t.Fatal(err)
	}
	// Two boxes on two goals: solved before the first move.
	sol, _, ok := Solve(b)
	if !ok || sol != "" {
		t.Errorf("solved board: sol %q ok %v, want \"\" true", sol, ok)
	}
}

// TestSolveBigBoxLevel: the 20x10 eight-box level solves (its solution is
// long; this guards the search against blow-ups on wider boards).
func TestSolveBigBoxLevel(t *testing.T) {
	b := loadLevels(t, "testdata/classic.xsb")[1]
	sol, _, ok := Solve(b)
	if !ok {
		t.Fatal("classic.xsb level 2: no solution")
	}
	if !replay(t, b, sol) {
		t.Errorf("classic.xsb level 2: solution does not solve")
	}
	if strings.ContainsAny(sol, "abcdefghijklmnopqrstuvwxyz") == false {
		t.Errorf("classic.xsb level 2: solution has no walks: %q", sol)
	}
}

// TestDeadPositions: after the moves that strand a box for good, the
// solver finds no solution — the position a hint reports as stuck.
func TestDeadPositions(t *testing.T) {
	cases := []struct {
		file  string
		moves string // arrows as letters: l u r d
	}{
		// deadlock.xsb: the box is pushed to the goal-less bottom row.
		{"testdata/deadlock.xsb", "rrdd"},
		// corner.xsb: the box is walked into the top-left corner.
		{"testdata/corner.xsb", "rrrdlldlu"},
	}
	for _, c := range cases {
		b := loadLevels(t, c.file)[0]
		g := NewGame(b)
		for i := 0; i < len(c.moves); i++ {
			dx, dy, ok := moveDir(c.moves[i])
			if !ok {
				t.Fatalf("%s: bad move letter %q", c.file, c.moves[i])
			}
			g.Move(dx, dy)
		}
		if _, _, ok := Solve(g.Board()); ok {
			t.Errorf("%s after %q: solver found a solution in a dead position", c.file, c.moves)
		}
	}
}
