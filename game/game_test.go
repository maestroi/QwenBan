package game

import (
	"strings"
	"testing"
)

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

func TestParsePuzzle0Rows(t *testing.T) {
	l, err := ParseLevel(puzzle0)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(NewState(l).Rows(), "\n")
	if got != puzzle0 {
		t.Errorf("rows differ:\n%s\nwant:\n%s", got, puzzle0)
	}
}

func TestBlockedMovesCountNothing(t *testing.T) {
	l, err := ParseLevel("#####\n#@  #\n#####")
	if err != nil {
		t.Fatal(err)
	}
	st := NewState(l)
	if st.Move(Up) || st.Move(Down) || st.Move(Left) {
		t.Error("move into wall accepted")
	}
	if st.Moves() != 0 || st.Pushes() != 0 {
		t.Errorf("blocked move counted: %d %d", st.Moves(), st.Pushes())
	}
	if got := NewState(l).Rows()[1]; got != "#@  #" {
		t.Errorf("board changed after blocked moves: %q", got)
	}
}

func TestPushBlockedByBoxAndWall(t *testing.T) {
	l, err := ParseLevel("#####\n#$@$#\n#####")
	if err != nil {
		t.Fatal(err)
	}
	st := NewState(l)
	if st.Move(Left) {
		t.Error("push into wall accepted")
	}
	if st.Move(Right) {
		t.Error("push into box accepted")
	}
	if st.Moves() != 0 {
		t.Errorf("blocked pushes counted: %d", st.Moves())
	}
}

func TestPushSolveUndo(t *testing.T) {
	l, err := ParseLevel("#####\n#@$.#\n#####")
	if err != nil {
		t.Fatal(err)
	}
	st := NewState(l)
	if !st.Move(Right) {
		t.Fatal("push rejected")
	}
	if st.Moves() != 1 || st.Pushes() != 1 {
		t.Errorf("counters after push: %d %d", st.Moves(), st.Pushes())
	}
	if !st.Solved() {
		t.Error("not solved after box onto goal")
	}
	if want := "# @*#"; st.Rows()[1] != want {
		t.Errorf("row = %q, want %q", st.Rows()[1], want)
	}
	if !st.Undo() {
		t.Fatal("undo rejected")
	}
	if st.Solved() || st.Moves() != 0 || st.Pushes() != 0 {
		t.Errorf("after undo: solved=%v moves=%d pushes=%d", st.Solved(), st.Moves(), st.Pushes())
	}
	if want := "#@$.#"; st.Rows()[1] != want {
		t.Errorf("row after undo = %q, want %q", st.Rows()[1], want)
	}
	if st.Undo() {
		t.Error("undo with empty history accepted")
	}
}

func TestCharsPlusStarAndPlayerOnGoal(t *testing.T) {
	l, err := ParseLevel("#####\n#*@ #\n#####")
	if err != nil {
		t.Fatal(err)
	}
	if got := NewState(l).Rows()[1]; got != "#*@ #" {
		t.Errorf("row = %q", got)
	}
	l2, err := ParseLevel("#####\n#+$ #\n#####")
	if err != nil {
		t.Fatal(err)
	}
	if got := NewState(l2).Rows()[1]; got != "#+$ #" {
		t.Errorf("player-on-goal row = %q", got)
	}
}

func TestParseErrors(t *testing.T) {
	for _, bad := range []string{"", "##\n###", "#@#\n#@#", "##x#"} {
		if _, err := ParseLevel(bad); err == nil {
			t.Errorf("ParseLevel(%q) accepted", bad)
		}
	}
}

func TestDirFromLetter(t *testing.T) {
	for c, want := range map[byte]Dir{'u': Up, 'U': Up, 'd': Down, 'D': Down, 'l': Left, 'L': Left, 'r': Right, 'R': Right} {
		d, ok := DirFromLetter(c)
		if !ok || d != want {
			t.Errorf("DirFromLetter(%q) = %v %v", c, d, ok)
		}
	}
	if _, ok := DirFromLetter('x'); ok {
		t.Error("DirFromLetter accepted x")
	}
}
