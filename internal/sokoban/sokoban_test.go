package sokoban

import "testing"

func mustLevel(t *testing.T, s string) *Game {
	t.Helper()
	g, err := NewLevel(s)
	if err != nil {
		t.Fatalf("NewLevel: %v", err)
	}
	return g
}

func TestNewLevelRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		rows string
	}{
		{"no player", "####\n#..#\n####"},
		{"two players", "#####\n#@@.#\n#####"},
		{"no boxes", "####\n#@.#\n####"},
		{"unknown character", "####\n#@$#\n#x.#\n####"},
		{"ragged rows", "#####\n#@ $#\n####"},
	}
	for _, tc := range cases {
		if _, err := NewLevel(tc.rows); err == nil {
			t.Errorf("%s: NewLevel accepted bad level", tc.name)
		}
	}
}

func TestRowsRendersStandardChars(t *testing.T) {
	// # wall, @ player, + player on goal, $ box, * box on goal, . goal, space floor.
	g := mustLevel(t, "#######\n#     #\n# @$*.#\n#     #\n#######")
	want := []string{"#######", "#     #", "# @$*.#", "#     #", "#######"}
	got := g.Rows()
	if len(got) != len(want) {
		t.Fatalf("Rows: %d rows, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %q, want %q", i+1, got[i], want[i])
		}
	}
}

func TestRenderPlayerOnGoal(t *testing.T) {
	g := mustLevel(t, "#######\n#@ .. #\n#  $  #\n#######")
	if !g.Move(Right) || !g.Move(Right) {
		t.Fatal("moves blocked")
	}
	if got := g.Rows()[1]; got != "#  +. #" {
		t.Errorf("player on goal: row %q, want %q", got, "#  +. #")
	}
}

func TestMoveIntoWallIsNoop(t *testing.T) {
	g := mustLevel(t, "#####\n#@$.#\n#####")
	if g.Move(Left) {
		t.Error("move into wall reported ok")
	}
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Errorf("blocked move counted: moves=%d pushes=%d", g.Moves(), g.Pushes())
	}
}

func TestPushRules(t *testing.T) {
	// row: # @ $ . (space) #
	g := mustLevel(t, "######\n#@$. #\n######")
	if !g.Move(Right) { // push box onto the goal
		t.Fatal("push right blocked")
	}
	if got := g.Rows()[1]; got != "# @* #" {
		t.Errorf("after push: row %q, want %q", got, "# @* #")
	}
	if g.Moves() != 1 || g.Pushes() != 1 {
		t.Errorf("moves=%d pushes=%d, want 1 1", g.Moves(), g.Pushes())
	}
	if !g.Move(Right) { // push box onto floor
		t.Fatal("second push blocked")
	}
	if got := g.Rows()[1]; got != "#  +$#" {
		t.Errorf("after second push: row %q, want %q", got, "#  +$#")
	}
	if g.Move(Right) { // push into wall
		t.Error("push into wall reported ok")
	}
	if g.Moves() != 2 {
		t.Errorf("blocked push counted a move: moves=%d", g.Moves())
	}
}

func TestPushIntoBoxIsNoop(t *testing.T) {
	g := mustLevel(t, "######\n#@$$.#\n######")
	if g.Move(Right) {
		t.Error("push into box reported ok")
	}
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Errorf("blocked push counted: moves=%d pushes=%d", g.Moves(), g.Pushes())
	}
}

func TestUndo(t *testing.T) {
	g := mustLevel(t, "######\n#@$. #\n######")
	if g.Undo() {
		t.Error("undo with no moves reported ok")
	}
	g.Move(Right) // push
	g.Move(Right) // push
	if !g.Undo() {
		t.Fatal("undo of a push failed")
	}
	if g.Moves() != 1 || g.Pushes() != 1 {
		t.Errorf("after undo: moves=%d pushes=%d, want 1 1", g.Moves(), g.Pushes())
	}
	if got := g.Rows()[1]; got != "# @* #" {
		t.Errorf("after undoing the push: row %q, want %q", got, "# @* #")
	}
	if !g.Undo() {
		t.Fatal("first undo failed")
	}
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Errorf("after undo: moves=%d pushes=%d, want 0 0", g.Moves(), g.Pushes())
	}
	if got := g.Rows()[1]; got != "#@$. #" {
		t.Errorf("board not back to start: row %q", got)
	}
	if g.Undo() {
		t.Error("undo past the start reported ok")
	}
}

func TestRestart(t *testing.T) {
	g := mustLevel(t, "######\n#@$. #\n######")
	g.Move(Right)
	g.Move(Right)
	g.Restart()
	if g.Moves() != 0 || g.Pushes() != 0 {
		t.Errorf("after restart: moves=%d pushes=%d, want 0 0", g.Moves(), g.Pushes())
	}
	if got := g.Rows()[1]; got != "#@$. #" {
		t.Errorf("after restart: row %q, want %q", got, "#@$. #")
	}
	if g.Undo() {
		t.Error("undo after restart reported ok — history not cleared")
	}
}

func TestSolved(t *testing.T) {
	g := mustLevel(t, "#####\n#@$.#\n#####")
	if g.Solved() {
		t.Error("level solved before the push")
	}
	if !g.Move(Right) {
		t.Fatal("push blocked")
	}
	if !g.Solved() {
		t.Error("level not solved after the box reached the goal")
	}
	if !g.Undo() {
		t.Fatal("undo failed")
	}
	if g.Solved() {
		t.Error("level still solved after undoing the push")
	}
}
