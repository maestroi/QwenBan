package main

import (
	"strings"
	"testing"
)

// arrowSeqs encodes a lurd move string as concatenated arrow escape sequences
// (U/u → ESC [ A, D/d → ESC [ B, L/l → ESC [ D, R/r → ESC [ C), the form one
// fast stdin read holds when keys arrive batched.
func arrowSeqs(s string) []byte {
	var b []byte
	for _, c := range s {
		switch c {
		case 'U', 'u':
			b = append(b, '\x1b', '[', 'A')
		case 'D', 'd':
			b = append(b, '\x1b', '[', 'B')
		case 'R', 'r':
			b = append(b, '\x1b', '[', 'C')
		case 'L', 'l':
			b = append(b, '\x1b', '[', 'D')
		default:
			panic("not a move letter: " + string(c))
		}
	}
	return b
}

// TestEventLoopDrain pins the event-loop drain fix: one stdin read holding
// several complete key sequences must apply every sequence before the next
// draw, not just the first. Ground truth: level 1's 23-move solution
// UUUUdddrUUUURdrUlULLLdR solves in 23 moves / 15 pushes (headless replay and
// an independent Python trace agree, NOTES.md 2026-12-15). Pre-fix code
// applied only the first sequence per read (1 move, selection moved once).
func TestEventLoopDrain(t *testing.T) {
	// A) List mode: one read holding two Down arrows moves the selection
	// twice (sel 1 → 3) in the frame drawn after the read.
	var frames []string
	keys := make(chan []byte, 1)
	keys <- []byte("\x1b[B\x1b[B")
	close(keys)
	if err := eventLoop(1, nil, keys, make(chan struct{}), 40, func(f []string) {
		frames = append(frames, strings.Join(f, "\n"))
	}); err != nil {
		t.Fatalf("eventLoop (list): %v", err)
	}
	found := false
	for _, f := range frames {
		if strings.Contains(f, ">   3") {
			found = true
		}
	}
	if !found {
		t.Fatalf("two Down arrows in one read did not both apply: frames end %q, want a frame with %q",
			frames[len(frames)-1], ">   3")
	}

	// B) Play mode: one read holding all 23 arrows of the known level-1
	// solution solves the level — every sequence applied, in order.
	g := newBuiltInGame(1)
	keys = make(chan []byte, 1)
	keys <- arrowSeqs("UUUUdddrUUUURdrUlULLLdR")
	close(keys)
	if err := eventLoop(1, g, keys, make(chan struct{}), 40, func([]string) {}); err != nil {
		t.Fatalf("eventLoop (play): %v", err)
	}
	if !g.Solved() || g.Moves != 23 || g.Pushes != 15 {
		t.Fatalf("23 arrows in one read: solved=%v moves=%d pushes=%d, want solved=true moves=23 pushes=15",
			g.Solved(), g.Moves, g.Pushes)
	}
}
