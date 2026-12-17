package solver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"qwenban/game"
	"qwenban/sokfile"
)

const wiki = `#####
#@$.#
#####`

// replay applies moves with the game rules and returns the final state.
func replay(t *testing.T, lv game.Level, moves string) *game.State {
	t.Helper()
	st := game.NewState(lv)
	for i := 0; i < len(moves); i++ {
		d, ok := game.DirFromLetter(moves[i])
		if !ok {
			t.Fatalf("move %d: bad letter %q", i, moves[i])
		}
		if !st.Move(d) {
			t.Fatalf("move %d %q blocked", i, moves[i])
		}
	}
	return st
}

func loadFixtures(t *testing.T, pattern string) []game.Level {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "testdata", pattern))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Skipf("no testdata for %s", pattern)
	}
	var out []game.Level
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		lv, err := sokfile.ParseFirst(string(data))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out = append(out, lv)
	}
	return out
}

func TestSolveWikiExample(t *testing.T) {
	lv, err := game.ParseLevel(wiki)
	if err != nil {
		t.Fatal(err)
	}
	sol, ok := Solve(lv)
	if !ok {
		t.Fatal("no solution for the Wiki example")
	}
	if sol != "R" {
		t.Errorf("solution %q, want R", sol)
	}
	if !replay(t, lv, sol).Solved() {
		t.Error("replay did not solve")
	}
}

func TestSolveUnsolvableBoxWalledIn(t *testing.T) {
	lv, err := game.ParseLevel("####\n#$ #\n#@.#\n####")
	if err != nil {
		t.Fatal(err)
	}
	if sol, ok := Solve(lv); ok {
		t.Errorf("solvable position reported unsolved with %q", sol)
	}
}

func TestFirstPushNamesTheBoxAndDirection(t *testing.T) {
	lv, err := game.ParseLevel(wiki)
	if err != nil {
		t.Fatal(err)
	}
	box, dir, ok := FirstPush(lv, lv.Boxes(), lv.Player())
	if !ok {
		t.Fatal("FirstPush: no solution")
	}
	if box != 1*lv.W+2 { // row 2, column 3 (1-based)
		t.Errorf("box cell %d, want %d", box, 1*lv.W+2)
	}
	if dir != game.Right {
		t.Errorf("dir %v, want Right", dir)
	}
}

func TestUnfilteredPuzzleZeroSolvesAndReplays(t *testing.T) {
	lvs := loadFixtures(t, "unfiltered-p0.xsb")
	lv := lvs[0]
	start := time.Now()
	sol, ok := Solve(lv)
	elapsed := time.Since(start)
	if !ok {
		t.Fatal("no solution for unfiltered puzzle 0")
	}
	t.Logf("puzzle 0 solved in %v with %d moves", elapsed, len(sol))
	if !strings.ContainsAny(sol, "LU") {
		t.Error("solution has no push letter")
	}
	st := replay(t, lv, sol)
	if !st.Solved() {
		t.Error("replay did not solve")
	}
}

// TestHintLoopLeadsToWin presses the hint push by push: every FirstPush
// is walked and pushed on the game state until the level is solved.
func TestHintLoopLeadsToWin(t *testing.T) {
	lvs := loadFixtures(t, "unfiltered-p0.xsb")
	lv := lvs[0]
	st := game.NewState(lv)
	w := lv.W
	for i := 0; i < 100; i++ {
		if st.Solved() {
			return
		}
		box, dir, ok := FirstPush(lv, st.Boxes(), st.Player())
		if !ok {
			t.Fatalf("hint %d: no solution from here", i)
		}
		// walk to the square behind the box (BFS over walls and boxes)
		behind := box - ([...]int{-w, w, -1, 1}[dir])
		path := bfsWalk(lv, st.Player(), behind, st.Boxes())
		if path == nil {
			t.Fatalf("hint %d: no walk to the push square", i)
		}
		for _, d := range path {
			if !st.Move(d) {
				t.Fatalf("hint %d: walk step blocked", i)
			}
		}
		if !st.Move(dir) {
			t.Fatalf("hint %d: push blocked", i)
		}
	}
	t.Fatal("not solved in 100 hints")
}

// bfsWalk returns the directions from start to goal over walls and
// boxes, or nil when there is no path.
func bfsWalk(lv game.Level, start, goal int, boxes []int) []game.Dir {
	if start == goal {
		return []game.Dir{}
	}
	w, h := lv.W, lv.H
	boxSet := make([]bool, w*h)
	for _, b := range boxes {
		boxSet[b] = true
	}
	prev := make([]int, w*h)
	dir := make([]game.Dir, w*h)
	for i := range prev {
		prev[i] = -1
	}
	prev[start] = start
	queue := []int{start}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if c == goal {
			var out []game.Dir
			for cur := goal; prev[cur] != cur; cur = prev[cur] {
				out = append(out, dir[cur])
			}
			for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
				out[i], out[j] = out[j], out[i]
			}
			return out
		}
		y, x := c/w, c%w
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			ny, nx := y+d[0], x+d[1]
			if ny < 0 || ny >= h || nx < 0 || nx >= w {
				continue
			}
			n := ny*w + nx
			if lv.IsWall(n) || boxSet[n] || prev[n] >= 0 {
				continue
			}
			prev[n] = c
			var dd game.Dir
			switch d[0] {
			case -1:
				dd = game.Up
			case 1:
				dd = game.Down
			default:
				if d[1] == -1 {
					dd = game.Left
				} else {
					dd = game.Right
				}
			}
			dir[n] = dd
			queue = append(queue, n)
		}
	}
	return nil
}

// TestHardSetTimed solves the committed hard fixtures and reports the
// time of each; it runs only with QB_BENCH=1 so the default `go test`
// stays fast (checks/g2m3.sh is the acceptance gate for the hard set).
func TestHardSetTimed(t *testing.T) {
	if os.Getenv("QB_BENCH") == "" {
		t.Skip("set QB_BENCH=1 to solve the hard fixtures")
	}
	files, err := filepath.Glob(filepath.Join("..", "testdata", "hard-p*.xsb"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Skip("no hard fixtures")
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		lv, err := sokfile.ParseFirst(string(data))
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		sol, ok := Solve(lv)
		elapsed := time.Since(start)
		if !ok {
			t.Errorf("%s: no solution in %v", f, elapsed)
			continue
		}
		if !replay(t, lv, sol).Solved() {
			t.Errorf("%s: replay did not solve", f)
		}
		t.Logf("%s: %v", f, elapsed)
	}
}
