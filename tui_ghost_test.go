package main

import (
	"strings"
	"testing"
)

// mustGame is a test helper: a fresh game for level, failing the test on error.
func mustGame(t *testing.T, level int) *Game {
	t.Helper()
	g := newBuiltInGame(level)
	if g == nil {
		t.Fatalf("newBuiltInGame(%d): nil", level)
	}
	return g
}

// TestScreenFrameFillsHeight: a short frame is padded with blank rows to the
// screen height, so the play screen erases the list rows below it in place —
// the level screen owns the whole screen (no ghost list numbers or legend
// under the board, still no second \e[2J).
func TestScreenFrameFillsHeight(t *testing.T) {
	play := playFrame(mustGame(t, 1))
	f := screenFrame(play, 40)
	if len(f) != 40 {
		t.Fatalf("screenFrame(playFrame, 40) has %d rows, want 40 (play frame is %d rows)", len(f), len(play))
	}
	for i := len(play); i < 40; i++ {
		if f[i] != "" {
			t.Fatalf("row %d below the play frame = %q, want blank (erases ghost rows)", i, f[i])
		}
	}
	for _, l := range f {
		if strings.Contains(l, "Up/Down W/S") {
			t.Fatalf("play screen still carries the list legend: %q", l)
		}
	}
}

// TestScreenFrameKeepsTallFrame: a frame taller than the screen passes through
// unchanged (no truncation; overflow handling is out of this fix's scope).
func TestScreenFrameKeepsTallFrame(t *testing.T) {
	list := listFrame(1)
	if f := screenFrame(list, 20); len(f) != len(list) {
		t.Fatalf("screenFrame truncated a tall frame to %d rows, want %d", len(f), len(list))
	}
}

// TestPlayScreenNoGhostAfterEnter: in the real event loop, the frame drawn
// after Enter (list → level 1) is full-screen height and carries no list
// legend — the ghost list rows are erased in place, not left under the board.
func TestPlayScreenNoGhostAfterEnter(t *testing.T) {
	frames := runEventLoop(t, 1, []any{"\r", waitFrames(2), "q"})
	if len(frames) < 2 {
		t.Fatalf("got %d frames, want list + play", len(frames))
	}
	play := frames[len(frames)-1]
	if len(play) != 40 {
		t.Fatalf("play frame after Enter has %d rows, want 40 (full screen)", len(play))
	}
	for _, l := range play {
		if strings.Contains(l, "Up/Down W/S") {
			t.Fatalf("level screen after Enter keeps the list legend: %q", l)
		}
	}
}
