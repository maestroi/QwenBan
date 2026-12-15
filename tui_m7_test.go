package main

import "testing"

// M7 expectations come from GOAL.md, not this program's output:
//   - solved status "Solved in M moves, P pushes. Enter: next level" (GOAL.md
//     item: "the status line says `Solved in M moves, P pushes. Enter: next
//     level`; Enter starts the next level (after level 100, back to the list)")
//   - the level-1 solution "uuuudddruuuurdrulullldr" (23 moves, 15 pushes) is
//     the solver-derived string recorded in tui_m6_test.go / checks/m6.sh,
//     confirmed `solved` by --headless against the pinned puzzle 0.

func TestM7SolvedStatusHasEnterHint(t *testing.T) {
	g := playedGame(t) // solves level 1: 23 moves, 15 pushes
	want := "Solved in 23 moves, 15 pushes. Enter: next level"
	if got := playFrame(g); !containsLine(got, want) {
		t.Errorf("solved status %q not in frame %q", want, got)
	}
}

func TestM7NextLevelAfterSolved(t *testing.T) {
	if got := nextLevelAfterSolved(100); got != nil {
		t.Errorf("after level 100 Enter must return to the list, got level %d", got.Level)
	}
	g := nextLevelAfterSolved(1)
	if g == nil {
		t.Fatal("Enter after solving level 1 must start level 2")
	}
	if g.Level != 2 || g.Moves != 0 || g.Pushes != 0 || g.Solved() {
		t.Errorf("level 2 fresh: level %d moves %d pushes %d solved %v, want 2/0/0/false",
			g.Level, g.Moves, g.Pushes, g.Solved())
	}
}

func TestM7PlayEnterTarget(t *testing.T) {
	// Solved level 1 -> fresh level 2.
	g := playedGame(t)
	next := playEnterTarget(g)
	if next == nil || next.Level != 2 || next.Moves != 0 {
		t.Fatalf("Enter on solved level 1 = %v, want fresh level 2", next)
	}
	// Unresolved level -> unchanged (Enter is only the hint on the solved line).
	g2 := newBuiltInGame(5)
	if g2 == nil {
		t.Fatal("newBuiltInGame(5): nil")
	}
	if got := playEnterTarget(g2); got != g2 {
		t.Errorf("Enter on an unsolved level must not switch levels")
	}
}
