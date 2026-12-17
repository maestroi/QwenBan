package game

import "testing"

// A tiny level: player, one box, one goal, walls around.
var tiny = []string{
	"#####",
	"#@$.#",
	"#####",
}

func TestMoveWalks(t *testing.T) {
	s := New(tiny)
	if !s.Move(Right) { // pushes the box onto the goal
		t.Fatal("push should succeed")
	}
	if s.Moves() != 1 || s.Pushes() != 1 {
		t.Fatalf("moves=%d pushes=%d, want 1/1", s.Moves(), s.Pushes())
	}
	if !s.Solved() {
		t.Fatal("box on goal should be solved")
	}
	// Player pushed the box from col 2 to col 3 (goal), then stands at col 2.
	if got, want := s.Render()[1], "# @*#"; got != want {
		t.Fatalf("render row %q, want %q", got, want)
	}
}

func TestBlockedMovesCountNothing(t *testing.T) {
	// Player boxed in by walls except one floor square.
	level := []string{
		"####",
		"#@ #",
		"#  #",
		"####",
	}
	s := New(level)
	for _, d := range []Dir{Up, Left} {
		if s.Move(d) {
			t.Fatalf("direction %d should be blocked", d)
		}
	}
	if s.Moves() != 0 || s.Pushes() != 0 {
		t.Fatalf("blocked moves counted: %d/%d", s.Moves(), s.Pushes())
	}
	if !s.Move(Right) {
		t.Fatal("walk onto floor should succeed")
	}
	if s.Moves() != 1 || s.Pushes() != 0 {
		t.Fatalf("walk counted as %d moves %d pushes", s.Moves(), s.Pushes())
	}
}

func TestPushBlockedByBoxAndWall(t *testing.T) {
	level := []string{
		"####",
		"@$#.",
		"####",
	}
	s := New(level)
	if s.Move(Right) { // box, wall behind it
		t.Fatal("push into wall should be blocked")
	}
	if s.Moves() != 0 {
		t.Fatalf("blocked push counted a move")
	}
	level2 := []string{
		"#####",
		"@$$.#",
		"#####",
	}
	s2 := New(level2)
	if s2.Move(Right) { // box, box behind it
		t.Fatal("push into box should be blocked")
	}
	if s2.Moves() != 0 {
		t.Fatalf("blocked push counted a move")
	}
}

func TestUndoRestoresBoxAndCounters(t *testing.T) {
	s := New(tiny)
	s.Move(Right) // push box onto goal
	s.Move(Right) // walk onto goal square? (1,4) is wall -> blocked
	if s.Moves() != 1 {
		t.Fatalf("moves=%d, want 1 (second move blocked)", s.Moves())
	}
	if !s.Undo() {
		t.Fatal("undo should work")
	}
	if s.Moves() != 0 || s.Pushes() != 0 {
		t.Fatalf("after undo moves=%d pushes=%d", s.Moves(), s.Pushes())
	}
	if got, want := s.Render()[1], "#@$.#"; got != want {
		t.Fatalf("after undo row %q, want %q", got, want)
	}
	if s.Solved() {
		t.Fatal("box back off the goal, not solved")
	}
	if s.Undo() {
		t.Fatal("undo with empty history should fail")
	}
}

func TestRestartAfterSolved(t *testing.T) {
	s := New(tiny)
	s.Move(Right)
	if !s.Solved() {
		t.Fatal("should be solved")
	}
	s.Restart()
	if s.Moves() != 0 || s.Pushes() != 0 {
		t.Fatalf("after restart moves=%d pushes=%d", s.Moves(), s.Pushes())
	}
	if got, want := s.Render()[1], "#@$.#"; got != want {
		t.Fatalf("after restart row %q, want %q", got, want)
	}
	if s.Solved() {
		t.Fatal("restart should un-solve")
	}
}

func TestRenderCharacters(t *testing.T) {
	level := []string{
		"#####",
		"#@$.#",
		"#.*.#",
		"#####",
	}
	s := New(level)
	want := []string{
		"#####",
		"#@$.#",
		"#.*.#",
		"#####",
	}
	got := s.Render()
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("row %d: %q, want %q", i, got[i], want[i])
		}
	}
}

func TestMoveIntoWallAtBoardEdge(t *testing.T) {
	// Player on the border: moving out is blocked, not a panic.
	level := []string{
		"@#.",
		"###",
	}
	s := New(level)
	if s.Move(Up) {
		t.Fatal("up from row 0 should be blocked")
	}
	if s.Move(Left) {
		t.Fatal("left from column 0 should be blocked")
	}
	if s.Moves() != 0 {
		t.Fatal("edge moves counted")
	}
}
