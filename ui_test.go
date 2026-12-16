package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// The screen is redrawn in place (GOAL: "redrawn in place … not scrolled"):
// the whole screen is cleared exactly once, on entry — not on every frame
// (a 3-move recording with six \e[2J was the flicker bug; over SSH each
// clear can blank the screen).
func TestDrawClearsScreenOnlyOnEntry(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := LevelRows(1)
	if err != nil {
		t.Fatal(err)
	}
	g, err := NewGame(rows)
	if err != nil {
		t.Fatal(err)
	}
	u := &ui{out: w, mode: modeLevel, level: 1, game: g}
	for i := 0; i < 3; i++ {
		u.draw()
	}
	w.Close()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(data), "\x1b[2J"); n != 1 {
		t.Fatalf("3 frames wrote %d screen clears (\\e[2J); exactly one clear on entry is wanted, the rest must redraw in place", n)
	}
}

// GOAL allows W/S and Esc in the level list; the list footer must hint them.
func TestListFooterHintsWSandEsc(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	u := &ui{out: w, mode: modeList}
	u.draw()
	w.Close()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, want := range []string{"w/s", "Esc"} {
		if !strings.Contains(s, want) {
			t.Fatalf("list frame has no %q hint; GOAL allows W/S and Esc in the list (frame was %q)", want, s)
		}
	}
}
