package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"qwenban/internal/game"
	"qwenban/internal/levels"
)

// The screen must be redrawn in place: no full-screen clear (\e[2J) in
// draw (only the entry clear in runTUI may emit one), cursor positioning
// per row, and every row overwritten each frame so no stale row of the
// other screen survives a mode change.
func TestDrawNeverClearsWholeScreen(t *testing.T) {
	rows, err := levels.Level(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []*ui{
		{mode: modeList, selected: 1},
		{mode: modeLevel, level: 1, g: game.New(rows)},
	} {
		var b bytes.Buffer
		draw(&b, u)
		out := b.String()
		if strings.Contains(out, "\x1b[2J") {
			t.Errorf("mode %d: draw emits a full-screen clear: %q", u.mode, out)
		}
		if !strings.HasPrefix(out, "\x1b[H") {
			t.Errorf("mode %d: draw does not position the cursor at home first: %q", u.mode, out)
		}
		// All 14 screen rows are positioned and erased to end-of-line,
		// so nothing of the other screen is left behind.
		for row := 1; row <= 14; row++ {
			want := "\x1b[" + strconv.Itoa(row) + ";1H"
			if !strings.Contains(out, want) {
				t.Errorf("mode %d: draw never positions row %d: %q", u.mode, row, out)
			}
		}
		if n := strings.Count(out, "\x1b[K"); n < 14 {
			t.Errorf("mode %d: draw erases only %d rows, want 14: %q", u.mode, n, out)
		}
	}
}
