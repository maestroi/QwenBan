package main

import "testing"

// M6 expectations come from external references, not this program's output:
//   - key legend "u undo  r restart": GOAL.md
//   - solved status "Solved in M moves, P pushes.": GOAL.md (M6 shows the
//     counters; M7 appends "Enter: next level")
//   - solution "uuuudddruuuurdrulullldr" (23 moves, 15 pushes): derived by BFS
//     over the rules on pinned 000.txt puzzle 0 rows (the same rows levels.go
//     embeds, cmp-equal to the pinned fetch), confirmed `solved` by
//     --headless. checks/m6.sh records the WASD twin for typing into the TUI,
//     where u/r are undo/restart and d is right.
const m6Solution = "uuuudddruuuurdrulullldr" // 23 moves, 15 pushes (solver-derived)

func TestM6ParseKeyUndoRestart(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"u", actUndo},
		{"r", actRestart},
	}
	for _, c := range cases {
		act, n := parseKey([]byte(c.in))
		if act != c.want || n != 1 {
			t.Errorf("parseKey(%q) = (%d,%d), want (%d,1)", c.in, act, n, c.want)
		}
	}
}

func TestM6PlayDirExcludesUndoRestart(t *testing.T) {
	for _, act := range []int{actUndo, actRestart} {
		if _, ok := playDir(act); ok {
			t.Errorf("playDir(%d) reported a move; undo/restart are not moves", act)
		}
	}
}

// playedGame plays the solver-derived solution on level 1 and requires it to
// solve: every Move must land (the solution is legal on the reference rows).
func playedGame(t *testing.T) *Game {
	t.Helper()
	g := newBuiltInGame(1)
	if g == nil {
		t.Fatal("newBuiltInGame(1): nil")
	}
	for _, c := range m6Solution {
		d, ok := dirFromRune(c)
		if !ok {
			t.Fatalf("solution char %q is not a move", c)
		}
		if !g.Move(d) {
			t.Fatalf("solution move %q blocked at moves %d", c, g.Moves)
		}
	}
	if !g.Solved() {
		t.Fatal("solution did not solve level 1")
	}
	return g
}

func TestM6SolvedStatus(t *testing.T) {
	g := playedGame(t)
	f := playFrame(g)
	// Re-recorded for M7: GOAL.md's solved line is "Solved in M moves, P
	// pushes. Enter: next level" (M6 pinned the counters-only form).
	want := "Solved in 23 moves, 15 pushes. Enter: next level"
	if !containsLine(f, want) {
		t.Errorf("solved status %q not in frame %q", want, f)
	}
}

func TestM6UndoAndRestartAfterSolved(t *testing.T) {
	g := playedGame(t)
	g.Undo() // the last solution move is a push, so pushes drops too
	if g.Solved() {
		t.Error("still solved after one undo")
	}
	if g.Moves != 22 || g.Pushes != 14 {
		t.Errorf("after undo: moves %d pushes %d, want 22/14", g.Moves, g.Pushes)
	}
	want := "Level 1/100  moves 22  pushes 14"
	if f := playFrame(g); !containsLine(f, want) {
		t.Errorf("status after undo %q not in frame %q", want, f)
	}
	g.Restart()
	if g.Moves != 0 || g.Pushes != 0 || g.Solved() {
		t.Errorf("after restart: moves %d pushes %d solved %v, want 0/0/false",
			g.Moves, g.Pushes, g.Solved())
	}
}
