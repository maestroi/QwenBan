package main

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// TestM8StartGameDirect: --level N must open level N immediately (M8):
// startGame(0) = list mode (nil game), startGame(42) = fresh level-42 game.
func TestM8StartGameDirect(t *testing.T) {
	g, err := startGame(0)
	if err != nil || g != nil {
		t.Fatalf("startGame(0) = (%v, %v), want (nil, nil)", g, err)
	}
	g, err = startGame(42)
	if err != nil {
		t.Fatalf("startGame(42) error: %v", err)
	}
	if g == nil {
		t.Fatal("startGame(42): got nil game (list mode), want direct level-42 start")
	}
	if g.Level != 42 || g.Moves != 0 || g.Pushes != 0 {
		t.Fatalf("startGame(42) = level %d moves %d pushes %d, want 42/0/0", g.Level, g.Moves, g.Pushes)
	}
	if _, err := startGame(101); err == nil {
		t.Fatal("startGame(101): want error, got nil")
	}
	if _, err := startGame(-1); err == nil {
		t.Fatal("startGame(-1): want error, got nil")
	}
}

// waitFrames(n) tells runEventLoop to wait until n frames have been drawn
// before sending the next event (select between a ready resize and a ready key
// is random, so tests must synchronize on the draw).
type waitFrames int

// runEventLoop feeds events to eventLoop and collects drawn frames.
func runEventLoop(t *testing.T, sel int, events []any) [][]string {
	t.Helper()
	keys := make(chan []byte, 8)
	resized := make(chan struct{}, 8)
	var mu sync.Mutex
	var frames [][]string
	draw := func(f []string) {
		mu.Lock()
		frames = append(frames, f)
		mu.Unlock()
	}
	done := make(chan error, 1)
	go func() { done <- eventLoop(sel, nil, keys, resized, 40, draw) }()
	for _, e := range events {
		switch v := e.(type) {
		case string:
			keys <- []byte(v)
		case struct{}:
			resized <- v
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
	close(keys) // EOF after the scripted events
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

// TestM8EventLoopRedrawsOnResize: a resize event redraws the board in place
// without any key (M8). Sequence: Enter (open level 1), resize, resize, q.
// Frames: list, play, play (resize redraw), play (resize redraw).
func TestM8EventLoopRedrawsOnResize(t *testing.T) {
	frames := runEventLoop(t, 1, []any{"\r", waitFrames(2), struct{}{}, waitFrames(3), struct{}{}, waitFrames(4), "q"})
	if len(frames) != 4 {
		t.Fatalf("got %d frames, want 4 (list + play + 2 resize redraws): %v", len(frames), frames)
	}
	if frames[0][0] != "Levels 1-100" {
		t.Fatalf("first frame = %q, want list header", frames[0][0])
	}
	// Board top row and status from the pinned puzzle 0 reference (GOAL format).
	want := []string{"##########", "Level 1/100  moves 0  pushes 0"}
	for i, f := range frames[1:] {
		hasTop, hasStatus := false, false
		for _, l := range f {
			if l == want[0] {
				hasTop = true
			}
			if l == want[1] {
				hasStatus = true
			}
		}
		if !hasTop || !hasStatus {
			t.Fatalf("frame %d after event: missing board top row or status: %v", i+1, f)
		}
	}
}

// TestM8EventLoopResizeInList: resize redraws the list screen too, no key needed.
func TestM8EventLoopResizeInList(t *testing.T) {
	frames := runEventLoop(t, 1, []any{struct{}{}, waitFrames(2), "q"})
	if len(frames) != 2 {
		t.Fatalf("got %d frames, want 2 (list + resize redraw): %v", len(frames), frames)
	}
	if frames[1][0] != "Levels 1-100" {
		t.Fatalf("resize redraw frame = %q, want list header", frames[1][0])
	}
}

// TestM8PumpKeys: pumpKeys forwards reads as separate events and closes the
// channel on EOF.
func TestM8PumpKeys(t *testing.T) {
	out := make(chan []byte, 4)
	done := make(chan struct{})
	go func() { pumpKeys(strings.NewReader("ab"), out); close(done) }()
	select {
	case b := <-out:
		if string(b) != "ab" {
			t.Fatalf("event = %q, want \"ab\"", b)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("pumpKeys sent no event")
	}
	<-done
	if _, open := <-out; open {
		t.Fatal("pumpKeys did not close the channel on EOF")
	}
}
