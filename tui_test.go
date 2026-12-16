package main

import (
	"bytes"
	"strings"
	"testing"

	"qwenban/internal/game"
)

// The GOAL convention: the screen is redrawn in place. A full-screen clear
// (\e[2J) may appear at most once, on entry; every redraw after that moves
// the cursor home and overwrites, never clearing the whole screen again.
func TestRedrawInPlace(t *testing.T) {
	u := &ui{sel: 1}
	u.startLevel(1)

	var first, second bytes.Buffer
	u.draw(&first, 100, 40)
	if moved, _ := u.board.Move(game.Up); !moved {
		t.Fatal("level 1: Up should move the player")
	}
	u.draw(&second, 100, 40)

	if n := strings.Count(first.String(), "\x1b[2J"); n > 1 {
		t.Errorf("entry frame has %d full-screen clears, want at most 1", n)
	}
	if n := strings.Count(second.String(), "\x1b[2J"); n != 0 {
		t.Errorf("frame after a move has %d full-screen clears, want 0 (redraw in place)", n)
	}
	if !strings.HasPrefix(second.String(), "\x1b[H") {
		t.Error("frame after a move does not start with a cursor-home; not drawn in place")
	}
	if !strings.Contains(second.String(), "moves 1") {
		t.Error("frame after a move does not show the new counters")
	}
}
