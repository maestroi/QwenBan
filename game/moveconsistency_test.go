package game

// Regression test for the originally reported 28-key level-1 sequence.
// The two-player-marker report was traced to the play harness duplicating a
// keystroke, not to the engine: after any sequence of legal moves the board
// must still hold exactly one player marker ('@' or '+') and all four boxes
// ('$' or '*'). These invariants follow from GOAL.md's Sokoban rules (one
// player, boxes are never created or destroyed), not from any recorded
// output, so the test can fail for real: mutation-verified red by duplicating
// the player marker and by dropping a box in Rows() (see NOTES.md).
//
// The exact end board after this sequence is pinned by
// TestFiledSequence1IsNotASolution in fixitem_test.go.

import (
	"strings"
	"testing"
)

const filed28 = "uuuuurullrrrlddruulddlddruuu"

func TestMoveConsistencyUnderFiled28KeySequence(t *testing.T) {
	g := applySeq(t, filed28)
	board := strings.Join(g.Rows(), "\n")

	if n := strings.Count(board, "@") + strings.Count(board, "+"); n != 1 {
		t.Fatalf("player markers = %d, want exactly 1:\n%s", n, board)
	}
	if n := strings.Count(board, "$") + strings.Count(board, "*"); n != 4 {
		t.Fatalf("boxes = %d, want all 4:\n%s", n, board)
	}
}
