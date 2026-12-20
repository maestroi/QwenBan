package main

import (
	"bufio"
	"bytes"
	"strings"
	"testing"

	"qwenban/levels"
	"qwenban/progress"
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

// wikiSrc is a one-level file source for UI tests: the Wiki example.
func wikiSrc() *fileSrc {
	return &fileSrc{path: "/tmp/opencode/t.xsb", levels: [][]string{{"#####", "#@$.#", "#####"}}}
}

func testUIWith(t *testing.T, src source) (*ui, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	u := &ui{src: src, keys: make(chan byte, 16), out: bufio.NewWriter(&buf)}
	if err := u.startLevel(1); err != nil {
		t.Fatalf("startLevel: %v", err)
	}
	return u, &buf
}

// TestHintNamesThePush: h on the Wiki example marks the box and names the
// push (row 2, column 3, right — 1-based).
func TestHintNamesThePush(t *testing.T) {
	u, buf := testUIWith(t, wikiSrc())
	if u.handle(keyHint) {
		t.Fatal("h: want no quit")
	}
	if want := "hint: push the box at row 2, column 3 right"; u.hintMsg != want {
		t.Errorf("hintMsg = %q, want %q", u.hintMsg, want)
	}
	if u.hintAt == nil || u.hintAt.Row != 1 || u.hintAt.Col != 2 || u.hintAt.Dir.String() != "r" {
		t.Errorf("hintAt = %+v", u.hintAt)
	}
	u.draw() // the screen marks the box with H
	u.out.Flush()
	if !strings.Contains(buf.String(), "#@H.#") {
		t.Errorf("board does not mark the hint box:\n%s", buf.String())
	}
}

// TestHintNoSolutionFromStuckPosition: from a position that cannot be solved
// any more, h says so.
func TestHintNoSolutionFromStuckPosition(t *testing.T) {
	src := &fileSrc{path: "dead.xsb", levels: [][]string{{"#####", "#$  #", "#  @#", "#  .#", "#####"}}}
	u, _ := testUIWith(t, src)
	u.handle(keyHint)
	if want := "no solution from here: u undo, r restart"; u.hintMsg != want {
		t.Errorf("hintMsg = %q, want %q", u.hintMsg, want)
	}
	if u.hintAt != nil {
		t.Errorf("hintAt = %+v, want nil", u.hintAt)
	}
}

// TestHintClearedByMove: a move drops the hint; h from the new position
// hints again.
func TestHintClearedByMove(t *testing.T) {
	u, _ := testUIWith(t, wikiSrc())
	u.handle(keyHint)
	u.handle(keyRight) // the push solves the level
	if u.hintMsg != "" || u.hintAt != nil {
		t.Error("hint survived a move")
	}
}

// TestSolvedRecordsBest: solving a level stores its result in the store.
func TestSolvedRecordsBest(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	store, err := progress.Open("t.xsb")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := testUIWith(t, wikiSrc())
	u.store = store
	u.handle(keyRight) // push: solved in 1 move, 1 push
	if !u.board.Solved() {
		t.Fatal("want solved")
	}
	b, ok := store.Best(1)
	if !ok || b.Moves != 1 || b.Pushes != 1 {
		t.Errorf("best = %+v %v, want 1/1", b, ok)
	}
}

// TestFileSrcTitle: the list is titled by the file name, numbered from 1.
func TestFileSrcTitle(t *testing.T) {
	s := wikiSrc()
	if want := "qwenban - t.xsb  levels 1-1"; s.Title() != want {
		t.Errorf("Title = %q, want %q", s.Title(), want)
	}
	if s.Count() != 1 {
		t.Errorf("Count = %d", s.Count())
	}
}
