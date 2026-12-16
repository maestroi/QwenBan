package game

import (
	"strings"
	"testing"
)

func newTest(t *testing.T, rows ...string) *Game {
	t.Helper()
	g, err := New(rows)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return g
}

func TestMoveAndPush(t *testing.T) {
	g := newTest(t,
		"#####",
		"#@$.#",
		"#####",
	)
	if !g.Move(Right) {
		t.Fatal("move right should work")
	}
	if g.Moves() != 1 || g.Pushes() != 1 {
		t.Fatalf("moves=%d pushes=%d, want 1/1", g.Moves(), g.Pushes())
	}
	want := "#####\n# @*#\n#####"
	if got := strings.Join(g.Rows(), "\n"); got != want {
		t.Fatalf("board:\n%s\nwant:\n%s", got, want)
	}
}

func TestBlockedMovesCountNothing(t *testing.T) {
	g := newTest(t,
		"####",
		"#$@#",
		"####",
	)
	if g.Move(Right) {
		t.Fatal("move into wall should be blocked")
	}
	if g.Move(Left) {
		t.Fatal("push into wall should be blocked")
	}
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Fatalf("blocked moves counted: %d/%d", g.Moves(), g.Pushes())
	}
	// push into another box is blocked too
	g2 := newTest(t,
		"#######",
		"#@$$..#",
		"#######",
	)
	if g2.Move(Right) {
		t.Fatal("push into box should be blocked")
	}
	if g2.Moves() != 0 {
		t.Fatalf("blocked push counted a move")
	}
}

func TestUndoRestoresPush(t *testing.T) {
	g := newTest(t,
		"#######",
		"#@$. .#",
		"#######",
	)
	g.Move(Right) // pushes box onto goal
	if !g.Solved() {
		t.Fatal("box should be on the goal")
	}
	g.Undo()
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Fatalf("after undo: moves=%d pushes=%d, want 0/0", g.Moves(), g.Pushes())
	}
	if g.Solved() {
		t.Fatal("after undo the box is off the goal")
	}
	want := "#######\n#@$. .#\n#######"
	if got := strings.Join(g.Rows(), "\n"); got != want {
		t.Fatalf("board:\n%s\nwant:\n%s", got, want)
	}
	g.Undo() // nothing to undo
	if g.Moves() != 0 {
		t.Fatal("extra undo changed counters")
	}
}

func TestRestart(t *testing.T) {
	g := newTest(t,
		"#####",
		"#@$.#",
		"#####",
	)
	g.Move(Right)
	g.Restart()
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Fatalf("after restart: %d/%d", g.Moves(), g.Pushes())
	}
	want := "#####\n#@$.#\n#####"
	if got := strings.Join(g.Rows(), "\n"); got != want {
		t.Fatalf("board:\n%s\nwant:\n%s", got, want)
	}
	g.Undo()
	if g.Moves() != 0 {
		t.Fatal("undo after restart should do nothing")
	}
}

func TestPlayerOnGoalChars(t *testing.T) {
	g := newTest(t,
		"#######",
		"#.+. $#",
		"#######",
	)
	row := func() string { return string(g.Rows()[1]) }
	if got := row(); got != string([]byte{'#', '.', '+', '.', ' ', '$', '#'}) {
		t.Fatalf("initial row = %q", got)
	}
	g.Move(Left) // onto a goal cell: shows +
	if got := row(); got != string([]byte{'#', '+', '.', '.', ' ', '$', '#'}) {
		t.Fatalf("after Left = %q", got)
	}
	g.Move(Right) // back to the middle goal: shows +
	if got := row(); got != string([]byte{'#', '.', '+', '.', ' ', '$', '#'}) {
		t.Fatalf("standing on a goal shows +: %q", got)
	}
	g.Move(Right) // onto the other goal
	if got := row(); got != string([]byte{'#', '.', '.', '+', ' ', '$', '#'}) {
		t.Fatalf("after Right = %q", got)
	}
}

func TestNewRejectsBadBoards(t *testing.T) {
	for _, rows := range [][]string{
		{},
		{"#", "#x"},
		{"##", "#"},
		{"###", "# #"},
		{"   ", "   "},
		{"@ #"},
	} {
		if _, err := New(rows); err == nil {
			t.Fatalf("New(%v): want error", rows)
		}
	}
}
