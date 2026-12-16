package solver

import (
	"testing"

	"qwenban/game"
	"qwenban/levels"
)

// replay runs the steps on a fresh state of the rows and reports the
// final state; a solution must end solved.
func replay(t *testing.T, rows []string, steps []Step) {
	t.Helper()
	st, err := game.NewState(rows)
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	for i, s := range steps {
		if !st.Move(s.Dir) {
			t.Fatalf("step %d (%v): move blocked", i, s.Dir)
		}
	}
	if !st.Solved() {
		t.Fatalf("steps %q did not solve", Letters(steps))
	}
}

func TestSolveWikiExample(t *testing.T) {
	rows := []string{"#####", "#@$.#", "#####"}
	v, err := NewBoard(rows)
	if err != nil {
		t.Fatal(err)
	}
	steps, ok := Solve(v)
	if !ok {
		t.Fatal("wiki example reported unsolvable")
	}
	if got := Letters(steps); got != "R" {
		t.Fatalf("letters = %q, want %q", got, "R")
	}
	replay(t, rows, steps)
}

func TestSolveCornerUnsolvable(t *testing.T) {
	rows := []string{
		"####",
		"#$ #",
		"#@.#",
		"####",
	}
	v, err := NewBoard(rows)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := Solve(v); ok {
		t.Fatal("cornered box reported solvable")
	}
}

func TestSolveFreezeUnsolvable(t *testing.T) {
	// A 2x2 block of boxes that can never move: frozen, off the goals.
	rows := []string{
		"#######",
		"#@    #",
		"#     #",
		"# $$  #",
		"# $$  #",
		"# ..  #",
		"# ..  #",
		"#######",
	}
	v, err := NewBoard(rows)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := Solve(v); ok {
		t.Fatal("frozen block reported solvable")
	}
}

func TestSolveExhaustUnsolvable(t *testing.T) {
	// The box can only travel row 2, the goal sits on row 4: no solution
	// without deadlocks; the search must exhaust and say so.
	rows := []string{
		"#######",
		"#@    #",
		"##$#  #",
		"#    .#",
		"#######",
	}
	v, err := NewBoard(rows)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := Solve(v); ok {
		t.Fatal("unreachable goal reported solvable")
	}
}

func TestSolveWalkThenPush(t *testing.T) {
	// The player walks right, then pushes the box down onto the goal.
	rows := []string{
		"#######",
		"#@    #",
		"# $   #",
		"# .   #",
		"#     #",
		"#######",
	}
	v, err := NewBoard(rows)
	if err != nil {
		t.Fatal(err)
	}
	steps, ok := Solve(v)
	if !ok {
		t.Fatal("reported unsolvable")
	}
	if got := Letters(steps); got != "rD" {
		t.Fatalf("letters = %q, want %q", got, "rD")
	}
	replay(t, rows, steps)
}

func TestSolveBoxoban(t *testing.T) {
	// The first puzzles of the embedded Boxoban file solve, and the
	// printed letters replay to solved through the game's own rules.
	ls := levels.All()
	for n := 1; n <= 3; n++ {
		v, err := NewBoard(ls[n-1])
		if err != nil {
			t.Fatalf("level %d: %v", n, err)
		}
		steps, ok := Solve(v)
		if !ok {
			t.Fatalf("level %d: reported unsolvable", n)
		}
		letters := Letters(steps)
		st, err := game.NewState(ls[n-1])
		if err != nil {
			t.Fatalf("level %d: %v", n, err)
		}
		ds, err := game.ParseMoves(letters)
		if err != nil {
			t.Fatalf("level %d: letters %q: %v", n, letters, err)
		}
		for _, d := range ds {
			st.Move(d)
		}
		if !st.Solved() {
			t.Fatalf("level %d: letters %q did not solve", n, letters)
		}
	}
}
