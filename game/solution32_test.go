package game

// Regression pin for the verified 32-move level-1 solution so engine state
// can never silently diverge from Solved. The sequence and the expected
// counters come from real runs recorded in NOTES.md: the headless check
// (`--headless --level 1 --moves ... | tail -n1` → `solved`, exit 0) and the
// UI run `Solved in 32 moves, 17 pushes` (same sequence in WASD form,
// w=u a=l s=d d=r, letter-for-letter). The end-board invariants (4 boxes on
// goals '*', no '$', exactly one player marker) follow from GOAL.md's rules:
// solved means every box sits on a goal, and the board always shows one
// player.

import (
	"strings"
	"testing"
)

const solution32 = "urUUUUdrrululllrddrdddlUUUUlurrr"

func TestVerifiedLevel1SolutionSolves(t *testing.T) {
	g := newTest(t, puzzle0...)
	for i := 0; i < len(solution32); i++ {
		d, ok := DirFromLetter(solution32[i])
		if !ok {
			t.Fatalf("bad move %q at index %d", solution32[i], i)
		}
		if !g.Move(d) {
			t.Fatalf("move %d (%q) blocked; the verified solution must be fully legal", i, solution32[i])
		}
	}
	if g.Moves() != 32 || g.Pushes() != 17 {
		t.Fatalf("moves=%d pushes=%d, want 32/17 (real UI run, NOTES.md M3)", g.Moves(), g.Pushes())
	}
	if !g.Solved() {
		t.Fatalf("verified 32-move solution must solve level 1:\n%s", strings.Join(g.Rows(), "\n"))
	}
	board := strings.Join(g.Rows(), "\n")
	if n := strings.Count(board, "*"); n != 4 {
		t.Fatalf("boxes on goals = %d, want 4:\n%s", n, board)
	}
	if n := strings.Count(board, "$"); n != 0 {
		t.Fatalf("unpushed boxes = %d, want 0 on a solved board:\n%s", n, board)
	}
	if n := strings.Count(board, "@") + strings.Count(board, "+"); n != 1 {
		t.Fatalf("player markers = %d, want exactly 1:\n%s", n, board)
	}
}
