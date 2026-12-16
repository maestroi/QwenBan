package levels

import "testing"

// puzzle0 is puzzle 0 of the pinned Boxoban file, row for row.
var puzzle0 = []string{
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

func TestCount(t *testing.T) {
	if Count() != 100 {
		t.Fatalf("Count = %d; want 100", Count())
	}
}

func TestGetRange(t *testing.T) {
	for n := 0; n <= 101; n++ {
		_, err := Get(n)
		wantErr := n < 1 || n > 100
		if (err != nil) != wantErr {
			t.Errorf("Get(%d) err = %v; want error: %v", n, err, wantErr)
		}
	}
}

func TestPuzzle0IsLevel1(t *testing.T) {
	got, err := Get(1)
	if err != nil {
		t.Fatalf("Get(1): %v", err)
	}
	for i := range puzzle0 {
		if got[i] != puzzle0[i] {
			t.Errorf("row %d = %q, want %q", i, got[i], puzzle0[i])
		}
	}
}

func TestEveryLevelIsWellFormed(t *testing.T) {
	for n := 1; n <= 100; n++ {
		rows, err := Get(n)
		if err != nil {
			t.Fatalf("Get(%d): %v", n, err)
		}
		if len(rows) != 10 {
			t.Errorf("level %d: %d rows; want 10", n, len(rows))
			continue
		}
		players, boxes, goals := 0, 0, 0
		for _, r := range rows {
			if len(r) != 10 {
				t.Errorf("level %d: row %q is %d chars; want 10", n, r, len(r))
			}
			for _, c := range r {
				switch c {
				case '@', '+', '#', ' ', '$', '.', '*':
				default:
					t.Errorf("level %d: bad character %q", n, c)
				}
				if c == '@' || c == '+' {
					players++
				}
				if c == '$' || c == '*' {
					boxes++
				}
				if c == '.' || c == '*' {
					goals++
				}
			}
		}
		if players != 1 {
			t.Errorf("level %d: %d players; want 1", n, players)
		}
		if boxes != goals || boxes == 0 {
			t.Errorf("level %d: %d boxes, %d goals", n, boxes, goals)
		}
	}
}
