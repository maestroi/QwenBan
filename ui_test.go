package main

import (
	"testing"

	"qwenban/levels"
	"qwenban/sokoban"
)

func testUI(t *testing.T, level int) *ui {
	t.Helper()
	u := &ui{keys: make(chan byte, 16)}
	if err := u.startLevel(level); err != nil {
		t.Fatalf("startLevel(%d): %v", level, err)
	}
	return u
}

// TestAfterLastLevelGoesToList: solving level 100 and pressing Enter returns
// to the list (GOAL: "after level 100, back to the list").
func TestAfterLastLevelGoesToList(t *testing.T) {
	u := testUI(t, levels.Count()) // level 100
	// swap in a solved board: the chain only reads board.Solved().
	sb, err := sokoban.New([]string{"@."})
	if err != nil {
		t.Fatal(err)
	}
	if !sb.Solved() {
		t.Fatal("test board should be solved")
	}
	u.board = sb
	if u.handle(keyEnter) {
		t.Fatal("Enter on solved last level: want no quit")
	}
	if u.level != 0 {
		t.Errorf("level = %d, want 0 (back to the list)", u.level)
	}
}

// TestUndoRestartAfterSolved: u and r keep working after the level is solved.
func TestUndoRestartAfterSolved(t *testing.T) {
	u := testUI(t, 1)
	if u.board.Solved() {
		t.Fatal("level 1 starts unsolved")
	}
	if !u.board.Move(sokoban.Up) {
		t.Fatal("first move: want true")
	}
	u.board.Restart()
	if u.board.Moves() != 0 {
		t.Fatalf("restart: moves = %d", u.board.Moves())
	}
	// solve via the recorded headless path, then undo and restart through handle
	rows, _ := levels.Level(1)
	b, _ := sokoban.New(rows)
	ms, _ := sokoban.ParseMoves(level1Solution)
	for _, m := range ms {
		b.Move(m)
	}
	u.board = b
	if !u.board.Solved() {
		t.Fatal("replayed board should be solved")
	}
	if u.handle(keyUndo) {
		t.Fatal("undo: want no quit")
	}
	if u.board.Solved() || u.board.Moves() != 22 {
		t.Errorf("after undo: solved=%v moves=%d, want unsolved 22", u.board.Solved(), u.board.Moves())
	}
	if u.handle(keyRestart) {
		t.Fatal("restart: want no quit")
	}
	if u.board.Moves() != 0 || u.board.Pushes() != 0 || u.board.Solved() {
		t.Errorf("after restart: moves=%d pushes=%d solved=%v, want 0/0/false",
			u.board.Moves(), u.board.Pushes(), u.board.Solved())
	}
}

// TestListNavigation: selection moves within 1..100 and Enter starts it.
func TestListNavigation(t *testing.T) {
	u := &ui{keys: make(chan byte, 16)}
	for i := 0; i < 200; i++ {
		u.handle(keyDown) // clamp at the end
	}
	if u.sel != levels.Count()-1 {
		t.Errorf("sel = %d, want %d", u.sel, levels.Count()-1)
	}
	for i := 0; i < 200; i++ {
		u.handle(keyUp)
	}
	if u.sel != 0 {
		t.Errorf("sel = %d, want 0", u.sel)
	}
	u.handle(keyEnter) // starts level 1
	if u.level != 1 {
		t.Errorf("level = %d, want 1", u.level)
	}
	if !u.handle(keyQuit) {
		t.Error("q: want quit")
	}
}
