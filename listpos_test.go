package main

import (
	"strings"
	"testing"
)

// The level list must show the player's position in the 100: a header
// "Levels lo–hi of 100" that tracks the visible window, so a person knows
// where they are and how far the list scrolls.
func TestListShowsPosition(t *testing.T) {
	cases := []struct {
		sel  int
		want string
	}{
		{1, "Levels 1–15 of 100"},
		{50, "Levels 43–57 of 100"},
		{100, "Levels 86–100 of 100"},
	}
	for _, c := range cases {
		u := &ui{sel: c.sel}
		found := ""
		for _, ln := range u.listLines() {
			if strings.HasPrefix(ln, "Levels ") {
				found = ln
				break
			}
		}
		if found == "" {
			t.Fatalf("sel %d: no position header at all", c.sel)
		}
		if found != c.want {
			t.Errorf("sel %d: header %q, want %q", c.sel, found, c.want)
		}
	}
}
