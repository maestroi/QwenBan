package main

import (
	"bytes"
	"strings"
	"testing"

	"qwenban/levels"
	"qwenban/sokoban"
)

// recorded solution for level 1 (puzzle 0 of the pinned Boxoban file),
// found by breadth-first search: 23 moves, 15 pushes.
const level1Solution = "UUUUdddrUUUURdrUlULLLdR"

func TestParseArgsOK(t *testing.T) {
	cases := [][]string{
		{},                 // list
		{"--version"},      // version
		{"--level", "1"},   // start level 1
		{"--level", "100"}, // last level
		{"--headless", "--level", "7", "--moves", "lu"},
		{"--headless", "--level", "7", "--moves", ""},
		{"--level=42"},
	}
	for _, args := range cases {
		if _, err := parseArgs(args); err != nil {
			t.Errorf("parseArgs(%q): %v", args, err)
		}
	}
}

func TestParseArgsErrors(t *testing.T) {
	cases := [][]string{
		{"--level", "0"},
		{"--level", "101"},
		{"--level", "-1"},
		{"--level", "x"},
		{"--bogus"},
		{"foo"},
		{"--headless"},                    // no level
		{"--level", "1", "--moves", "lu"}, // moves without headless
		{"--level"},                       // missing value
	}
	for _, args := range cases {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("parseArgs(%q): want error", args)
		}
	}
}

func TestHeadlessLevel1Start(t *testing.T) {
	// empty moves and "ll" both print the untouched level 1 board: the
	// player at (8,5) is boxed in, so both moves are blocked.
	rows, err := levels.Level(1)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join(rows, "\n") + "\nnot solved\n"
	for _, moves := range []string{"", "ll"} {
		var buf bytes.Buffer
		if err := headlessRun(&buf, 1, moves); err != nil {
			t.Fatalf("moves %q: %v", moves, err)
		}
		if buf.String() != want {
			t.Errorf("moves %q:\n%s\nwant\n%s", moves, buf.String(), want)
		}
	}
}

func TestHeadlessSolved(t *testing.T) {
	var buf bytes.Buffer
	if err := headlessRun(&buf, 1, level1Solution); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.HasSuffix(out, "solved\n") {
		t.Errorf("last line not solved:\n%s", out)
	}
	body := strings.TrimSuffix(strings.TrimSuffix(out, "solved\n"), "\n")
	if n := len(strings.Split(body, "\n")); n != 10 { // 10 board rows
		t.Errorf("got %d board rows, want 10", n)
	}
	// replay with the game logic: the recorded solution is 23 moves, 15
	// pushes, and every box ends on a goal.
	rows, _ := levels.Level(1)
	board, err := sokoban.New(rows)
	if err != nil {
		t.Fatal(err)
	}
	ms, err := sokoban.ParseMoves(level1Solution)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		board.Move(m)
	}
	if board.Moves() != 23 || board.Pushes() != 15 {
		t.Errorf("counters = %d moves %d pushes, want 23/15", board.Moves(), board.Pushes())
	}
	if !board.Solved() {
		t.Error("replay: want solved")
	}
}

func TestHeadlessBadMove(t *testing.T) {
	var buf bytes.Buffer
	if err := headlessRun(&buf, 1, "lx"); err == nil {
		t.Error("bad letter: want error")
	}
	if err := headlessRun(&buf, 1, "U!"); err == nil {
		t.Error("bad letter: want error")
	}
}

func TestHeadlessBlockedMoveDoesNothing(t *testing.T) {
	// level 1: the player at (8,5) has walls left, right and below, so
	// "rr" is blocked and the board equals the start rows.
	rows, _ := levels.Level(1)
	want := strings.Join(rows, "\n") + "\nnot solved\n"
	var buf bytes.Buffer
	if err := headlessRun(&buf, 1, "rr"); err != nil {
		t.Fatal(err)
	}
	if buf.String() != want {
		t.Errorf("blocked move changed the board:\n%s\nwant\n%s", buf.String(), want)
	}
}
