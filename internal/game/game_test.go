package game

import "testing"

func TestLoadRejectsBadBoards(t *testing.T) {
	if _, err := Load(nil); err == nil {
		t.Error("empty board: want error")
	}
	if _, err := Load([]string{"###", "###"}); err == nil {
		t.Error("no player: want error")
	}
	if _, err := Load([]string{"#X#"}); err == nil {
		t.Error("bad character: want error")
	}
}

func TestLoadPadsShortRows(t *testing.T) {
	b, err := Load([]string{"@ $", "###"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := b.Render()[0]; got != "@ $" {
		t.Errorf("row 0 = %q, want %q", got, "@ $")
	}
}

func TestMoveIntoWallDoesNothing(t *testing.T) {
	b, err := Load([]string{
		"#####",
		"#@$.#",
		"#####",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	moved, pushed := b.Move(Left) // wall at (1,0)
	if moved || pushed {
		t.Errorf("Move(Left) = %v, %v; want false, false", moved, pushed)
	}
	moves, pushes := b.Counters()
	if moves != 0 || pushes != 0 {
		t.Errorf("counters = %d %d; want 0 0", moves, pushes)
	}
}

func TestPushBlockedByWallAndBox(t *testing.T) {
	b, err := Load([]string{
		"#######",
		"#@$ $ #",
		"#######",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if moved, pushed := b.Move(Right); !moved || !pushed {
		t.Fatalf("first push = %v %v; want true true", moved, pushed)
	}
	if moved, _ := b.Move(Right); moved {
		t.Error("push into box: want no move")
	}
	moves, pushes := b.Counters()
	if moves != 1 || pushes != 1 {
		t.Errorf("counters = %d %d; want 1 1", moves, pushes)
	}
}

func TestPushOntoGoalSolvesAndUndoReverts(t *testing.T) {
	b, err := Load([]string{
		"#####",
		"#@$.#",
		"#####",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if b.Solved() {
		t.Error("initially solved: want not solved")
	}
	if moved, pushed := b.Move(Right); !moved || !pushed {
		t.Fatalf("Move(Right) = %v %v; want true true", moved, pushed)
	}
	if !b.Solved() {
		t.Error("box on goal: want solved")
	}
	if got := b.Render()[1]; got != "# @*#" {
		t.Errorf("render = %q, want %q", got, "# @*#")
	}
	moves, pushes := b.Counters()
	if moves != 1 || pushes != 1 {
		t.Errorf("counters = %d %d; want 1 1", moves, pushes)
	}
	if !b.Undo() {
		t.Fatal("Undo: want true")
	}
	if b.Solved() {
		t.Error("after undo: want not solved")
	}
	if got := b.Render()[1]; got != "#@$.#" {
		t.Errorf("render after undo = %q, want %q", got, "#@$.#")
	}
	moves, pushes = b.Counters()
	if moves != 0 || pushes != 0 {
		t.Errorf("counters after undo = %d %d; want 0 0", moves, pushes)
	}
	if b.Undo() {
		t.Error("Undo past the start: want false")
	}
}

func TestWalkCountersAsMoves(t *testing.T) {
	b, err := Load([]string{
		"######",
		"#@ . #",
		"######",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if moved, pushed := b.Move(Right); !moved || pushed {
		t.Fatalf("walk = %v %v; want true false", moved, pushed)
	}
	moves, pushes := b.Counters()
	if moves != 1 || pushes != 0 {
		t.Errorf("counters = %d %d; want 1 0", moves, pushes)
	}
}

func TestRenderCharacters(t *testing.T) {
	// One board showing '#', '*', '+' (player on goal), '.', '$', ' '.
	b, err := Load([]string{
		"#####",
		"#*+.#",
		"#$. #",
		"#####",
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := []string{
		"#####",
		"#*+.#",
		"#$. #",
		"#####",
	}
	got := b.Render()
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestDirOf(t *testing.T) {
	for _, c := range "uldrULDR" {
		if _, ok := DirOf(byte(c)); !ok {
			t.Errorf("DirOf(%q): want ok", c)
		}
	}
	for _, c := range []byte("xXw1 #") {
		if _, ok := DirOf(c); ok {
			t.Errorf("DirOf(%q): want not ok", c)
		}
	}
	if Up.String() != "u" || Down.String() != "d" || Left.String() != "l" || Right.String() != "r" {
		t.Error("Dir.String letters wrong")
	}
}
