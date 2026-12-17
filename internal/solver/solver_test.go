package solver

import (
	"errors"
	"strings"
	"testing"
	"time"

	"qwenban/internal/game"
	"qwenban/internal/levels"
)

// applyMoves replays a solution string on a fresh state; it fails the
// test on a letter that is no move.
func applyMoves(t *testing.T, st *game.State, moves string) {
	t.Helper()
	for _, ch := range strings.ToLower(moves) {
		var d game.Dir
		switch ch {
		case 'u':
			d = game.Up
		case 'd':
			d = game.Down
		case 'l':
			d = game.Left
		case 'r':
			d = game.Right
		default:
			t.Fatalf("bad move letter %q", ch)
		}
		st.Move(d)
	}
}

// replaySolved replays moves on the level and reports whether it ends
// solved.
func replaySolved(t *testing.T, rows []string, moves string) bool {
	t.Helper()
	st := game.New(rows)
	applyMoves(t, st, moves)
	return st.Solved()
}

// TestWikiExample solves the Sokoban Wiki example from GOAL.md: one
// push, upper case.
func TestWikiExample(t *testing.T) {
	rows := []string{"#####", "#@$.#", "#####"}
	pushes, moves, err := Solve(game.New(rows).Board())
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) != 1 || pushes[0].Dir != game.Right {
		t.Fatalf("pushes %v, want one right push", pushes)
	}
	if moves != "R" {
		t.Fatalf("moves %q, want %q", moves, "R")
	}
	if !replaySolved(t, rows, moves) || !replaySolved(t, rows, strings.ToLower(moves)) {
		t.Fatal("solution does not replay to solved")
	}
}

// TestNoSolution finds the unsolvable position: the box is in the
// corner, the player cannot get behind it.
func TestNoSolution(t *testing.T) {
	rows := []string{"######", "#$   #", "#  . #", "#    #", "######"}
	_, _, err := Solve(game.New(rows).Board())
	if !errors.Is(err, ErrNoSolution) {
		t.Fatalf("err = %v, want ErrNoSolution", err)
	}
}

// TestAlreadySolved gives the empty solution.
func TestAlreadySolved(t *testing.T) {
	rows := []string{"#####", "#@*.#", "#####"}
	pushes, moves, err := Solve(game.New(rows).Board())
	if err != nil || len(pushes) != 0 || moves != "" {
		t.Fatalf("pushes %v moves %q err %v, want empty", pushes, moves, err)
	}
}

// TestFromMidGame solves from a position the player reached with a
// wrong push (the box pushed right, the goal is left): the hint must
// still lead to a solution.
func TestFromMidGame(t *testing.T) {
	rows := []string{"##########",
		"#@       #",
		"#  . $   #",
		"##########"}
	st := game.New(rows)
	// Walk along the top, come down and push the box right (wrong way).
	applyMoves(t, st, "rrrdr")
	if st.Pushes() != 1 {
		t.Fatalf("pushes %d, want 1 (the wrong push)", st.Pushes())
	}
	pushes, moves, err := Solve(st.Board())
	if err != nil {
		t.Fatal(err)
	}
	if len(pushes) == 0 {
		t.Fatal("no pushes from a solvable position")
	}
	// Replay the whole solution on the mid-game position.
	full := game.New(rows)
	applyMoves(t, full, "rrrdr")
	applyMoves(t, full, moves)
	if !full.Solved() {
		t.Fatal("mid-game solution does not finish the level")
	}
}

// TestBoxobanUnfilteredFirst10 solves the first ten unfiltered puzzles
// (GOAL.md Success 2), each in seconds.
func TestBoxobanUnfilteredFirst10(t *testing.T) {
	testSet(t, "../levels/testdata/000.txt", 10, 5*time.Second)
}

// TestBoxobanHardFirst10 solves the first ten hard puzzles (GOAL.md
// Success 2: seconds, not minutes).
func TestBoxobanHardFirst10(t *testing.T) {
	testSet(t, "../levels/testdata/hard000.txt", 10, 10*time.Second)
}

func testSet(t *testing.T, path string, n int, limit time.Duration) {
	t.Helper()
	fileLevels, err := levels.ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(fileLevels) < n {
		t.Fatalf("%s has %d levels, want %d", path, len(fileLevels), n)
	}
	for i, rows := range fileLevels[:n] {
		start := time.Now()
		_, moves, err := Solve(game.New(rows).Board())
		if err != nil {
			t.Fatalf("%s puzzle %d: %v", path, i, err)
		}
		if !replaySolved(t, rows, moves) {
			t.Fatalf("%s puzzle %d: solution does not replay to solved", path, i)
		}
		if d := time.Since(start); d > limit {
			t.Fatalf("%s puzzle %d took %v, want under %v", path, i, d, limit)
		}
	}
}
