package levels

import (
	"strings"
	"testing"

	"qwenban/game"
)

func TestCount(t *testing.T) {
	if Count != 100 {
		t.Errorf("Count = %d, want 100", Count)
	}
	if loadErr != nil {
		t.Fatalf("embedded levels failed to load: %v", loadErr)
	}
	if len(parsed) != Count {
		t.Errorf("parsed %d levels, want %d", len(parsed), Count)
	}
}

func TestEveryLevelIsATenByTenWithFourBoxesAndGoals(t *testing.T) {
	for n := 1; n <= Count; n++ {
		lv, err := Get(n)
		if err != nil {
			t.Fatalf("level %d: %v", n, err)
		}
		rows := game.NewState(lv).Rows()
		if len(rows) != 10 {
			t.Errorf("level %d: %d rows, want 10", n, len(rows))
			continue
		}
		boxes, goals := 0, 0
		for _, r := range rows {
			if len(r) != 10 {
				t.Errorf("level %d: row %q is %d wide", n, r, len(r))
				continue
			}
			for i := 0; i < len(r); i++ {
				if r[i] == '$' || r[i] == '*' {
					boxes++
				}
				if r[i] == '.' || r[i] == '*' || r[i] == '+' {
					goals++
				}
			}
		}
		if boxes != 4 || goals != 4 {
			t.Errorf("level %d: %d boxes %d goals, want 4 and 4", n, boxes, goals)
		}
	}
}

func TestGetOutOfRange(t *testing.T) {
	for _, n := range []int{0, -1, Count + 1, Count + 100} {
		if _, err := Get(n); err == nil {
			t.Errorf("Get(%d): no error", n)
		}
	}
}

func TestLevelOneIsPuzzleZero(t *testing.T) {
	lv, err := Get(1)
	if err != nil {
		t.Fatal(err)
	}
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
	got := strings.Join(game.NewState(lv).Rows(), "\n")
	if got != want {
		t.Errorf("level 1 rows:\n%s\nwant:\n%s", got, want)
	}
}
