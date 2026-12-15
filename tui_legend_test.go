package main

import "testing"

// containsLine reports whether want is one of frame's lines.
func containsLine(frame []string, want string) bool {
	for _, l := range frame {
		if l == want {
			return true
		}
	}
	return false
}

// Expectation from the spec, not this program's output: GOAL.md requires the
// play screen to show the status line "and the keys:
// `arrows/WASD move  u undo  r restart  Esc list  q quit`" — the legend the
// list screen already carries as its footer must appear on the play screen.
func TestPlayFrameKeyLegend(t *testing.T) {
	g := newBuiltInGame(1)
	if g == nil {
		t.Fatal("newBuiltInGame(1): nil")
	}
	f := playFrame(g)
	want := "arrows/WASD move  u undo  r restart  Esc list  q quit"
	found := false
	for _, l := range f {
		if l == want {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("playFrame lacks GOAL's key legend %q; frame: %q", want, f)
	}
	// The status line must survive alongside the legend.
	wantStatus := "Level 1/100  moves 0  pushes 0"
	ok := false
	for _, l := range f {
		if l == wantStatus {
			ok = true
		}
	}
	if !ok {
		t.Errorf("playFrame lost the status line %q; frame: %q", wantStatus, f)
	}
}
