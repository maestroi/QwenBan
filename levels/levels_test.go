package levels

import (
	"strings"
	"testing"

	"qwenban/game"
)

// puzzle0 is puzzle ; 0 of the pinned Boxoban file (= level 1).
const puzzle0 = `##########
###    . #
## .   $.#
##    .$ #
#####    #
####   ###
##### $###
#####$ ###
#####@####
##########`

func TestGetRange(t *testing.T) {
	for _, n := range []int{0, 101, -1} {
		if _, err := Get(n); err == nil {
			t.Errorf("Get(%d) accepted", n)
		}
	}
	for n := 1; n <= Count; n++ {
		if _, err := Get(n); err != nil {
			t.Fatalf("Get(%d): %v", n, err)
		}
	}
}

func TestLevel1IsPuzzle0(t *testing.T) {
	l, err := Get(1)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(NewRows(l), "\n"); got != puzzle0 {
		t.Errorf("level 1 rows differ:\n%s\nwant:\n%s", got, puzzle0)
	}
}

func TestEveryLevelShape(t *testing.T) {
	for n := 1; n <= Count; n++ {
		l, err := Get(n)
		if err != nil {
			t.Fatal(err)
		}
		rows := NewRows(l)
		if len(rows) != 10 || rows[0] != "##########" {
			t.Errorf("level %d: not a 10x10 walled board", n)
		}
		boxes, goals := 0, 0
		for _, r := range rows {
			for _, c := range r {
				if c == '$' || c == '*' {
					boxes++
				}
				if c == '.' || c == '*' {
					goals++
				}
			}
		}
		if boxes != 4 || goals != 4 {
			t.Errorf("level %d: %d boxes, %d goals, want 4 and 4", n, boxes, goals)
		}
	}
}

// NewRows draws l's initial state.
func NewRows(l game.Level) []string { return game.NewState(l).Rows() }
