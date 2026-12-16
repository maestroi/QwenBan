package solver

import (
	"os"
	"strings"
	"testing"
	"time"

	"qwenban/game"
)

// firstPuzzles reads the first count puzzles of a Boxoban file.
func firstPuzzles(t *testing.T, path string, count int) [][]string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var out [][]string
	var cur []string
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, ";") {
			if len(cur) == 10 {
				out = append(out, cur)
				cur = nil
				if len(out) == count {
					return out
				}
			}
			continue
		}
		if len(line) > 0 && len(cur) < 10 {
			cur = append(cur, line)
		}
	}
	if len(cur) == 10 {
		out = append(out, cur)
	}
	if len(out) < count {
		t.Fatalf("%s: only %d puzzles", path, len(out))
	}
	return out
}

func TestBenchFirst10(t *testing.T) {
	sets := []string{"../levels/data/000.txt", "/tmp/opencode/hard000.txt"}
	for _, path := range sets {
		if _, err := os.Stat(path); err != nil {
			t.Logf("skip %s: %v", path, err)
			continue
		}
		for i, rows := range firstPuzzles(t, path, 10) {
			start := time.Now()
			v, err := NewBoard(rows)
			if err != nil {
				t.Fatalf("%s puzzle %d: %v", path, i, err)
			}
			steps, ok := Solve(v)
			elapsed := time.Since(start)
			if !ok {
				t.Fatalf("%s puzzle %d: unsolvable", path, i)
			}
			letters := Letters(steps)
			st, err := game.NewState(rows)
			if err != nil {
				t.Fatalf("%s puzzle %d: %v", path, i, err)
			}
			ds, err := game.ParseMoves(letters)
			if err != nil {
				t.Fatalf("%s puzzle %d: %v", path, i, err)
			}
			for _, d := range ds {
				st.Move(d)
			}
			if !st.Solved() {
				t.Fatalf("%s puzzle %d: replay did not solve", path, i)
			}
			t.Logf("%s puzzle %d: %d moves, %v", path, i, len(ds), elapsed.Round(time.Millisecond))
			if elapsed > 5*time.Second {
				t.Fatalf("%s puzzle %d: %v exceeds 5s", path, i, elapsed)
			}
		}
	}
}
