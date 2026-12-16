package solver

import (
	"errors"
	"testing"

	"qwenban/internal/sokoban"
)

func replay(t *testing.T, rows string, steps []Step) *sokoban.Game {
	t.Helper()
	g, err := sokoban.NewLevel(rows)
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range steps {
		if !g.Move(st.Dir) {
			t.Fatalf("step %v blocked", st)
		}
	}
	return g
}

func TestWikiExampleSolvesToR(t *testing.T) {
	steps, err := SolveRows("#####\n#@$.#\n#####")
	if err != nil {
		t.Fatalf("SolveRows: %v", err)
	}
	if got := Steps(steps); got != "R" {
		t.Errorf("solution = %q, want R", got)
	}
}

func TestUnsolvableLevel(t *testing.T) {
	// The box sits in a dead corner; the goal is out of reach.
	_, err := SolveRows("######\n#$   #\n#@  .#\n######")
	if !errors.Is(err, ErrNoSolution) {
		t.Errorf("err = %v, want ErrNoSolution", err)
	}
}

func TestSolvedBoardHasNoMoves(t *testing.T) {
	steps, err := SolveRows("#####\n#*@.#\n#####")
	if err != nil {
		t.Fatalf("SolveRows: %v", err)
	}
	if len(steps) != 0 {
		t.Errorf("steps = %v, want none", Steps(steps))
	}
}

func TestLevel1SolvesAndPlays(t *testing.T) {
	rows := "##########\n###    . #\n## .   $.#\n##    .$ #\n#####    #\n####   ###\n##### $###\n#####$ ###\n#####@####\n##########"
	steps, err := SolveRows(rows)
	if err != nil {
		t.Fatalf("SolveRows: %v", err)
	}
	sol := Steps(steps)
	g := replay(t, rows, steps)
	if !g.Solved() {
		t.Errorf("solution %q does not solve level 1", sol)
	}
	n := 0
	for _, ch := range sol {
		if ch >= 'A' && ch <= 'Z' {
			n++
		}
	}
	if n > 15 {
		t.Errorf("solution %q has %d pushes, want at most the known 15", sol, n)
	}
}

func TestHintFromMidGame(t *testing.T) {
	rows := "##########\n###    . #\n## .   $.#\n##    .$ #\n#####    #\n####   ###\n##### $###\n#####$ ###\n#####@####\n##########"
	steps, err := SolveRows(rows)
	if err != nil {
		t.Fatalf("SolveRows: %v", err)
	}
	g, err := sokoban.NewLevel(rows)
	if err != nil {
		t.Fatal(err)
	}
	// Play up to (and including) the first push.
	for _, st := range steps {
		if st.Push {
			g.Move(st.Dir)
			break
		}
		g.Move(st.Dir)
	}
	more, err := Solve(g.Board())
	if err != nil {
		t.Fatalf("Solve from mid-game: %v", err)
	}
	// Finish the level with the new solution.
	for _, st := range more {
		if !g.Move(st.Dir) {
			t.Fatalf("mid-game step blocked")
		}
	}
	if !g.Solved() {
		t.Error("mid-game solution does not solve the level")
	}
}
