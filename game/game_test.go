package game

import (
	"reflect"
	"testing"
)

func mustState(t *testing.T, rows ...string) State {
	t.Helper()
	s, err := NewState(rows)
	if err != nil {
		t.Fatalf("NewState(%q): %v", rows, err)
	}
	return s
}

func TestMoveWalk(t *testing.T) {
	s := mustState(t,
		"#####",
		"#@ .#",
		"# $ #",
		"#####",
	)
	if !s.Move(Right) {
		t.Fatal("walk right blocked")
	}
	if s.Moves() != 1 || s.Pushes() != 0 {
		t.Fatalf("moves=%d pushes=%d, want 1/0", s.Moves(), s.Pushes())
	}
	want := []string{"#####", "# @.#", "# $ #", "#####"}
	if !reflect.DeepEqual(s.Render(), want) {
		t.Fatalf("render:\n%q\nwant\n%q", s.Render(), want)
	}
}

func TestMoveIntoWallBlocked(t *testing.T) {
	s := mustState(t,
		"####",
		"#@.#",
		"#$ #",
		"####",
	)
	if s.Move(Left) {
		t.Fatal("move into wall reported ok")
	}
	if s.Moves() != 0 || s.Pushes() != 0 {
		t.Fatalf("blocked move counted: %d/%d", s.Moves(), s.Pushes())
	}
	if s.Render()[1] != "#@.#" {
		t.Fatalf("blocked move changed the board: %q", s.Render()[1])
	}
}

func TestPush(t *testing.T) {
	s := mustState(t,
		"#####",
		"#@$ #",
		"#.  #",
		"#####",
	)
	if !s.Move(Right) {
		t.Fatal("push blocked")
	}
	if s.Moves() != 1 || s.Pushes() != 1 {
		t.Fatalf("moves=%d pushes=%d, want 1/1", s.Moves(), s.Pushes())
	}
	if got := s.Render()[1]; got != "# @$#" {
		t.Fatalf("row after push = %q, want %q", got, "# @$#")
	}
}

func TestPushOntoGoal(t *testing.T) {
	s := mustState(t,
		"#####",
		"#@$.#",
		"#####",
	)
	if !s.Move(Right) {
		t.Fatal("push onto goal blocked")
	}
	if !s.Solved() {
		t.Fatal("box on goal not solved")
	}
	if got := s.Render()[1]; got != "# @*#" {
		t.Fatalf("render = %q, want %q", got, "# @*#")
	}
}

func TestPushBlockedByBox(t *testing.T) {
	s := mustState(t,
		"######",
		"#@$$ #",
		"#.   #",
		"######",
	)
	if s.Move(Right) {
		t.Fatal("push into another box reported ok")
	}
	if s.Moves() != 0 || s.Pushes() != 0 {
		t.Fatalf("blocked push counted: %d/%d", s.Moves(), s.Pushes())
	}
}

func TestPushBlockedByWall(t *testing.T) {
	s := mustState(t,
		"####",
		"#@$#",
		"#..#",
		"####",
	)
	if s.Move(Right) {
		t.Fatal("push into wall reported ok")
	}
	if s.Moves() != 0 {
		t.Fatalf("blocked push counted moves=%d", s.Moves())
	}
}

func TestUndoPush(t *testing.T) {
	s := mustState(t,
		"#####",
		"#@$ #",
		"#.  #",
		"#####",
	)
	before := s.Render()
	if !s.Move(Right) {
		t.Fatal("push blocked")
	}
	if !s.Undo() {
		t.Fatal("undo reported nothing to undo")
	}
	if !reflect.DeepEqual(s.Render(), before) {
		t.Fatalf("undo did not restore board:\n%q\nwant\n%q", s.Render(), before)
	}
	if s.Moves() != 0 || s.Pushes() != 0 {
		t.Fatalf("undo left counters %d/%d", s.Moves(), s.Pushes())
	}
	if s.Undo() {
		t.Fatal("undo with empty history reported ok")
	}
}

func TestUndoWalk(t *testing.T) {
	s := mustState(t,
		"#####",
		"#@ .#",
		"# $ #",
		"#####",
	)
	s.Move(Right)
	if !s.Undo() {
		t.Fatal("undo failed")
	}
	if s.Render()[1] != "#@ .#" || s.Moves() != 0 {
		t.Fatalf("after undo: %q moves=%d", s.Render()[1], s.Moves())
	}
}

func TestUndoRepeated(t *testing.T) {
	s := mustState(t,
		"#####",
		"#@  #",
		"#.$ #",
		"#####",
	)
	s.Move(Right)
	s.Move(Right)
	if !s.Undo() || !s.Undo() {
		t.Fatal("undo ran out early")
	}
	if s.Render()[1] != "#@  #" || s.Moves() != 0 {
		t.Fatalf("after two undos: %q moves=%d", s.Render()[1], s.Moves())
	}
}

func TestReset(t *testing.T) {
	s := mustState(t,
		"#####",
		"#@$ #",
		"#.  #",
		"#####",
	)
	s.Move(Right)
	s.Move(Right)
	s.Reset()
	if s.Moves() != 0 || s.Pushes() != 0 {
		t.Fatalf("reset left counters %d/%d", s.Moves(), s.Pushes())
	}
	if s.Render()[1] != "#@$ #" {
		t.Fatalf("reset board = %q", s.Render()[1])
	}
	if s.Undo() {
		t.Fatal("reset left undo history")
	}
}

func TestRenderCharacters(t *testing.T) {
	s := mustState(t,
		"#####",
		"#@$.#",
		"#*  #",
		"#####",
	)
	want := []string{"#####", "#@$.#", "#*  #", "#####"}
	if !reflect.DeepEqual(s.Render(), want) {
		t.Fatalf("render:\n%q\nwant\n%q", s.Render(), want)
	}
}

func TestPlayerOnGoalIsPlus(t *testing.T) {
	s := mustState(t,
		"#####",
		"#+ .#",
		"# $ #",
		"#####",
	)
	if s.Render()[1] != "#+ .#" {
		t.Fatalf("render = %q", s.Render()[1])
	}
	s.Move(Right)
	// The player stepped off the goal: it shows as ".", the player as "@".
	if s.Render()[1] != "#.@.#" {
		t.Fatalf("after step off goal: %q", s.Render()[1])
	}
	s.Move(Left)
	if s.Render()[1] != "#+ .#" {
		t.Fatalf("after step back: %q", s.Render()[1])
	}
}

func TestSolvedNeedsEveryBox(t *testing.T) {
	s := mustState(t,
		"######",
		"#@$ .#",
		"#  $ #",
		"#. . #",
		"######",
	)
	if s.Solved() {
		t.Fatal("solved with boxes off goals")
	}
	s.Move(Right) // pushes the box at (1,2) to (1,3), still off goal
	if s.Solved() {
		t.Fatal("solved while another box is off its goal")
	}
}

func TestNewStateErrors(t *testing.T) {
	cases := [][]string{
		nil,
		{""},
		{"##", "#"},           // ragged rows
		{"##", "#@"},          // no boxes, no goals
		{"###", "#@#", "#.#"}, // player only
		{"###", "#@#", "#@#"}, // two players
		{"###", "#X#", "#.#"}, // unknown character
		{"##", "#$"},          // ragged, no player, no goals
	}
	for i, rows := range cases {
		if _, err := NewState(rows); err == nil {
			t.Fatalf("case %d: NewState(%q) accepted", i, rows)
		}
	}
}

func TestParseMoves(t *testing.T) {
	ds, err := ParseMoves("LuRd")
	if err != nil {
		t.Fatalf("ParseMoves: %v", err)
	}
	want := []Dir{Left, Up, Right, Down}
	if !reflect.DeepEqual(ds, want) {
		t.Fatalf("ParseMoves = %v, want %v", ds, want)
	}
	if ds, err = ParseMoves(""); err != nil || len(ds) != 0 {
		t.Fatalf("ParseMoves(\"\") = %v, %v", ds, err)
	}
	if _, err = ParseMoves("lrx"); err == nil {
		t.Fatal("ParseMoves accepted junk")
	}
}

func TestDirString(t *testing.T) {
	if Up.String() != "u" || Down.String() != "d" || Left.String() != "l" || Right.String() != "r" {
		t.Fatal("direction letters wrong")
	}
}
