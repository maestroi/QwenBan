package main

import (
	"strings"
	"testing"
)

// boardFrom renders test rows into a board.
func boardFrom(t *testing.T, rows []string) *Board {
	t.Helper()
	b, err := NewBoard(rows)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}
	return b
}

// simpleBoard:
//
//	##########
//	#@ $   $ #
//	#  $   . #
//	#      . #
//	#      . #
//	#      . #
//	##########
func simpleBoard(t *testing.T) *Board {
	t.Helper()
	rows := []string{
		"##########",
		"#@ $   $ #",
		"#  $   . #",
		"#      . #",
		"#      . #",
		"#      . #",
		"##########",
		"##########",
		"##########",
		"##########",
	}
	return boardFrom(t, rows)
}

func TestParseDir(t *testing.T) {
	cases := []struct {
		c  byte
		d  Dir
		ok bool
	}{
		{'l', DirLeft, true}, {'L', DirLeft, true},
		{'u', DirUp, true}, {'U', DirUp, true},
		{'r', DirRight, true}, {'R', DirRight, true},
		{'d', DirDown, true}, {'D', DirDown, true},
		{'x', 0, false}, {'1', 0, false}, {' ', 0, false},
	}
	for _, tc := range cases {
		d, ok := parseDir(tc.c)
		if ok != tc.ok || (ok && d != tc.d) {
			t.Errorf("parseDir(%q) = %v, %v; want %v, %v", tc.c, d, ok, tc.d, tc.ok)
		}
	}
}

func TestWalkAndCounters(t *testing.T) {
	b := simpleBoard(t)
	if !b.Move(DirRight) {
		t.Fatal("walk right should succeed")
	}
	if b.Moves() != 1 || b.Pushes() != 0 {
		t.Errorf("after walk: moves=%d pushes=%d; want 1, 0", b.Moves(), b.Pushes())
	}
	if got := b.Draw()[1]; got != "# @$   $ #" {
		t.Errorf("row 1 = %q", got)
	}
}

func TestPush(t *testing.T) {
	b := simpleBoard(t)
	// Player at (1,1), box at (1,3): walk right once, then push right.
	b.Move(DirRight)
	if !b.Move(DirRight) {
		t.Fatal("push right should succeed")
	}
	if b.Moves() != 2 || b.Pushes() != 1 {
		t.Errorf("after push: moves=%d pushes=%d; want 2, 1", b.Moves(), b.Pushes())
	}
	if got := b.Draw()[1]; got != "#  @$  $ #" {
		t.Errorf("row 1 = %q", got)
	}
}

func TestBlockedMovesChangeNothing(t *testing.T) {
	b := simpleBoard(t)
	before := strings.Join(b.Draw(), "\n")
	// Player at (1,1); left is a wall.
	if b.Move(DirLeft) {
		t.Error("move into wall must be blocked")
	}
	if b.Moves() != 0 || b.Pushes() != 0 {
		t.Errorf("blocked move counted: moves=%d pushes=%d", b.Moves(), b.Pushes())
	}
	if after := strings.Join(b.Draw(), "\n"); after != before {
		t.Errorf("blocked move changed the board:\n%s\n%s", before, after)
	}
	if b.Undo() {
		t.Error("undo with empty history must fail")
	}
}

func TestPushBlockedByBoxAndWall(t *testing.T) {
	rows := []string{
		"##########",
		"#@$$     #", // push right into another box: blocked
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
	}
	b := boardFrom(t, rows)
	if b.Move(DirRight) {
		t.Error("push into a box must be blocked")
	}
	if b.Moves() != 0 {
		t.Errorf("blocked push counted as move")
	}
	rows2 := []string{
		"##########",
		"#@ $######", // box against the right wall: push blocked
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
	}
	b2 := boardFrom(t, rows2)
	b2.Move(DirRight)
	if b2.Move(DirRight) {
		t.Error("push into a wall must be blocked")
	}
}

func TestUndoPush(t *testing.T) {
	b := simpleBoard(t)
	b.Move(DirRight) // walk
	b.Move(DirRight) // push box (1,3) -> (1,4)
	if !b.Undo() {
		t.Fatal("undo failed")
	}
	if b.Moves() != 1 || b.Pushes() != 0 {
		t.Errorf("after undo: moves=%d pushes=%d; want 1, 0", b.Moves(), b.Pushes())
	}
	if got := b.Draw()[1]; got != "# @$   $ #" {
		t.Errorf("after undo row 1 = %q", got)
	}
	b.Move(DirRight) // push again
	if !b.Undo() || !b.Undo() {
		t.Fatal("undo history broken")
	}
	if b.Moves() != 0 || b.Pushes() != 0 {
		t.Errorf("counters not unwound: %d %d", b.Moves(), b.Pushes())
	}
}

func TestReset(t *testing.T) {
	b := simpleBoard(t)
	b.Move(DirRight)
	b.Move(DirRight)
	b.Reset()
	if b.Moves() != 0 || b.Pushes() != 0 {
		t.Errorf("reset counters: %d %d", b.Moves(), b.Pushes())
	}
	if got := b.Draw()[1]; got != "#@ $   $ #" {
		t.Errorf("reset board row 1 = %q", got)
	}
	if b.Undo() {
		t.Error("undo after reset must fail")
	}
}

func TestSolved(t *testing.T) {
	rows := []string{
		"##########",
		"#@ $   . #",
		"#      . #",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
	}
	b := boardFrom(t, rows)
	if b.Solved() {
		t.Error("board with a box off goal must not be solved")
	}
	// Push 4 times: box (1,3) -> (1,7), the goal.
	for i := 0; i < 5; i++ {
		b.Move(DirRight)
	}
	if !b.Solved() {
		t.Errorf("box should be on the goal: %s", b.Draw()[1])
	}
}

func TestDrawChars(t *testing.T) {
	rows := []string{
		"##########",
		"#@+*$ .  #",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
		"##########",
	}
	if _, err := NewBoard(rows); err == nil {
		t.Error("two players must be rejected")
	}
	rows[1] = "#@ *$.   #"
	b := boardFrom(t, rows)
	if got := b.Draw()[1]; got != "#@ *$.   #" {
		t.Errorf("draw = %q", got)
	}
}

func TestNewBoardRejectsBadRows(t *testing.T) {
	if _, err := NewBoard([]string{"##", "##"}); err == nil {
		t.Error("wrong row count must be rejected")
	}
	rows := make([]string, 10)
	for i := range rows {
		rows[i] = "##########"
	}
	if _, err := NewBoard(rows); err == nil {
		t.Error("board without player must be rejected")
	}
	rows[0] = "##########x"
	if _, err := NewBoard(rows); err == nil {
		t.Error("invalid character must be rejected")
	}
}
