package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qwenban/internal/game"
	"qwenban/internal/levels"
	"qwenban/internal/solver"
)

// writeXsb writes text to a temp .xsb file and returns its path.
func writeXsb(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "l.xsb")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestParseFileFlag checks --file selects the replayed level and needs
// --headless; a bad file or level is a one-line error.
func TestParseFileFlag(t *testing.T) {
	path := writeXsb(t, "#####\n#@$.#\n#####\n")
	o, err := parseFlags([]string{"--headless", "--file", path, "--level", "1", "--moves", "R"})
	if err != nil || o.file != path || o.level != 1 || o.moves != "R" {
		t.Fatalf("file flag: %v %v", o, err)
	}
	for _, bad := range [][]string{
		{"--file", path},
		{"--headless", "--file", path, "--moves", "R"},
		{"--headless", "--file", "/nonexistent.xsb", "--level", "1", "--moves", "R"},
		{"--headless", "--file", path, "--level", "2", "--moves", "R"},
	} {
		if _, err := parseFlags(bad); err == nil {
			t.Fatalf("%v should fail", bad)
		}
	}
	// Positional arguments are collected, not rejected.
	o, err = parseFlags([]string{"l.xsb"})
	if err != nil || len(o.files) != 1 || o.files[0] != "l.xsb" {
		t.Fatalf("positional: %v %v", o, err)
	}
	if _, err := parseFlags([]string{"-x"}); err == nil {
		t.Fatal("-x should be an unknown flag")
	}
}

// TestSolveFirst checks the solver's answer for the Wiki example and
// the dead position.
func TestSolveFirst(t *testing.T) {
	path := writeXsb(t, "#####\n#@$.#\n#####\n")
	fl, err := levels.ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	moves, err := solveFirst(fl)
	if err != nil || moves != "R" {
		t.Fatalf("got %q %v, want R", moves, err)
	}
	dead := writeXsb(t, "#######\n#$@   #\n#    .#\n#     #\n#######\n")
	fl, err = levels.ParseFile(dead)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := solveFirst(fl); !errors.Is(err, solver.ErrNoSolution) {
		t.Fatalf("dead level: %v, want ErrNoSolution", err)
	}
}

// TestHeadlessFileReplay runs the headless path on a file's level: the
// Wiki example solves with one push.
func TestHeadlessFileReplay(t *testing.T) {
	path := writeXsb(t, "#####\n#@$.#\n#####\n")
	out, err := captureStdout(t, func() error {
		return runHeadless(options{level: 1, headless: true, moves: "R", movesSet: true, file: path})
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out, "solved\n") {
		t.Fatalf("file replay did not solve:\n%s", out)
	}
}

// TestHintMarksFirstPush checks the hint from a fresh level: the box to
// push is marked on the board and named in the status line.
func TestHintMarksFirstPush(t *testing.T) {
	u := &ui{mode: modeLevel, g: game.New([]string{"#####", "#@$.#", "#####"}), hintBox: -1}
	u.hint()
	if u.hintDead {
		t.Fatal("fresh solvable level marked dead")
	}
	// The box stands at row 2, column 3 and is pushed right.
	if u.hintBox != 1*5+2 {
		t.Fatalf("hintBox %d, want square of row 2 col 3", u.hintBox)
	}
	if u.hintDir != game.Right {
		t.Fatalf("hintDir %v, want right", u.hintDir)
	}
	lines := u.levelLines()
	if !strings.Contains(lines[1], "&") {
		t.Fatalf("board does not mark the hinted box:\n%s", strings.Join(lines, "\n"))
	}
	want := "hint: push the box at row 2, column 3 right"
	if !contains(lines, want) {
		t.Fatalf("status lines %q, want %q", lines, want)
	}
	// A move clears the hint.
	u.move(game.Right)
	if u.hintBox != -1 || u.hintDead {
		t.Fatal("move did not clear the hint")
	}
}

// TestHintAfterWrongPush still leads to a solution after a wrong push,
// and a dead position shows the dead-end message.
func TestHintAfterWrongPush(t *testing.T) {
	// The box starts left of the goal; the player pushes it right, the
	// wrong way is up against... instead: push it right past nothing —
	// the reliable wrong push: the box stands left of the goal in an
	// open room; pushing it right is CORRECT, so push it left is
	// impossible. Use the corner-approach level from the solver tests:
	// the player can push the box right (wrong, goal is up-left) and
	// the hint must still find the way back.
	rows := []string{"##########",
		"#@       #",
		"#  . $   #",
		"##########"}
	u := &ui{mode: modeLevel, g: game.New(rows), hintBox: -1}
	for _, d := range []game.Dir{game.Right, game.Right, game.Right, game.Down, game.Right} {
		u.move(d) // walk, come down, push the box right (away from the goal)
	}
	if u.g.Pushes() != 1 {
		t.Fatalf("pushes %d, want 1 (the wrong push)", u.g.Pushes())
	}
	u.hint()
	if u.hintDead {
		t.Fatal("position after a wrong push marked dead although a solution exists")
	}
	if u.hintBox < 0 {
		t.Fatal("no hint after a wrong push")
	}
	// Replaying the hint's push sequence must solve the level: walk the
	// hint's direction repeatedly is not enough — instead solve from the
	// hinted position with the solver and replay its moves.
	b := u.g.Board()
	_, moves, err := solver.Solve(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range strings.ToLower(moves) {
		d, _ := moveDir(ch)
		u.move(d)
	}
	if !u.g.Solved() {
		t.Fatal("hinted position does not finish the level")
	}

	// The reliable dead position: box in the corner, no solution.
	dead := &ui{mode: modeLevel, g: game.New([]string{"#######", "#$@   #", "#    .#", "#     #", "#######"}), hintBox: -1}
	dead.hint()
	if !dead.hintDead {
		t.Fatal("corner box not marked dead")
	}
	lines := dead.levelLines()
	want := "no solution from here: u undo, r restart"
	if !contains(lines, want) {
		t.Fatalf("lines %q, want %q", lines, want)
	}
}

// TestFileListLines checks a file's list is titled by the file name,
// numbered from 1, marks solved levels and shows the best result.
func TestFileListLines(t *testing.T) {
	u := &ui{mode: modeList, selected: 1, title: "l.xsb",
		file: [][]string{{"#####", "#@$.#", "#####"}, {"#####", "#@$.#", "#####"}},
		best: map[int]int{1: 63},
	}
	lines := u.listLines()
	if !strings.Contains(lines[0], "l.xsb") || !strings.Contains(lines[0], "levels 1-2") {
		t.Fatalf("title %q", lines[0])
	}
	if !strings.Contains(lines[2], "✓") {
		t.Fatalf("solved level not marked:\n%s", strings.Join(lines, "\n"))
	}
	if !contains(lines, "best 63 moves") {
		t.Fatalf("best result missing:\n%s", strings.Join(lines, "\n"))
	}
}

func contains(lines []string, want string) bool {
	for _, l := range lines {
		if l == want {
			return true
		}
	}
	return false
}
