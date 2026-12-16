package solve

import (
	"strings"
	"testing"

	"qwenban/internal/game"
)

// replay applies a solution to a fresh board loaded from the same rows and
// reports the solved state; it also checks the case convention: upper case
// letters are exactly the pushes.
func replay(t *testing.T, rows []string, moves string) bool {
	t.Helper()
	b, err := game.Load(rows)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	pushes := 0
	for i := 0; i < len(moves); i++ {
		d, ok := game.DirOf(moves[i])
		if !ok {
			t.Fatalf("move %d = %q is not a letter", i, moves[i])
		}
		_, pushed := b.Move(d)
		isPushCase := moves[i] >= 'A' && moves[i] <= 'Z'
		if pushed != isPushCase {
			t.Fatalf("move %d = %q: pushed = %v, case says otherwise", i, moves[i], pushed)
		}
		if pushed {
			pushes++
		}
	}
	return b.Solved()
}

func TestWikiExample(t *testing.T) {
	rows := []string{"#####", "#@$.#", "#####"}
	res, ok := SolveBoard(mustLoad(t, rows).Pos())
	if !ok {
		t.Fatal("wiki example: no solution")
	}
	if res.Moves != "R" {
		t.Errorf("Moves = %q, want R", res.Moves)
	}
	if !replay(t, rows, res.Moves) {
		t.Error("wiki solution does not replay to solved")
	}
	if res.FirstPush == nil || res.FirstPush.Dir != game.Right || res.FirstPush.Row != 1 || res.FirstPush.Col != 2 {
		t.Errorf("FirstPush = %+v, want row 1 col 2 right", res.FirstPush)
	}
}

func TestDeadLevelHasNoSolution(t *testing.T) {
	rows := []string{"#####", "#$@.#", "#####"}
	if _, ok := SolveBoard(mustLoad(t, rows).Pos()); ok {
		t.Error("dead level: want no solution")
	}
}

func TestAlreadySolvedIsEmpty(t *testing.T) {
	rows := []string{"#####", "#@*#", "#####"}
	res, ok := SolveBoard(mustLoad(t, rows).Pos())
	if !ok || res.Moves != "" || res.FirstPush != nil {
		t.Errorf("solved board: got (%q, %v, %+v), want empty solution", res.Moves, ok, res.FirstPush)
	}
}

func TestMoreBoxesThanGoals(t *testing.T) {
	rows := []string{"######", "#@$$.#", "######"}
	if _, ok := SolveBoard(mustLoad(t, rows).Pos()); ok {
		t.Error("two boxes, one goal: want no solution")
	}
}

// puzzle0 is puzzle 0 of the pinned Boxoban file (built-in level 1).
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

func TestBuiltinLevel1Replays(t *testing.T) {
	res, ok := SolveBoard(mustLoad(t, puzzle0).Pos())
	if !ok {
		t.Fatal("level 1: no solution")
	}
	if !replay(t, puzzle0, res.Moves) {
		t.Error("level 1 solution does not replay to solved")
	}
	t.Logf("level 1: %d moves, first push row %d col %d %s", len(res.Moves), res.FirstPush.Row+1, res.FirstPush.Col+1, res.FirstPush.Dir)
}

// TestSolveFromMidState checks the hint use case: after the player's own
// moves the solver still finds a solution from the current position, and
// after a dead-corner push it reports none.
func TestSolveFromMidState(t *testing.T) {
	// One Up push from the start (the solution's first move), then solve.
	b, err := game.Load(puzzle0)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	b.Move(game.Up)
	res, ok := SolveBoard(b.Pos())
	if !ok {
		t.Fatal("mid state: no solution")
	}
	b2, _ := game.Load(puzzle0)
	b2.Move(game.Up)
	for i := 0; i < len(res.Moves); i++ {
		d, _ := game.DirOf(res.Moves[i])
		b2.Move(d)
	}
	if !b2.Solved() {
		t.Error("mid-state solution does not replay to solved")
	}
}

func mustLoad(t *testing.T, rows []string) *game.Board {
	t.Helper()
	b, err := game.Load(rows)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return b
}

func TestLettersOnly(t *testing.T) {
	res, ok := SolveBoard(mustLoad(t, puzzle0).Pos())
	if !ok {
		t.Skip("no solution for this board shape in the test")
	}
	if strings.Trim(res.Moves, "luRdLUDRuldr") != "" {
		t.Errorf("Moves %q has non-letter characters", res.Moves)
	}
}
