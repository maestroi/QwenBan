package sokoban

import (
	"strings"
	"testing"
)

// small 7x5 level: one box, one goal, player below the box.
var small = []string{
	"#######",
	"#     #",
	"# @$ .#",
	"#     #",
	"#######",
}

func mustNew(t *testing.T, rows []string) *Board {
	t.Helper()
	b, err := New(rows)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return b
}

func TestNewAndRows(t *testing.T) {
	b := mustNew(t, small)
	got := strings.Join(b.Rows(), "\n")
	want := strings.Join(small, "\n")
	if got != want {
		t.Errorf("Rows mismatch:\n%s\nwant\n%s", got, want)
	}
	if b.Moves() != 0 || b.Pushes() != 0 {
		t.Errorf("fresh counters = %d/%d, want 0/0", b.Moves(), b.Pushes())
	}
}

func TestNewErrors(t *testing.T) {
	if _, err := New(nil); err == nil {
		t.Error("empty level: want error")
	}
	if _, err := New([]string{"##", "#"}); err == nil {
		t.Error("ragged: want error")
	}
	if _, err := New([]string{"#x#"}); err == nil {
		t.Error("bad char: want error")
	}
	if _, err := New([]string{"###"}); err == nil {
		t.Error("no player: want error")
	}
	if _, err := New([]string{"@@#"}); err == nil {
		t.Error("two players: want error")
	}
}

func TestMoveCountsAndBlocks(t *testing.T) {
	// small row 2 is "# @$ .#": player col2, box col3, goal col5.
	b := mustNew(t, small)
	if !b.Move(Right) { // push box col3 -> col4
		t.Fatal("Right push: want true")
	}
	if !b.Move(Right) { // push box col4 -> col5 (goal)
		t.Fatal("Right push2: want true")
	}
	if b.Moves() != 2 || b.Pushes() != 2 {
		t.Errorf("counters = %d moves %d pushes, want 2/2", b.Moves(), b.Pushes())
	}
	// pushing the box on the goal into the wall is blocked, counts no move
	if b.Move(Right) {
		t.Error("push box into wall: want false")
	}
	if b.Moves() != 2 || b.Pushes() != 2 {
		t.Errorf("counters after blocked = %d/%d, want 2/2", b.Moves(), b.Pushes())
	}
	// a plain walk counts: restart, walk left into floor
	b.Restart()
	if !b.Move(Left) {
		t.Fatal("walk left: want true")
	}
	if b.Moves() != 1 || b.Pushes() != 0 {
		t.Errorf("counters after walk = %d/%d, want 1/0", b.Moves(), b.Pushes())
	}
}

func TestPushBlockedByBoxAndWall(t *testing.T) {
	rows := []string{
		"######",
		"#@$  #",
		"#  $ #",
		"######",
	}
	b := mustNew(t, rows)
	if !b.Move(Right) { // push first box right to col3
		t.Fatal("push: want true")
	}
	// player col2, box col3; push again: box to col4 (floor) ok
	if !b.Move(Right) {
		t.Fatal("push2: want true")
	}
	// player col3, box col4, beyond col5 is wall -> blocked
	if b.Move(Right) {
		t.Error("push into wall: want false")
	}
	// box against box: build a row with two adjacent boxes
	rows2 := []string{
		"#######",
		"#@$ $ #",
		"#######",
	}
	b2 := mustNew(t, rows2)
	if !b2.Move(Right) { // box col2 -> col3 (floor)
		t.Fatal("push: want true")
	}
	// player col2, box col3, other box at col4: push into box -> blocked
	if b2.Move(Right) {
		t.Error("push into box: want false")
	}
	if b2.Moves() != 1 || b2.Pushes() != 1 {
		t.Errorf("counters = %d/%d, want 1/1", b2.Moves(), b2.Pushes())
	}
}

func TestUndo(t *testing.T) {
	b := mustNew(t, small)
	before := strings.Join(b.Rows(), "\n")
	if !b.Move(Right) {
		t.Fatal("move: want true")
	}
	if !b.Move(Right) {
		t.Fatal("move: want true")
	}
	if !b.Undo() {
		t.Fatal("undo: want true")
	}
	if !b.Undo() {
		t.Fatal("undo2: want true")
	}
	after := strings.Join(b.Rows(), "\n")
	if after != before {
		t.Errorf("after undo:\n%s\nwant\n%s", after, before)
	}
	if b.Moves() != 0 || b.Pushes() != 0 {
		t.Errorf("counters after undo = %d/%d, want 0/0", b.Moves(), b.Pushes())
	}
	if b.Undo() {
		t.Error("undo with empty history: want false")
	}
}

func TestRestart(t *testing.T) {
	b := mustNew(t, small)
	b.Move(Right)
	b.Move(Right)
	b.Restart()
	if b.Moves() != 0 || b.Pushes() != 0 {
		t.Errorf("counters after restart = %d/%d, want 0/0", b.Moves(), b.Pushes())
	}
	got := strings.Join(b.Rows(), "\n")
	want := strings.Join(small, "\n")
	if got != want {
		t.Errorf("after restart:\n%s\nwant\n%s", got, want)
	}
	if !b.Move(Right) {
		t.Error("move after restart: want true")
	}
}

func TestSolved(t *testing.T) {
	b := mustNew(t, small)
	if b.Solved() {
		t.Error("start: want not solved")
	}
	if !b.Move(Right) { // push box col3 -> col4
		t.Fatal("push: want true")
	}
	if !b.Move(Right) { // push box col4 -> col5 (the goal)
		t.Fatal("push2: want true")
	}
	if !b.Solved() {
		t.Error("box on goal: want solved")
	}
	if !b.Undo() {
		t.Fatal("undo: want true")
	}
	if b.Solved() {
		t.Error("after undo: want not solved")
	}
}

func TestStandardChars(t *testing.T) {
	// '+' player on goal, '*' box on goal render back correctly.
	rows := []string{"+*$"}
	b := mustNew(t, rows)
	got := strings.Join(b.Rows(), "")
	if got != "+*$" {
		t.Errorf("Rows = %q, want %q", got, "+*$")
	}
}

func TestParseMoves(t *testing.T) {
	ms, err := ParseMoves("luLR")
	if err != nil {
		t.Fatalf("ParseMoves: %v", err)
	}
	want := []Move{Left, Up, Left, Right}
	for i, m := range ms {
		if m != want[i] {
			t.Errorf("move %d = %v, want %v", i, m, want[i])
		}
	}
	if _, err := ParseMoves("lx"); err == nil {
		t.Error("invalid letter: want error")
	}
	if _, err := ParseMoves(""); err != nil {
		t.Errorf("empty: want no error, got %v", err)
	}
}
