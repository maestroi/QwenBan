package game

import (
	"reflect"
	"testing"
)

const testLevel = "#####\n#@$.#\n#####\n"

func mustParse(t *testing.T, rows ...string) *Game {
	t.Helper()
	g, err := Parse(rows)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return g
}

func TestMoveAndPush(t *testing.T) {
	g := mustParse(t, "#####", "#@$.#", "#####")
	if !g.Move(Right) {
		t.Fatal("push should succeed")
	}
	if got := g.Rows(); !reflect.DeepEqual(got, []string{"#####", "# @*#", "#####"}) {
		t.Fatalf("Rows = %q", got)
	}
	m, p := g.Counts()
	if m != 1 || p != 1 {
		t.Fatalf("counts = %d,%d want 1,1", m, p)
	}
	if !g.Solved() {
		t.Fatal("expected solved")
	}
	// Undo restores the push.
	if !g.Undo() {
		t.Fatal("undo should succeed")
	}
	if got := g.Rows(); !reflect.DeepEqual(got, []string{"#####", "#@$.#", "#####"}) {
		t.Fatalf("after undo Rows = %q", got)
	}
	if m, p := g.Counts(); m != 0 || p != 0 {
		t.Fatalf("after undo counts = %d,%d", m, p)
	}
	if g.Undo() {
		t.Fatal("second undo should fail")
	}
}

func TestBlockedMovesDoNotCount(t *testing.T) {
	g := mustParse(t, "#####", "#@$.#", "#####")
	for _, d := range []Dir{Up, Down, Left} {
		if g.Move(d) {
			t.Fatalf("move %c should be blocked", d)
		}
	}
	if m, p := g.Counts(); m != 0 || p != 0 {
		t.Fatalf("counts = %d,%d want 0,0", m, p)
	}
	// Push into a wall: player at (1,1), box at (2,1), wall at (3,1)
	// in a variant level.
	g2 := mustParse(t, "#####", "#@$##", "#####")
	// Actually box against wall on its right: pushing right is blocked.
	if g2.Move(Right) {
		t.Fatal("push into wall should be blocked")
	}
}

func TestWalkOnGoal(t *testing.T) {
	g := mustParse(t, "######", "#@.$#", "######")
	if !g.Move(Right) {
		t.Fatal("walk onto goal should succeed")
	}
	// Row is 6 wide: player on goal at x=2, box at x=3, wall at x=4.
	if got := g.Rows()[1]; got != "# +$# " {
		t.Fatalf("row = %q want %q", got, "# +$# ")
	}
}

func TestRestart(t *testing.T) {
	g := mustParse(t, "#####", "#@$.#", "#####")
	g.Move(Right)
	g.Restart()
	if m, p := g.Counts(); m != 0 || p != 0 {
		t.Fatalf("counts after restart = %d,%d", m, p)
	}
	if got := g.Rows()[1]; got != "#@$.#" {
		t.Fatalf("row after restart = %q", got)
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse(nil); err == nil {
		t.Fatal("empty level should error")
	}
	if _, err := Parse([]string{"#####", "# $#", "#####"}); err == nil {
		t.Fatal("no player should error")
	}
	if _, err := Parse([]string{"#####", "#@?#", "#####"}); err == nil {
		t.Fatal("bad char should error")
	}
	if _, err := Parse([]string{"#####", "#@#", "#####"}); err == nil {
		t.Fatal("no boxes should error")
	}
}
