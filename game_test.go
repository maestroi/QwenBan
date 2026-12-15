package main

import (
	"strings"
	"testing"
)

func rowsOf(t *testing.T, s string) []string {
	t.Helper()
	return strings.Split(s, "\n")
}

func equalRows(t *testing.T, got, want []string, what string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d rows, want %d", what, len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s row %d:\ngot:  %q\nwant: %q", what, i+1, got[i], want[i])
		}
	}
}

func TestMoveUpPushesBox(t *testing.T) {
	g := newBuiltInGame(1)
	if g == nil {
		t.Fatal("newBuiltInGame(1): nil")
	}
	if !g.Move(DirUp) {
		t.Fatal("Move(Up) from puzzle 0 start: want true (box above @, free floor beyond)")
	}
	// Expected board derived from the pinned puzzle 0 rows by hand:
	// the $ at row 8 col 6 moves to row 7 col 6 (floor), @ takes its place.
	want := rowsOf(t,
		"##########\n"+
			"###    . #\n"+
			"## .   $.#\n"+
			"##    .$ #\n"+
			"#####    #\n"+
			"####   ###\n"+
			"#####$$###\n"+
			"#####@ ###\n"+
			"##### ####\n"+
			"##########")
	equalRows(t, g.Rows(), want, "after Move(Up)")
	if g.Moves != 1 || g.Pushes != 1 {
		t.Errorf("after Move(Up): Moves=%d Pushes=%d, want 1/1", g.Moves, g.Pushes)
	}
	if g.Solved() {
		t.Error("after one push: Solved()=true, want false")
	}
}

func TestMoveIntoWallBlocked(t *testing.T) {
	g := newBuiltInGame(1)
	if g == nil {
		t.Fatal("newBuiltInGame(1): nil")
	}
	before := g.Rows()
	// @ starts at row 8 col 6; row 8 is "#####$ ###" so Left is a wall.
	if g.Move(DirLeft) {
		t.Error("Move(Left) into wall: want false (blocked)")
	}
	equalRows(t, g.Rows(), before, "after blocked Move(Left)")
	if g.Moves != 0 || g.Pushes != 0 {
		t.Errorf("after blocked move: Moves=%d Pushes=%d, want 0/0", g.Moves, g.Pushes)
	}
}

func TestUndoRestoresBoardAndCounters(t *testing.T) {
	g := newBuiltInGame(1)
	if g == nil {
		t.Fatal("newBuiltInGame(1): nil")
	}
	start := g.Rows()
	if !g.Move(DirUp) {
		t.Fatal("Move(Up): want true")
	}
	g.Undo()
	equalRows(t, g.Rows(), start, "after Undo")
	if g.Moves != 0 || g.Pushes != 0 {
		t.Errorf("after Undo: Moves=%d Pushes=%d, want 0/0", g.Moves, g.Pushes)
	}
	// Undo with an empty stack must not panic or change anything.
	g.Undo()
	equalRows(t, g.Rows(), start, "after extra Undo")
}

func TestRestartResetsLevel(t *testing.T) {
	g := newBuiltInGame(1)
	if g == nil {
		t.Fatal("newBuiltInGame(1): nil")
	}
	start := g.Rows()
	if !g.Move(DirUp) {
		t.Fatal("Move(Up): want true")
	}
	g.Restart()
	equalRows(t, g.Rows(), start, "after Restart")
	if g.Moves != 0 || g.Pushes != 0 {
		t.Errorf("after Restart: Moves=%d Pushes=%d, want 0/0", g.Moves, g.Pushes)
	}
}

func TestNewGameRejectsBadText(t *testing.T) {
	for name, bad := range map[string]string{
		"empty":       "",
		"no player":   "#.\n##",
		"bad cell":    "#@\n#x",
		"ragged rows": "#@#\n##",
	} {
		if _, err := NewGame(bad); err == nil {
			t.Errorf("NewGame(%s): want error, got nil", name)
		}
	}
}
