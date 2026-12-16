package main

import (
	"strings"
	"testing"
)

func mustGame(t *testing.T, rows ...string) *Game {
	t.Helper()
	g, err := NewGame(rows)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	return g
}

func TestMoveWalk(t *testing.T) {
	g := mustGame(t, "#####", "#@ .#", "#####")
	moved, pushed := g.Move(1, 0)
	if !moved || pushed {
		t.Fatalf("walk right: moved=%v pushed=%v, want true,false", moved, pushed)
	}
	if g.Moves() != 1 || g.Pushes() != 0 {
		t.Fatalf("counters after walk: moves=%d pushes=%d, want 1,0", g.Moves(), g.Pushes())
	}
	if got := g.Render()[1]; got != "# @.#" {
		t.Fatalf("board after walk: %q, want %q", got, "# @.#")
	}
}

func TestMoveIntoWallDoesNothing(t *testing.T) {
	g := mustGame(t, "###", "#@#", "###")
	moved, pushed := g.Move(-1, 0)
	if moved || pushed {
		t.Fatalf("move into wall: moved=%v pushed=%v, want false,false", moved, pushed)
	}
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Fatalf("counters after blocked move: %d %d, want 0 0", g.Moves(), g.Pushes())
	}
}

func TestPushOntoFreeSquare(t *testing.T) {
	g := mustGame(t, "#####", "#@$.#", "#####")
	moved, pushed := g.Move(1, 0)
	if !moved || !pushed {
		t.Fatalf("push right: moved=%v pushed=%v, want true,true", moved, pushed)
	}
	if g.Moves() != 1 || g.Pushes() != 1 {
		t.Fatalf("counters: moves=%d pushes=%d, want 1,1", g.Moves(), g.Pushes())
	}
	if got := g.Render()[1]; got != "# @*#" {
		t.Fatalf("board after push: %q, want %q", got, "# @*#")
	}
}

func TestPushIntoBoxBlocked(t *testing.T) {
	g := mustGame(t, "#####", "#@$$#", "#####")
	moved, pushed := g.Move(1, 0)
	if moved || pushed {
		t.Fatalf("push into box: moved=%v pushed=%v, want false,false", moved, pushed)
	}
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Fatalf("counters: %d %d, want 0 0", g.Moves(), g.Pushes())
	}
}

func TestPushIntoWallBlocked(t *testing.T) {
	g := mustGame(t, "####", "#@$#", "####")
	moved, pushed := g.Move(1, 0)
	if moved || pushed {
		t.Fatalf("push into wall: moved=%v pushed=%v, want false,false", moved, pushed)
	}
}

func TestUndoWalkAndPush(t *testing.T) {
	g := mustGame(t, "#####", "#@$.#", "#####")
	g.Move(1, 0)  // push
	g.Move(1, 0)  // blocked? no: player now at 2, box at 3; move right pushes box into wall -> blocked
	g.Move(-1, 0) // walk back
	if !g.Undo() {
		t.Fatal("undo after moves: false, want true")
	}
	if g.Moves() != 1 || g.Pushes() != 1 {
		t.Fatalf("counters after undo: moves=%d pushes=%d, want 1,1", g.Moves(), g.Pushes())
	}
	if got := g.Render()[1]; got != "# @*#" {
		t.Fatalf("board after undo: %q, want %q", got, "# @*#")
	}
	// Undo the push: box goes back onto its square, player back.
	if !g.Undo() {
		t.Fatal("undo of push: false, want true")
	}
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Fatalf("counters: moves=%d pushes=%d, want 0,0", g.Moves(), g.Pushes())
	}
	if got := g.Render()[1]; got != "#@$.#" {
		t.Fatalf("board after undoing push: %q, want %q", got, "#@$.#")
	}
}

func TestUndoEmptyHistory(t *testing.T) {
	g := mustGame(t, "#####", "#@ .#", "#####")
	if g.Undo() {
		t.Fatal("undo with no moves: true, want false")
	}
	g.Move(1, 0)
	g.Undo()
	if g.Undo() {
		t.Fatal("undo beyond start: true, want false")
	}
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Fatalf("counters: %d %d, want 0 0", g.Moves(), g.Pushes())
	}
}

func TestRestart(t *testing.T) {
	g := mustGame(t, "#####", "#@$.#", "#####")
	initial := strings.Join(g.Render(), "\n")
	g.Move(1, 0)
	g.Move(1, 0) // blocked by wall behind box
	g.Restart()
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Fatalf("counters after restart: %d %d, want 0 0", g.Moves(), g.Pushes())
	}
	if got := strings.Join(g.Render(), "\n"); got != initial {
		t.Fatalf("board after restart:\n%s\nwant\n%s", got, initial)
	}
	if g.Undo() {
		t.Fatal("undo after restart: true, want false")
	}
}

func TestSolved(t *testing.T) {
	g := mustGame(t, "####", "#@$.", "####")
	if g.Solved() {
		t.Fatal("solved before any move: true, want false")
	}
	g.Move(1, 0) // push box onto goal
	if !g.Solved() {
		t.Fatal("solved after pushing box onto goal: false, want true")
	}
	if g.Moves() != 1 || g.Pushes() != 1 {
		t.Fatalf("counters: %d %d, want 1 1", g.Moves(), g.Pushes())
	}
}

func TestSolvedPlayerOnGoalCounts(t *testing.T) {
	// '+' is player on goal, '*' box on goal; both must render and count.
	g := mustGame(t, "###", "#*+", "###")
	if !g.Solved() {
		t.Fatal("solved with box and player on goals: false, want true")
	}
	if got := g.Render()[1]; got != "#*+" {
		t.Fatalf("render: %q, want %q", got, "#*+")
	}
}

func TestNewGameErrors(t *testing.T) {
	if _, err := NewGame(nil); err == nil {
		t.Fatal("NewGame(nil): nil error, want error")
	}
	if _, err := NewGame([]string{"##", "#"}); err == nil {
		t.Fatal("NewGame ragged: nil error, want error")
	}
	if _, err := NewGame([]string{"x"}); err == nil {
		t.Fatal("NewGame bad char: nil error, want error")
	}
	if _, err := NewGame([]string{"###", " # "}); err == nil {
		t.Fatal("NewGame no player: nil error, want error")
	}
}

func TestRenderStandardCharacters(t *testing.T) {
	g := mustGame(t, "#####", "#@$.#", "#####")
	// Rendered rows must equal the parsed rows, character for character.
	for i, want := range []string{"#####", "#@$.#"} {
		if got := g.Render()[i]; got != want {
			t.Fatalf("render row %d: %q, want %q", i, got, want)
		}
	}
}
