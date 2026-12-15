package main

import "testing"

// Expected values come from the spec, not from this program's output:
//   - status format "Level N/100  moves M  pushes P": GOAL.md / PLAN M5;
//   - board rows of level 1: puzzle 0 of the pinned Boxoban 000.txt at 78011d8
//     (CHECKS.md boxoban-000-ref: ########## / ###    . # / #####@####).

func TestListFrameSelection(t *testing.T) {
	f := listFrame(1)
	if len(f) != 32 {
		t.Fatalf("listFrame(1): %d lines, want 32 (header + 30 levels + footer)", len(f))
	}
	if f[0] != "Levels 1-100" {
		t.Errorf("header = %q, want %q", f[0], "Levels 1-100")
	}
	if f[1] != ">   1" {
		t.Errorf("level 1 row = %q, want %q (selected at top of window)", f[1], ">   1")
	}
	if f[2] != "    2" {
		t.Errorf("level 2 row = %q, want %q (unselected)", f[2], "    2")
	}
	// Selection scrolls with it: sel 50 sits mid-window (top 35), sel 100 last row.
	f = listFrame(50)
	if f[16] != ">  50" {
		t.Errorf("listFrame(50)[16] = %q, want %q", f[16], ">  50")
	}
	f = listFrame(100)
	if f[30] != "> 100" {
		t.Errorf("listFrame(100)[30] = %q, want %q", f[30], "> 100")
	}
	if f[31] == "" {
		t.Error("footer line empty")
	}
}

func TestListKeys(t *testing.T) {
	cases := []struct {
		in   string
		want int
		n    int
	}{
		{"\x1b[B", actDown, 3}, // Down
		{"\x1b[A", actUp, 3},   // Up
		{"s", actDown, 1},
		{"w", actUp, 1},
		{"\r", actOpen, 1}, // Enter
		{"\n", actOpen, 1},
		{"q", actQuit, 1},
		{"\x1b", actBack, 1}, // lone Esc: quit from list, back from a level
		{"x", actNone, 1},
	}
	for _, c := range cases {
		act, n := parseKey([]byte(c.in))
		if act != c.want || n != c.n {
			t.Errorf("parseKey(%q) = (%d,%d), want (%d,%d)", c.in, act, n, c.want, c.n)
		}
	}
}

func TestListMoveClamps(t *testing.T) {
	if got := listMove(actDown, 1); got != 2 {
		t.Errorf("listMove(down,1) = %d, want 2", got)
	}
	if got := listMove(actUp, 2); got != 1 {
		t.Errorf("listMove(up,2) = %d, want 1", got)
	}
	if got := listMove(actUp, 1); got != 1 {
		t.Errorf("listMove(up,1) = %d, want 1 (clamped)", got)
	}
	if got := listMove(actDown, 100); got != 100 {
		t.Errorf("listMove(down,100) = %d, want 100 (clamped)", got)
	}
}

func TestPlayFrame(t *testing.T) {
	g := newBuiltInGame(1)
	if g == nil {
		t.Fatal("newBuiltInGame(1): nil")
	}
	f := playFrame(g)
	want := "Level 1/100  moves 0  pushes 0"
	if !containsLine(f, want) {
		t.Errorf("status %q not in playFrame: %q", want, f)
	}
	for _, row := range []string{"##########", "###    . #", "#####@####"} {
		found := false
		for _, l := range f {
			if l == row {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("board row %q not in playFrame", row)
		}
	}
}
