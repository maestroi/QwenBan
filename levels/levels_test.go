package levels

import (
	"strings"
	"testing"
)

func TestCountAndShape(t *testing.T) {
	for n := 1; n <= Count; n++ {
		rows, err := Rows(n)
		if err != nil {
			t.Fatalf("level %d: %v", n, err)
		}
		if len(rows) != 10 {
			t.Fatalf("level %d: %d rows, want 10", n, len(rows))
		}
		boxes, goals, players := 0, 0, 0
		for y, row := range rows {
			if len(row) != 10 {
				t.Fatalf("level %d row %d: width %d, want 10", n, y, len(row))
			}
			for _, c := range row {
				switch c {
				case '@', '+':
					players++
				}
				switch c {
				case '#', ' ', '.', '$', '*', '@', '+':
				default:
					t.Fatalf("level %d row %d: unexpected character %q", n, y, c)
				}
				if c == '$' || c == '*' {
					boxes++
				}
				if c == '.' || c == '*' || c == '+' {
					goals++
				}
			}
		}
		if boxes != 4 || goals != 4 || players != 1 {
			t.Fatalf("level %d: boxes=%d goals=%d players=%d, want 4/4/1", n, boxes, goals, players)
		}
	}
}

func TestOutOfRange(t *testing.T) {
	for _, n := range []int{-1, 0, 101, 1000} {
		if _, err := Rows(n); err == nil {
			t.Fatalf("Rows(%d): want error", n)
		}
	}
}

func TestLevel1IsPuzzle0(t *testing.T) {
	want := strings.Join([]string{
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
	}, "\n")
	rows, err := Rows(1)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rows, "\n"); got != want {
		t.Fatalf("level 1 mismatch:\n%s\nwant:\n%s", got, want)
	}
}
