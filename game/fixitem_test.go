package game

// Characterization tests for the two move sequences filed with the
// "engine corrupts board state" fix item in PLAN.md. The engine is correct
// here: these boards and counters were cross-checked against an independent
// Python simulator (/tmp/opencode/qb-sim/sim.py, byte-identical) and a BFS
// solver (min solution for puzzle 0 is 23 moves, so the filed 28-move
// sequence cannot be a solution under standard rules). The tests pin the
// standard-rules behavior so any future real corruption goes red.
//
// The filed checks demand the opposite of the rules GOAL.md pins:
//   - "uuuuurullrrrlddruulddlddruuu" | tail -n1 | grep -qx solved
//     cannot pass: the sequence leaves box (6,6) against a wall (the 'r' at
//     index 24 is blocked), so the level is not solved. The author's real
//     32-move solution (pinned in CI) does solve and still passes.
//   - "uuuuurulll" | sed -n '3p' | grep -q '@'
//     cannot pass: the player deterministically ends on goal (3,2), which
//     GOAL.md line 6 requires to render as '+', not '@'.

import (
	"strings"
	"testing"
)

// puzzle0 are the rows of vendored level 1 (levels/000.txt, puzzle 0),
// verified identical to the reference at .git/openloop-ref/000.txt.
var puzzle0 = []string{
	"##########",
	"###    . #",
	"## .   $.#",
	"##    .$ #",
	"#####    #",
	"####   ###",
	"##### $###",
	"#####$ ###",
	"#####@####",
	"##########",
}

func applySeq(t *testing.T, moves string) *Game {
	t.Helper()
	g := newTest(t, puzzle0...)
	for i := 0; i < len(moves); i++ {
		var d Dir
		switch moves[i] {
		case 'u':
			d = Up
		case 'd':
			d = Down
		case 'l':
			d = Left
		case 'r':
			d = Right
		default:
			t.Fatalf("bad move %q at %d", moves[i], i)
		}
		g.Move(d)
	}
	return g
}

func TestFiledSequence1IsNotASolution(t *testing.T) {
	g := applySeq(t, "uuuuurullrrrlddruulddlddruuu")
	if g.Moves() != 27 || g.Pushes() != 10 {
		t.Fatalf("moves=%d pushes=%d, want 27/10", g.Moves(), g.Pushes())
	}
	if g.Solved() {
		t.Fatal("filed 28-move sequence must not solve puzzle 0 (min solution is 23 moves)")
	}
	want := strings.Join([]string{
		"##########",
		"###    * #",
		"## *    *#",
		"##   @.  #",
		"#####    #",
		"####   ###",
		"##### $###",
		"#####  ###",
		"##### ####",
		"##########",
	}, "\n")
	if got := strings.Join(g.Rows(), "\n"); got != want {
		t.Fatalf("board:\n%s\nwant:\n%s", got, want)
	}
}

func TestFiledSequence2EndsPlayerOnGoal(t *testing.T) {
	g := applySeq(t, "uuuuurulll")
	if g.Moves() != 10 || g.Pushes() != 8 {
		t.Fatalf("moves=%d pushes=%d, want 10/8", g.Moves(), g.Pushes())
	}
	if g.Solved() {
		t.Fatal("10 moves cannot solve puzzle 0")
	}
	// GOAL.md line 6: '+' is player on a goal. The player ends on goal
	// (3,2), so row y=2 must carry '+', never '@'.
	if got := g.Rows()[2]; got != "##$+   $.#" {
		t.Fatalf("row 2 = %q, want %q", got, "##$+   $.#")
	}
	if strings.Contains(g.Rows()[2], "@") {
		t.Fatal("player on a goal must render '+', not '@'")
	}
}
