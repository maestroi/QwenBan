package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestSolveWikiExample asserts the documented M2 answer: the Wiki example
// (ACCEPTANCE.md, solution hand-derived there) solves with the single push R.
func TestSolveWikiExample(t *testing.T) {
	moves, ok := Solve("#####\n#@$.#\n#####")
	if !ok {
		t.Fatal("Solve(wiki): ok=false, want true")
	}
	if moves != "R" {
		t.Errorf("Solve(wiki) = %q, want %q", moves, "R")
	}
}

// TestSolveUnsolvable reports no solution for a box frozen in a corner: the
// player can never get behind it, and the goal stays empty.
func TestSolveUnsolvable(t *testing.T) {
	if moves, ok := Solve("#####\n#$  #\n#@ .#\n#####"); ok {
		t.Errorf("Solve(corner box): ok=true with %q, want false", moves)
	}
}

// TestSolveReplaysThroughGame ties the solver's move string to the real rules
// engine: replaying the moves through NewGame+Move (headless-style, case
// folded) must reach Solved().
func TestSolveReplaysThroughGame(t *testing.T) {
	text := "########\n#@  $ .#\n########"
	moves, ok := Solve(text)
	if !ok {
		t.Fatalf("Solve(two-push level): ok=false, want true")
	}
	g, err := NewGame(text)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	for _, c := range strings.ToLower(moves) {
		d, ok := dirFromRune(c)
		if !ok {
			t.Fatalf("Solve returned invalid move %q in %q", c, moves)
		}
		if !g.Move(d) {
			t.Errorf("replay: Move(%q) blocked while replaying %q", c, moves)
		}
	}
	if !g.Solved() {
		t.Errorf("replaying %q through the game did not solve it; board:\n%s", moves, strings.Join(g.Rows(), "\n"))
	}
}

// TestSolveCommand runs the whole CLI path: solve FILE prints one line "R"
// and exits 0 (ACCEPTANCE.md M2).
func TestSolveCommand(t *testing.T) {
	p := writeXSB(t, "#####\n#@$.# \n#####\n")
	var out, errOut bytes.Buffer
	if rc := run([]string{"solve", p}, &out, &errOut); rc != 0 {
		t.Fatalf("solve exit %d, want 0 (stderr: %s)", rc, errOut.String())
	}
	if got := strings.TrimSpace(out.String()); got != "R" {
		t.Errorf("solve printed %q, want %q", got, "R")
	}
}
