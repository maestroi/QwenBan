package main

import (
	"reflect"
	"testing"
)

func mustParse(t *testing.T, rows ...string) Board {
	t.Helper()
	b, err := Parse(rows)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return b
}

func TestParseAndRender(t *testing.T) {
	b := mustParse(t, "#####",
		"#@$.#",
		"#####")
	want := []string{"#####", "#@$.#", "#####"}
	if got := b.Render(); !reflect.DeepEqual(got, want) {
		t.Errorf("Render = %q, want %q", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse(nil); err == nil {
		t.Error("empty board: want error")
	}
	if _, err := Parse([]string{"##", "#"}); err == nil {
		t.Error("ragged rows: want error")
	}
	if _, err := Parse([]string{"###", "# #", "###"}); err == nil {
		t.Error("no player: want error")
	}
	if _, err := Parse([]string{"###", "@ @", "###"}); err == nil {
		t.Error("two players: want error")
	}
	if _, err := Parse([]string{"###", "#x#", "###"}); err == nil {
		t.Error("unknown char: want error")
	}
}

func TestMovePushBlocked(t *testing.T) {
	//  w u n a l l s
	//  # @ $ . #
	//  #####
	b := mustParse(t, "#####", "#@$.#", "#####")
	g := NewGame(b)
	if !g.Move(1, 0) { // push the box onto the goal
		t.Fatal("push: blocked")
	}
	if g.moves != 1 || g.pushes != 1 {
		t.Errorf("after push: moves=%d pushes=%d, want 1/1", g.moves, g.pushes)
	}
	if !g.Solved() {
		t.Error("box on goal should be solved")
	}
	// player now at (2,1), box at (3,1) on goal; moving right is blocked by the wall
	if g.Move(1, 0) {
		t.Error("move into wall: not blocked")
	}
	if g.moves != 1 || g.pushes != 1 {
		t.Errorf("blocked move counted: moves=%d pushes=%d", g.moves, g.pushes)
	}
}

func TestPushIntoBoxBlocked(t *testing.T) {
	b := mustParse(t, "######", "#@$$.#", "######")
	g := NewGame(b)
	if g.Move(1, 0) { // two boxes in a row: second blocks
		t.Error("push into box: not blocked")
	}
	if g.moves != 0 || g.pushes != 0 {
		t.Errorf("blocked push counted: moves=%d pushes=%d", g.moves, g.pushes)
	}
}

func TestUndoWithBox(t *testing.T) {
	b := mustParse(t, "#####", "#@$.#", "#####")
	g := NewGame(b)
	g.Move(1, 0) // push
	g.Undo()
	want := []string{"#####", "#@$.#", "#####"}
	if got := g.Board().Render(); !reflect.DeepEqual(got, want) {
		t.Errorf("after undo: %q, want %q", got, want)
	}
	if g.moves != 0 || g.pushes != 0 {
		t.Errorf("after undo: moves=%d pushes=%d, want 0/0", g.moves, g.pushes)
	}
	g.Undo() // undo with empty history: no panic, nothing changes
	if g.moves != 0 {
		t.Errorf("undo past start: moves=%d", g.moves)
	}
}

func TestRestart(t *testing.T) {
	b := mustParse(t, "#####", "#@$.#", "#####")
	g := NewGame(b)
	g.Move(1, 0)
	g.Restart()
	want := []string{"#####", "#@$.#", "#####"}
	if got := g.Board().Render(); !reflect.DeepEqual(got, want) {
		t.Errorf("after restart: %q, want %q", got, want)
	}
	if g.moves != 0 || g.pushes != 0 || g.CanUndo() {
		t.Errorf("after restart: moves=%d pushes=%d canUndo=%v", g.moves, g.pushes, g.CanUndo())
	}
}

func TestPlayerOnGoalChars(t *testing.T) {
	b := mustParse(t, "#####", "# + #", "#####") // player on a goal
	g := NewGame(b)
	if got := g.Board().Render()[1]; got != "# + #" {
		t.Errorf("on goal: %q", got)
	}
	g.Move(-1, 0) // step off the goal onto floor (the goal stays visible)
	if got := g.Board().Render()[1]; got != "#@. #" {
		t.Errorf("off goal: %q", got)
	}
	g.Move(1, 0)
	if got := g.Board().Render()[1]; got != "# + #" {
		t.Errorf("back on goal: %q", got)
	}
}
