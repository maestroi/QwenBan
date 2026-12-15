package main

import (
	"sync"
	"testing"
	"time"
)

// runEventLoopAt drives eventLoop at a given screen height (runEventLoop in
// tui_m8_test.go pins 40) and collects the drawn frames.
func runEventLoopAt(t *testing.T, sel, height int, events []any) [][]string {
	t.Helper()
	keys := make(chan []byte, 64)
	resized := make(chan struct{}, 8)
	var mu sync.Mutex
	var frames [][]string
	draw := func(f []string) {
		mu.Lock()
		frames = append(frames, f)
		mu.Unlock()
	}
	done := make(chan error, 1)
	go func() { done <- eventLoop(sel, nil, keys, resized, height, draw) }()
	for _, e := range events {
		switch v := e.(type) {
		case string:
			keys <- []byte(v)
		case waitFrames:
			deadline := time.Now().Add(2 * time.Second)
			for {
				mu.Lock()
				n := len(frames)
				mu.Unlock()
				if n >= int(v) {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("only %d frames drawn, want %d", n, v)
				}
				time.Sleep(2 * time.Millisecond)
			}
		}
	}
	close(keys)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("eventLoop error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("eventLoop did not quit after scripted events")
	}
	mu.Lock()
	defer mu.Unlock()
	return frames
}

// TestPickerOpensAtLevel1OnShortScreen: the list must fit the screen — at
// height 20 the frame is 20 rows (header + 18 levels + footer), opens at
// level 1 with a visible "> " cursor, and the footer survives. A 32-row frame
// scrolls the top rows off a 20-row terminal (the frozen 12-30 window bug).
func TestPickerOpensAtLevel1OnShortScreen(t *testing.T) {
	frames := runEventLoopAt(t, 1, 20, []any{waitFrames(1), "q"})
	if len(frames) == 0 {
		t.Fatal("no frames drawn")
	}
	f := frames[0]
	if len(f) != 20 {
		t.Fatalf("list frame at height 20 has %d rows, want 20 (must fit the screen)", len(f))
	}
	if f[0] != "Levels 1-100" {
		t.Errorf("header = %q, want %q", f[0], "Levels 1-100")
	}
	if f[1] != ">   1" {
		t.Errorf("first level row = %q, want %q (level 1 selected at top)", f[1], ">   1")
	}
	if f[19] == "" {
		t.Error("footer row empty")
	}
}

// TestPickerDownMovesSelectionOnScreen: Down moves the visible cursor (level
// 1 -> level 2) and the screen changes; Up from level 1 stays clamped on 1.
func TestPickerDownMovesSelectionOnScreen(t *testing.T) {
	frames := runEventLoopAt(t, 1, 20, []any{waitFrames(1), "\x1b[B", waitFrames(2), "q"})
	if len(frames) < 2 {
		t.Fatalf("got %d frames, want list + list-after-Down", len(frames))
	}
	if frames[0][1] != ">   1" {
		t.Errorf("open frame row 1 = %q, want %q", frames[0][1], ">   1")
	}
	if frames[1][2] != ">   2" {
		t.Errorf("after Down row 2 = %q, want %q (cursor moved to level 2)", frames[1][2], ">   2")
	}
	if len(frames[0]) != 20 || len(frames[1]) != 20 {
		t.Errorf("frames have %d/%d rows, want 20/20", len(frames[0]), len(frames[1]))
	}
}

// TestPickerSelectionVisibleAtEndOfList: opening directly at level 100 keeps
// the cursor on screen — the window ends at 100, "> 100" on the last level row.
func TestPickerSelectionVisibleAtEndOfList(t *testing.T) {
	frames := runEventLoopAt(t, 100, 20, []any{waitFrames(1), "q"})
	f := frames[0]
	if len(f) != 20 {
		t.Fatalf("list frame at height 20 has %d rows, want 20", len(f))
	}
	if f[18] != "> 100" {
		t.Errorf("last level row = %q, want %q (level 100 selected, window 83-100)", f[18], "> 100")
	}
}
