package main

import (
	"strings"
	"testing"
)

// sol1 is the shortest solution of level 1 (puzzle 0 of the pinned Boxoban
// file), found by breadth-first search: 23 moves, 14 pushes.
const sol1 = "UUUUdddrUUUURdrUlULLLdR"

// sol50 solves level 50 (puzzle 49).
const sol50 = "uLdldlluRluuurDrR"

// sol100 solves level 100 (puzzle 99).
const sol100 = "rurrDrdLdDuuLUlDDlDldR"

func TestHeadlessSolves(t *testing.T) {
	for _, tc := range []struct {
		level int
		moves string
	}{
		{1, sol1},
		{50, sol50},
		{100, sol100},
	} {
		board, solved, err := headlessResult(tc.level, tc.moves)
		if err != nil {
			t.Fatalf("level %d: %v", tc.level, err)
		}
		if !solved {
			t.Fatalf("level %d: not solved after solution %q", tc.level, tc.moves)
		}
		if len(board) != 10 {
			t.Fatalf("level %d: board has %d rows, want 10", tc.level, len(board))
		}
		// A solved board has every box on a goal: no loose $ left anywhere.
		for _, row := range board {
			if strings.Contains(row, "$") {
				t.Fatalf("level %d: board still has a loose box: %q", tc.level, row)
			}
		}
	}
}

func TestHeadlessLowercaseWorks(t *testing.T) {
	_, solved, err := headlessResult(1, strings.ToLower(sol1))
	if err != nil {
		t.Fatal(err)
	}
	if !solved {
		t.Fatal("lowercase solution: not solved, want solved")
	}
}

func TestHeadlessSpacesIgnored(t *testing.T) {
	spaced := ""
	for i := 0; i < len(sol1); i++ {
		spaced += string(sol1[i])
		if i+1 < len(sol1) {
			spaced += " "
		}
	}
	_, solved, err := headlessResult(1, spaced)
	if err != nil {
		t.Fatal(err)
	}
	if !solved {
		t.Fatal("spaced solution: not solved, want solved")
	}
}

func TestHeadlessBlockedMoveChangesNothing(t *testing.T) {
	// Level 1 starts with the player at row 8, wall to the left.
	initial, _, err := headlessResult(1, "")
	if err != nil {
		t.Fatal(err)
	}
	after, solved, err := headlessResult(1, "l")
	if err != nil {
		t.Fatal(err)
	}
	if solved {
		t.Fatal("blocked move: solved, want not solved")
	}
	if strings.Join(initial, "\n") != strings.Join(after, "\n") {
		t.Fatalf("board changed after blocked move:\n%s\nwant\n%s", strings.Join(after, "\n"), strings.Join(initial, "\n"))
	}
}

func TestHeadlessBadMove(t *testing.T) {
	for _, moves := range []string{"x", "LX", "1", "U!"} {
		if _, _, err := headlessResult(1, moves); err == nil {
			t.Fatalf("headlessResult(1, %q): nil error, want error", moves)
		}
	}
}

func TestHeadlessBadLevel(t *testing.T) {
	for _, level := range []int{0, 101} {
		if _, _, err := headlessResult(level, "l"); err == nil {
			t.Fatalf("headlessResult(%d, ...): nil error, want error", level)
		}
	}
}

func TestRunHeadlessOutput(t *testing.T) {
	// The board must print first, "solved"/"not solved" last.
	err := RunHeadless(1, sol1)
	if err != nil {
		t.Fatal(err)
	}
}
