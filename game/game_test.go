package game

import "testing"

const tiny = `#####
#@$.#
#####`

// countRows counts c in the state's rows.
func countRows(st *State, c byte) int {
	n := 0
	for _, r := range st.Rows() {
		for i := 0; i < len(r); i++ {
			if r[i] == c {
				n++
			}
		}
	}
	return n
}

func TestParseLevel(t *testing.T) {
	lv, err := ParseLevel(tiny)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if lv.W != 5 || lv.H != 3 {
		t.Errorf("size %dx%d, want 5x3", lv.W, lv.H)
	}
	st := NewState(lv)
	if got := countRows(st, '$'); got != 1 {
		t.Errorf("%d boxes, want 1", got)
	}
	if got := countRows(st, '.'); got != 1 {
		t.Errorf("%d goals, want 1", got)
	}
	if countRows(st, '@') != 1 {
		t.Error("no player drawn")
	}
}

func TestParseLevelErrors(t *testing.T) {
	for name, bad := range map[string]string{
		"empty":        "",
		"ragged rows":  "#####\n#@$.#\n######",
		"unknown char": "#####\n#@?##\n#####",
		"no player":    "#####\n#   #\n#####",
		"two players":  "#####\n#@@##\n#####",
	} {
		if _, err := ParseLevel(bad); err == nil {
			t.Errorf("%s: ParseLevel accepted it", name)
		}
	}
}

func TestPushSolvesAndUndoBringsItBack(t *testing.T) {
	lv, err := ParseLevel(tiny)
	if err != nil {
		t.Fatal(err)
	}
	st := NewState(lv)
	if !st.Move(Right) { // pushes the box onto the goal
		t.Fatal("right move blocked")
	}
	if st.Moves() != 1 || st.Pushes() != 1 {
		t.Errorf("after push: %d moves %d pushes, want 1 and 1", st.Moves(), st.Pushes())
	}
	if !st.Solved() {
		t.Error("not solved after pushing the only box onto the goal")
	}
	if got, want := st.Rows()[1], "# @*#"; got != want {
		t.Errorf("row after push: %q, want %q", got, want)
	}
	if !st.Undo() {
		t.Fatal("undo failed")
	}
	if st.Moves() != 0 || st.Pushes() != 0 || st.Solved() {
		t.Errorf("after undo: %d moves %d pushes solved=%v", st.Moves(), st.Pushes(), st.Solved())
	}
	if got, want := st.Rows()[1], "#@$.#"; got != want {
		t.Errorf("row after undo: %q, want %q", got, want)
	}
	if st.Undo() {
		t.Error("undo past the start succeeded")
	}
}

func TestBlockedMovesCountNothing(t *testing.T) {
	lv, err := ParseLevel(tiny)
	if err != nil {
		t.Fatal(err)
	}
	st := NewState(lv)
	for _, d := range []Dir{Up, Left, Down} { // walls around the player
		if st.Move(d) {
			t.Error("move into wall counted")
		}
	}
	if st.Moves() != 0 || st.Pushes() != 0 {
		t.Errorf("blocked moves counted: %d moves %d pushes", st.Moves(), st.Pushes())
	}
}

func TestPushIntoWallAndBoxCountNothing(t *testing.T) {
	lv, err := ParseLevel("######\n#@$#.#\n######")
	if err != nil {
		t.Fatal(err)
	}
	st := NewState(lv)
	if st.Move(Right) { // pushes the box into the wall
		t.Error("push into wall counted")
	}
	lv2, err := ParseLevel("#######\n#@$$.##\n#######")
	if err != nil {
		t.Fatal(err)
	}
	st2 := NewState(lv2)
	if st2.Move(Right) { // pushes a box into another box
		t.Error("push into box counted")
	}
	if st2.Moves() != 0 || st2.Pushes() != 0 {
		t.Errorf("blocked push counted: %d/%d", st2.Moves(), st2.Pushes())
	}
}

func TestRowsCharacters(t *testing.T) {
	lv, err := ParseLevel("######\n#@$.##\n#*...#\n######")
	if err != nil {
		t.Fatal(err)
	}
	st := NewState(lv)
	rows := st.Rows()
	if rows[1] != "#@$.##" {
		t.Errorf("row 1: %q", rows[1])
	}
	if rows[2] != "#*...#" {
		t.Errorf("row 2: %q", rows[2])
	}
	lv2, err := ParseLevel("####\n#+.#\n####")
	if err != nil {
		t.Fatal(err)
	}
	if got := NewState(lv2).Rows()[1]; got != "#+.#" {
		t.Errorf("player-on-goal row: %q", got)
	}
}

func TestDirFromLetter(t *testing.T) {
	cases := map[byte]Dir{'u': Up, 'U': Up, 'd': Down, 'D': Down, 'l': Left, 'L': Left, 'r': Right, 'R': Right}
	for c, want := range cases {
		got, ok := DirFromLetter(c)
		if !ok || got != want {
			t.Errorf("DirFromLetter(%q) = %v %v", c, got, ok)
		}
	}
	for _, c := range []byte{'x', 'X', '1', ' '} {
		if _, ok := DirFromLetter(c); ok {
			t.Errorf("DirFromLetter(%q): ok", c)
		}
	}
}
