package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

// isBoardRow reports the GOAL's board-row test: every character in "# .$*@+ ".
// Lines failing it (titles, "; N" comments) separate levels, never board rows.
func isBoardRow(line string) bool {
	for _, c := range line {
		if !strings.ContainsRune("#.$*@+ ", c) {
			return false
		}
	}
	return len(line) > 0
}

// TestParseLevelsSkipsHeaderRows asserts GOAL's level-file rule on the
// Boxoban shape: "; N" comment rows and title rows are separators, not board
// rows. Ground truth: the pinned levels/000.txt itself — its first level must
// parse to exactly the 10 board rows the m4/m6 awk split extracts for puzzle 0.
func TestParseLevelsSkipsHeaderRows(t *testing.T) {
	got, err := ParseLevels("levels/000.txt")
	if err != nil {
		t.Fatalf("ParseLevels(levels/000.txt): %v", err)
	}
	if len(got) == 0 {
		t.Fatal("ParseLevels(levels/000.txt): no levels")
	}
	first := got[0]
	for _, line := range strings.Split(first, "\n") {
		if !isBoardRow(line) {
			t.Fatalf("first level contains non-board row %q (header/title rows must be skipped)", line)
		}
	}
	if n := len(strings.Split(first, "\n")); n != 10 {
		t.Errorf("first level has %d rows, want 10 (the puzzle-0 board)", n)
	}
	if !strings.Contains(first, "@") || !strings.Contains(first, "$") {
		t.Errorf("first level lost its player/box: %q", first)
	}
}

// replaySolved replays moves through the real rules engine (NewGame+Move,
// case folded) and reports whether the level ends Solved — ground truth
// independent of the solver's own search.
func replaySolved(t *testing.T, text, moves string) {
	t.Helper()
	g, err := NewGame(text)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	for _, c := range strings.ToLower(moves) {
		d, ok := dirFromRune(c)
		if !ok {
			t.Fatalf("invalid move %q in %q", c, moves)
		}
		if !g.Move(d) {
			t.Errorf("replay: Move(%q) blocked while replaying %q", c, moves)
		}
	}
	if !g.Solved() {
		t.Errorf("replaying %q did not solve the level; board:\n%s", moves, strings.Join(g.Rows(), "\n"))
	}
}

var lurdLine = regexp.MustCompile(`^[uUlLdDrR]+$`)

// TestSolveFirstLevelOfHeaderedFile: solve on a "; N"-headered two-level file
// prints exactly ONE line — the first level's solution — and that solution
// replays to solved through the game. The second level (also solvable) must
// not add a line: GOAL says solve reads one level from the file.
func TestSolveFirstLevelOfHeaderedFile(t *testing.T) {
	p := writeXSB(t, "; 0\n#######\n#@ $ .#\n#######\n\n; 1\n#####\n#@$.#\n#####\n")
	var out, errOut bytes.Buffer
	if rc := run([]string{"solve", p}, &out, &errOut); rc != 0 {
		t.Fatalf("solve exit %d, want 0 (stderr: %s)", rc, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("solve printed %d lines %q, want exactly 1 (first level only)", len(lines), out.String())
	}
	if !lurdLine.MatchString(lines[0]) {
		t.Errorf("solve printed %q, want one line of lurd letters", lines[0])
	}
	replaySolved(t, "#######\n#@ $ .#\n#######", lines[0])
}

// TestSolveLevelsFileFirstLevel is the filed bug's exact scenario:
// ./qwenban solve levels/000.txt (the "; 0"-headered 100-puzzle Boxoban file)
// must print one line of lurd letters whose replay solves the first board.
// Ground truth: the first board is known solvable — UUUUdddrUUUURdrUlULLLdR
// (23 moves) was proven by --headless and an independent Python trace.
func TestSolveLevelsFileFirstLevel(t *testing.T) {
	var out, errOut bytes.Buffer
	if rc := run([]string{"solve", "levels/000.txt"}, &out, &errOut); rc != 0 {
		t.Fatalf("solve levels/000.txt exit %d, want 0 (stderr: %s)", rc, errOut.String())
	}
	got := strings.TrimSpace(out.String())
	if !lurdLine.MatchString(got) {
		t.Fatalf("solve printed %q, want one line of lurd letters", got)
	}
	if n := len(strings.Split(got, "\n")); n != 1 {
		t.Fatalf("solve printed %d lines, want exactly 1 (first level only)", n)
	}
	levels, err := ParseLevels("levels/000.txt")
	if err != nil {
		t.Fatalf("ParseLevels: %v", err)
	}
	replaySolved(t, levels[0], got)
}
