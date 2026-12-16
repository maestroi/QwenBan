package game

// Pins GOAL.md's rendering rule: a player standing on a goal renders as a
// single '+', never a second '@'. GOAL.md's level-character list ('+' =
// player on goal) and its success criterion 3 (headless board uses the
// standard characters) fix these expected values; the level-1 scenario
// (player deterministically on goal (3,2) after "uuuuurulll") is pinned by
// TestFiledSequence2EndsPlayerOnGoal in fixitem_test.go and asserted
// headlessly by the player-on-goal-plus check in CHECKS.md.
//
// Mutation-verified red: with Rows() rendering '+' as '@', both tests below
// FAIL (see NOTES.md).

import (
	"strings"
	"testing"
)

func TestPlayerWalksOntoGoalRendersPlusNotAt(t *testing.T) {
	g := newTest(t,
		"#####",
		"#@.$#", // player (1,1), goal (2,1), box (3,1)
		"#####",
	)
	if !g.Move(Right) {
		t.Fatal("move right onto the goal should work")
	}
	board := strings.Join(g.Rows(), "\n")
	want := strings.Join([]string{
		"#####",
		"# +$#", // player now on goal (2,1): '+', box still '$'
		"#####",
	}, "\n")
	if board != want {
		t.Fatalf("board:\n%s\nwant:\n%s", board, want)
	}
	if strings.Contains(board, "@") {
		t.Fatalf("player on a goal must render '+', not '@':\n%s", board)
	}
	if n := strings.Count(board, "+"); n != 1 {
		t.Fatalf("'+' markers = %d, want exactly 1:\n%s", n, board)
	}
}

func TestPlayerStartingOnGoalKeepsPlus(t *testing.T) {
	g := newTest(t,
		"####",
		"#+$#", // player starts on goal (1,1), box (2,1)
		"####",
	)
	if got := g.Rows()[1]; got != "#+$#" {
		t.Fatalf("row 1 = %q, want %q (player on goal renders '+')", got, "#+$#")
	}
}
