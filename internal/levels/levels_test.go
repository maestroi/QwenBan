package levels

import (
	"strings"
	"testing"
)

func TestAllLevelsWellFormed(t *testing.T) {
	for n := 1; n <= Count; n++ {
		rows, err := Load(n)
		if err != nil {
			t.Fatalf("Load(%d): %v", n, err)
		}
		if len(rows) != 10 {
			t.Fatalf("level %d: %d rows, want 10", n, len(rows))
		}
		boxes, goals, players := 0, 0, 0
		for _, r := range rows {
			if len(r) != 10 {
				t.Fatalf("level %d: row %q length %d, want 10", n, r, len(r))
			}
			for _, c := range r {
				switch c {
				case '$':
					boxes++
				case '.':
					goals++
				case '@':
					players++
				case '#', ' ':
				default:
					t.Fatalf("level %d: unexpected char %q", n, c)
				}
			}
		}
		if boxes != 4 || goals != 4 || players != 1 {
			t.Fatalf("level %d: boxes=%d goals=%d players=%d, want 4/4/1", n, boxes, goals, players)
		}
		// Embedded data must be the source rows, joined by no trailing
		// newline issues: first level is known puzzle 0.
		if n == 1 && rows[0] != "##########" {
			t.Fatalf("level 1 first row = %q", rows[0])
		}
	}
	if _, err := Load(0); err == nil {
		t.Fatal("Load(0) should error")
	}
	if _, err := Load(101); err == nil {
		t.Fatal("Load(101) should error")
	}
}

// Level 1's initial board is puzzle 0 of the pinned file.
func TestLevel1MatchesPuzzle0(t *testing.T) {
	rows, err := Load(1)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"##########",
		"###    . #",
		"## .   $.#",
		"##    .$ #",
		"#####    #",
		"####   ###",
		"##### $###",
		"#####$ ###",
		"#####@####",
		"##########",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Fatalf("level 1 rows:\n%s\nwant:\n%s", strings.Join(rows, "\n"), strings.Join(want, "\n"))
	}
}
