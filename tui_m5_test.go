package main

import "testing"

// M5 expectations come from the pinned reference, not from this program's
// output: puzzle 0 of Boxoban 000.txt at 78011d8 (fetched fresh; the same rows
// checks/m2.sh derives with awk):
//
//	initial  y6 "##### $###"  y7 "#####$ ###"  y8 "#####@####"
//	Up push  y6 "#####$$###"  y7 "#####@ ###"  y8 "##### ####"
//
// Status format "Level N/100  moves M  pushes P": GOAL.md / PLAN M5.

func TestPlayKeysWASDAndArrows(t *testing.T) {
	cases := []struct {
		in   string
		want int
		n    int
	}{
		{"a", actLeft, 1},
		{"d", actRight, 1},
		{"\x1b[D", actLeft, 3},
		{"\x1b[C", actRight, 3},
		{"\x1b[A", actUp, 3},
		{"\x1b[B", actDown, 3},
		{"w", actUp, 1},
		{"s", actDown, 1},
		{"q", actQuit, 1},
		{"\x1b", actBack, 1},
		{"\r", actOpen, 1},
		{"x", actNone, 1},
	}
	for _, c := range cases {
		act, n := parseKey([]byte(c.in))
		if act != c.want || n != c.n {
			t.Errorf("parseKey(%q) = (%d,%d), want (%d,%d)", c.in, act, n, c.want, c.n)
		}
	}
}

func TestPlayDirMapsOnlyMoves(t *testing.T) {
	moves := map[int]Direction{actUp: DirUp, actDown: DirDown, actLeft: DirLeft, actRight: DirRight}
	for act, want := range moves {
		d, ok := playDir(act)
		if !ok || d != want {
			t.Errorf("playDir(%d) = (%d,%v), want (%d,true)", act, d, ok, want)
		}
	}
	for _, act := range []int{actNone, actOpen, actQuit, actBack} {
		if _, ok := playDir(act); ok {
			t.Errorf("playDir(%d): not a move, want ok=false", act)
		}
	}
}

// TestPlayModeMovePushBlockedOnLevel1 drives the exact path RunTUI takes on the
// board screen: parse a key action, map it with playDir, apply game.Move.
func TestPlayModeMovePushBlockedOnLevel1(t *testing.T) {
	g := newBuiltInGame(1)
	if g == nil {
		t.Fatal("newBuiltInGame(1): nil")
	}
	initial := g.Rows()
	equalRows(t, []string{initial[7], initial[8]}, []string{"#####$ ###", "#####@####"}, "puzzle 0 rows")

	// Up pushes the box at (5,7) onto free floor (5,6): moves 1, pushes 1.
	d, ok := playDir(actUp)
	if !ok {
		t.Fatal("actUp is not a move")
	}
	if !g.Move(d) {
		t.Fatal("Up blocked, want push")
	}
	if g.Moves != 1 || g.Pushes != 1 {
		t.Errorf("after Up: moves %d pushes %d, want 1 1", g.Moves, g.Pushes)
	}
	rows := g.Rows()
	equalRows(t, rows[6:9], []string{"#####$$###", "#####@ ###", "##### ####"}, "after Up push")

	// Down walks the player back off the pushed box: moves 2, pushes still 1.
	// The box stays at (5,6); row 7 empties, row 8 gets @ back.
	d, ok = playDir(actDown)
	if !ok || !g.Move(d) {
		t.Fatal("Down blocked, want walk back")
	}
	if g.Moves != 2 || g.Pushes != 1 {
		t.Errorf("after Down: moves %d pushes %d, want 2 1", g.Moves, g.Pushes)
	}
	equalRows(t, g.Rows()[6:9], []string{"#####$$###", "#####  ###", "#####@####"}, "after Down")

	// Down again: wall below @ blocks, board and counters unchanged.
	d, _ = playDir(actDown)
	if g.Move(d) {
		t.Error("Down into wall moved, want blocked")
	}
	if g.Moves != 2 || g.Pushes != 1 {
		t.Errorf("after blocked Down: moves %d pushes %d, want 2 1 unchanged", g.Moves, g.Pushes)
	}
	equalRows(t, g.Rows()[6:9], []string{"#####$$###", "#####  ###", "#####@####"}, "after blocked Down")
}
