package game

import (
	"testing"

	"qwenban/internal/levels"
)

// tiny is a small boxed-in room with one box, one goal and space to walk.
func tiny() levels.Level {
	return levels.Level{
		"##########",
		"#        #",
		"#        #",
		"#  @$ .  #",
		"#        #",
		"#   #    #",
		"#        #",
		"#        #",
		"#        #",
		"##########",
	}
}

func assertRows(t *testing.T, s *State, want [10]string) {
	t.Helper()
	got := s.Rows()
	if got != want {
		t.Fatalf("rows mismatch:\n got %q\nwant %q", got, want)
	}
}

func TestMoveAndPush(t *testing.T) {
	s := New(tiny())
	if s.Solved() {
		t.Fatal("new level is solved")
	}
	// Walk up and down, no pushes.
	if ok, err := s.Move('u'); err != nil || !ok {
		t.Fatalf("Move(u) = %v, %v", ok, err)
	}
	if ok, err := s.Move('d'); err != nil || !ok {
		t.Fatalf("Move(d) = %v, %v", ok, err)
	}
	moves, pushes := s.Stats()
	if moves != 2 || pushes != 0 {
		t.Fatalf("stats = %d/%d, want 2/0", moves, pushes)
	}
	// Walking into the box pushes it right.
	if ok, err := s.Move('r'); err != nil || !ok {
		t.Fatalf("Move(r) = %v, %v", ok, err)
	}
	moves, pushes = s.Stats()
	if moves != 3 || pushes != 1 {
		t.Fatalf("stats = %d/%d, want 3/1", moves, pushes)
	}
	// Push the box once more onto the goal at column 6.
	if ok, err := s.Move('r'); err != nil || !ok {
		t.Fatalf("push onto goal: %v, %v", ok, err)
	}
	if !s.Solved() {
		t.Fatal("not solved with box on goal")
	}
	rows := s.Rows()
	if rows[3] != "#    @*  #" {
		t.Errorf("row 3 = %q, want %q", rows[3], "#    @*  #")
	}
	moves, pushes = s.Stats()
	if moves != 4 || pushes != 2 {
		t.Fatalf("stats = %d/%d, want 4/2", moves, pushes)
	}
}

func TestUpperCaseAndInvalid(t *testing.T) {
	s := New(tiny())
	if ok, err := s.Move('U'); err != nil || !ok {
		t.Fatalf("Move(U) = %v, %v", ok, err)
	}
	if ok, err := s.Move('R'); err != nil || !ok {
		t.Fatalf("Move(R) = %v, %v", ok, err)
	}
	moves, pushes := s.Stats()
	if moves != 2 || pushes != 0 {
		t.Fatalf("stats = %d/%d, want 2/0", moves, pushes)
	}
	if _, err := s.Move('x'); err == nil {
		t.Fatal("Move(x) succeeded, want error")
	}
	if _, err := s.Move(' '); err == nil {
		t.Fatal("Move(space) succeeded, want error")
	}
	if moves2, pushes2 := s.Stats(); moves2 != moves || pushes2 != pushes {
		t.Fatal("invalid move changed counters")
	}
}

func TestBlockedMoves(t *testing.T) {
	s := New(levels.Level{
		"##########",
		"#        #",
		"#  $     #",
		"#  @     #",
		"#  #     #",
		"#        #",
		"#     .  #",
		"#        #",
		"#        #",
		"##########",
	})
	if ok, err := s.Move('l'); err != nil || !ok {
		t.Fatalf("Move(l) = %v, %v", ok, err)
	}
	if ok, err := s.Move('r'); err != nil || !ok {
		t.Fatalf("Move(r) = %v, %v", ok, err)
	}
	moves, pushes := s.Stats()
	if moves != 2 || pushes != 0 {
		t.Fatalf("stats = %d/%d, want 2/0", moves, pushes)
	}
	// Push the box up one square.
	if ok, err := s.Move('u'); err != nil || !ok {
		t.Fatalf("Move(u) = %v, %v", ok, err)
	}
	// Now walk around below it and try to push it into the wall? It is at
	// row 1 col 3; pushing up hits the wall row 0.
	rows := s.Rows()
	if rows[1][3] != '$' || rows[2][3] != '@' {
		t.Fatalf("unexpected rows after push: %q", rows)
	}
	if ok, err := s.Move('u'); err != nil || ok {
		t.Fatalf("Move(u) into wall = %v, %v; want blocked", ok, err)
	}
	moves2, pushes2 := s.Stats()
	if moves2 != moves+1 || pushes2 != pushes+1 {
		t.Fatalf("blocked push counted: stats %d/%d, want %d/%d", moves2, pushes2, moves+1, pushes+1)
	}
	// Box blocked by another box.
	blocked := levels.Level{
		"##########",
		"#  $     #",
		"#  $     #",
		"#  @     #",
		"#        #",
		"#   .    #",
		"#        #",
		"#        #",
		"#        #",
		"##########",
	}
	s2 := New(blocked)
	if ok, err := s2.Move('u'); err != nil || ok {
		t.Fatalf("push into box = %v, %v; want blocked", ok, err)
	}
	if m, p := s2.Stats(); m != 0 || p != 0 {
		t.Fatalf("blocked push counted: %d/%d", m, p)
	}
	if s2.Rows() != New(blocked).Rows() {
		t.Fatal("blocked push changed the board")
	}
}

func TestUndoAndRestart(t *testing.T) {
	start := tiny()
	s := New(start)
	initial := s.Rows()
	if s.Undo() {
		t.Fatal("Undo at start returned true")
	}
	// Walk then push a box; undo each step.
	seq := []byte{'u', 'd', 'r', 'r'}
	for i, ch := range seq {
		if ok, err := s.Move(ch); err != nil || !ok {
			t.Fatalf("step %d (%c): %v, %v", i, ch, ok, err)
		}
	}
	if !s.Solved() {
		t.Fatal("expected solved")
	}
	for i := len(seq) - 1; i >= 0; i-- {
		if !s.Undo() {
			t.Fatalf("Undo %d returned false", i)
		}
	}
	if s.Rows() != initial {
		t.Fatal("undo did not restore the starting board")
	}
	if m, p := s.Stats(); m != 0 || p != 0 {
		t.Fatalf("stats after undo all = %d/%d, want 0/0", m, p)
	}
	if s.Undo() {
		t.Fatal("Undo past the start returned true")
	}

	// Restart after solving resets board, counters and history.
	for _, ch := range seq {
		if _, err := s.Move(ch); err != nil {
			t.Fatal(err)
		}
	}
	s.Restart()
	if s.Solved() {
		t.Fatal("restart left level solved")
	}
	if s.Rows() != initial {
		t.Fatal("restart did not restore the starting board")
	}
	if m, p := s.Stats(); m != 0 || p != 0 {
		t.Fatalf("stats after restart = %d/%d, want 0/0", m, p)
	}
	if s.Undo() {
		t.Fatal("Undo after restart returned true")
	}
}

func TestSolvedAndUndoAfterSolve(t *testing.T) {
	s := New(tiny())
	for _, ch := range []byte{'r', 'r'} {
		if _, err := s.Move(ch); err != nil {
			t.Fatal(err)
		}
	}
	if !s.Solved() {
		t.Fatal("expected solved")
	}
	// Undo the last push: the box leaves the goal and the level is unsolved.
	if !s.Undo() {
		t.Fatal("Undo after solve returned false")
	}
	if s.Solved() {
		t.Fatal("still solved after undoing the last push")
	}
	if ok, _ := s.Move('r'); !ok || !s.Solved() {
		t.Fatal("re-pushing did not solve again")
	}
	// Restart still works on a solved level.
	s.Restart()
	if s.Solved() {
		t.Fatal("still solved after restart")
	}
}

func TestPlayerOnGoalCharacter(t *testing.T) {
	s := New(levels.Level{
		"##########",
		"#        #",
		"#  @.    #",
		"#        #",
		"#   $    #",
		"#        #",
		"#        #",
		"#        #",
		"#        #",
		"##########",
	})
	if ok, _ := s.Move('r'); !ok {
		t.Fatal("move onto goal failed")
	}
	rows := s.Rows()
	if rows[2] != "#   +    #" {
		t.Errorf("row 2 = %q, want player on goal '+'", rows[2])
	}
	if ok, _ := s.Move('l'); !ok {
		t.Fatal("move off goal failed")
	}
	if rows := s.Rows(); rows[2] != "#  @.    #" {
		t.Errorf("row 2 = %q, want separate player and goal", rows[2])
	}
}

func TestLevel1Solution(t *testing.T) {
	lvl, err := levels.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	s := New(lvl)
	if s.Solved() {
		t.Fatal("level 1 starts solved")
	}
	const solution = "uuuudddruuuurdrulullldr"
	for i := 0; i < len(solution); i++ {
		if ok, err := s.Move(solution[i]); err != nil || !ok {
			t.Fatalf("step %d (%c): %v, %v", i, solution[i], ok, err)
		}
	}
	if !s.Solved() {
		t.Fatalf("level 1 not solved:\n%v", s.Rows())
	}
	moves, pushes := s.Stats()
	if moves != len(solution) || pushes != 15 {
		t.Fatalf("stats = %d/%d, want %d/15", moves, pushes, len(solution))
	}
	// Undo everything with the 'u' letter is not needed; Undo() must work.
	for i := 0; i < len(solution); i++ {
		if !s.Undo() {
			t.Fatalf("Undo %d returned false", i)
		}
	}
	if s.Solved() || s.Rows() != New(lvl).Rows() {
		t.Fatal("undoing the solution did not restore level 1")
	}
}
