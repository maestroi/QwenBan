package main

import "testing"

// M7 hint ground truth, independent of this program's output:
//   - level 1 (built-in Boxoban 0) board text + the solution
//     UUUUdddrUUUURdrUlULLLdR: an independent Python trace (NOTES.md
//     2026-12-15) puts the first push at row 8, column 6, up, and the next
//     push after that Up at row 7, column 6, up (the position stays solvable).
//   - level 22 (Boxoban 21): the one-key Right push moves the box to row 6,
//     column 9 — a corner off a goal — so no solution exists from there
//     (the same push checks/m7.sh's dead scan finds).
//   - a solved position has no push to give.

func TestM7HintFreshLevel1(t *testing.T) {
	g := newBuiltInGame(1)
	row, col, dir, ok := Hint(g)
	if !ok || row != 8 || col != 6 || dir != DirUp {
		t.Errorf("Hint(fresh level 1) = (%d, %d, %v, %v), want (8, 6, up, true)", row, col, dir, ok)
	}
}

func TestM7HintAfterPushStillLeads(t *testing.T) {
	g := newBuiltInGame(1)
	if !g.Move(DirUp) { // the solution's first push
		t.Fatal("level 1 Up move was not a push")
	}
	row, col, dir, ok := Hint(g)
	if !ok || row != 7 || col != 6 || dir != DirUp {
		t.Errorf("Hint after first Up = (%d, %d, %v, %v), want (7, 6, up, true)", row, col, dir, ok)
	}
}

func TestM7HintDeadPosition(t *testing.T) {
	g := newBuiltInGame(22)
	if !g.Move(DirRight) { // box -> row 6, col 9, corner off goal
		t.Fatal("level 22 Right move was not a push")
	}
	if _, _, _, ok := Hint(g); ok {
		t.Error("Hint(dead position) reported a push; want no solution from here")
	}
}

func TestM7HintSolvedHasNoPush(t *testing.T) {
	g := newBuiltInGame(1)
	dirs := map[rune]Direction{'U': DirUp, 'D': DirDown, 'L': DirLeft, 'R': DirRight,
		'u': DirUp, 'd': DirDown, 'l': DirLeft, 'r': DirRight}
	for _, ch := range "UUUUdddrUUUURdrUlULLLdR" {
		d, okDir := dirs[ch]
		if !okDir {
			t.Fatalf("bad solution char %q", ch)
		}
		if !g.Move(d) {
			t.Fatalf("move %q failed", ch)
		}
	}
	if !g.Solved() {
		t.Fatal("level 1 solution did not solve")
	}
	if _, _, _, ok := Hint(g); ok {
		t.Error("Hint(solved position) reported a push; want none")
	}
}

func TestM7HintFrameMarksBoxAndStatus(t *testing.T) {
	g := newBuiltInGame(1)
	h := &hintState{row: 8, col: 6, dir: DirUp}
	f := playFrameFor(g, h)
	want := "hint: push the box at row 8, column 6 up"
	if !containsLine(f, want) {
		t.Errorf("status %q not in frame %q", want, f)
	}
	// the hinted box (row 8, col 6, a `$` in `#####$ ###`) is marked on the board
	if !containsLine(f, "#####X ###") {
		t.Errorf("board not marked at row 8 col 6: %v", f)
	}
	fd := playFrameFor(g, &hintState{dead: true})
	if !containsLine(fd, "no solution from here: u undo, r restart") {
		t.Errorf("dead status not in frame %v", fd)
	}
	fn := playFrameFor(g, nil)
	for _, line := range fn {
		if len(line) >= 5 && line[:5] == "hint:" {
			t.Errorf("hint status without a hint: %v", fn)
		}
	}
	if containsLine(fn, "#####X ###") {
		t.Errorf("board marked without a hint: %v", fn)
	}
}

func TestM7ParseKeyH(t *testing.T) {
	if act, n := parseKey([]byte("h")); act != actHint || n != 1 {
		t.Errorf("parseKey(h) = (%d, %d), want (actHint, 1)", act, n)
	}
}
