package solver

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"qwenban/sokoban"
)

// replay plays a solution with the game's own rules and reports whether it
// ends solved — the solver's output is judged the way a person sees it.
func replay(t *testing.T, rows []string, moves string) bool {
	t.Helper()
	b, err := sokoban.New(rows)
	if err != nil {
		t.Fatalf("board: %v", err)
	}
	ms, err := sokoban.ParseMoves(moves)
	if err != nil {
		t.Fatalf("moves %q: %v", moves, err)
	}
	for _, m := range ms {
		b.Move(m)
	}
	return b.Solved()
}

func TestWikiExample(t *testing.T) {
	rows := []string{"#####", "#@$.#", "#####"}
	sol, err := Solve(rows)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if sol.Moves != "R" {
		t.Errorf("moves = %q, want R", sol.Moves)
	}
	if !replay(t, rows, sol.Moves) {
		t.Error("solution does not replay solved")
	}
	if sol.First.Row != 1 || sol.First.Col != 2 || sol.First.Dir.String() != "r" {
		t.Errorf("first push = %+v, want row 1 col 2 right", sol.First)
	}
}

func TestUnsolvableCorner(t *testing.T) {
	// the only box sits in a corner off a goal: dead
	rows := []string{
		"#####",
		"#$  #",
		"#  @#",
		"#  .#",
		"#####",
	}
	_, err := Solve(rows)
	if !errors.Is(err, ErrNoSolution) {
		t.Errorf("Solve error = %v, want ErrNoSolution", err)
	}
}

func TestDeadSquarePrune(t *testing.T) {
	// pushing the box up would put it on a dead square; the only way is right
	rows := []string{
		"#######",
		"#@ $ .#",
		"#     #",
		"#######",
	}
	sol, err := Solve(rows)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if !replay(t, rows, sol.Moves) {
		t.Errorf("solution %q does not replay solved", sol.Moves)
	}
}

func TestPushFromMidPosition(t *testing.T) {
	rows := []string{"#####", "#@$.#", "#####"}
	// play one blocked-then-real move: push right twice? only one push exists
	sol, err := PushFrom(rows)
	if err != nil {
		t.Fatalf("PushFrom: %v", err)
	}
	if sol.Row != 1 || sol.Col != 2 || sol.Dir.String() != "r" {
		t.Errorf("push = %+v", sol)
	}
}

func TestMalformed(t *testing.T) {
	if _, _, err := newSearch(nil); err == nil {
		t.Error("empty rows accepted")
	}
	if _, _, err := newSearch([]string{"##", "#@ #"}); err == nil {
		t.Error("ragged rows accepted")
	}
	if _, _, err := newSearch([]string{"####", "#..#", "####"}); err == nil {
		t.Error("missing player accepted")
	}
	if _, _, err := newSearch([]string{"####", "#@X#", "####"}); err == nil {
		t.Error("bad character accepted")
	}
}

// level1Rows are the first rows of levels/boxoban000.txt (puzzle 0), used to
// check the solver on a real built-in level.
func level1Rows(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile("../levels/boxoban000.txt")
	if err != nil {
		t.Skipf("levels file: %v", err)
	}
	var rows []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "; ") {
			if len(rows) == 10 {
				return rows
			}
			rows = nil
			continue
		}
		if line == "" || len(rows) == 10 {
			continue
		}
		rows = append(rows, line)
	}
	return rows
}

func TestBuiltInLevel1(t *testing.T) {
	rows := level1Rows(t)
	if len(rows) != 10 {
		t.Fatalf("got %d rows", len(rows))
	}
	start := time.Now()
	sol, err := Solve(rows)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if !replay(t, rows, sol.Moves) {
		t.Error("solution does not replay solved")
	}
	t.Logf("level 1 solved in %v, %d moves", time.Since(start), len(sol.Moves))
}

// hardFile is the Boxoban hard set (REFERENCES.md), fetched at test time; the
// test skips when the file is not there.
const hardFile = "/tmp/opencode/qb/hard000.txt"

// firstPuzzles splits a Boxoban file ('; N' headers) into its first n levels.
func firstPuzzles(t *testing.T, path string, n int) [][]string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("no %s: %v", path, err)
	}
	var out [][]string
	var cur []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "; ") {
			if len(cur) == 10 {
				out = append(out, cur)
				cur = nil
			}
			continue
		}
		if line == "" {
			continue
		}
		cur = append(cur, line)
	}
	if len(out) < n {
		t.Fatalf("%s holds %d puzzles, want %d", path, len(out), n)
	}
	return out[:n]
}

// TestHardPuzzles solves the first ten hard puzzles, each in seconds (the
// goal's bar), and replays every solution to "solved".
func TestHardPuzzles(t *testing.T) {
	puzzles := firstPuzzles(t, hardFile, 10)
	for i, rows := range puzzles {
		start := time.Now()
		sol, err := Solve(rows)
		elapsed := time.Since(start)
		if err != nil {
			t.Errorf("hard puzzle %d: %v", i, err)
			continue
		}
		if !replay(t, rows, sol.Moves) {
			t.Errorf("hard puzzle %d: solution does not replay solved", i)
		}
		if elapsed > 30*time.Second {
			t.Errorf("hard puzzle %d took %v", i, elapsed)
		}
		t.Logf("hard %d: %v, %d moves", i, elapsed, len(sol.Moves))
	}
}

// TestUnfilteredPuzzles solves the first ten built-in-set puzzles the same
// way (the local levels/boxoban000.txt holds puzzles 0-99).
func TestUnfilteredPuzzles(t *testing.T) {
	b, err := os.ReadFile("../levels/boxoban000.txt")
	if err != nil {
		t.Skipf("levels file: %v", err)
	}
	var puzzles [][]string
	var cur []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "; ") {
			if len(cur) == 10 {
				puzzles = append(puzzles, cur)
				cur = nil
			}
			continue
		}
		if line == "" {
			continue
		}
		cur = append(cur, line)
	}
	if len(puzzles) < 10 {
		t.Fatalf("got %d puzzles", len(puzzles))
	}
	for i, rows := range puzzles[:10] {
		start := time.Now()
		sol, err := Solve(rows)
		elapsed := time.Since(start)
		if err != nil {
			t.Errorf("unfiltered puzzle %d: %v", i, err)
			continue
		}
		if !replay(t, rows, sol.Moves) {
			t.Errorf("unfiltered puzzle %d: solution does not replay solved", i)
		}
		t.Logf("unfiltered %d: %v, %d moves", i, elapsed, len(sol.Moves))
	}
}
