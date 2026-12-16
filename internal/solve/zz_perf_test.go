package solve

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"qwenban/internal/game"
)

func TestZZPerf(t *testing.T) {
	for _, dir := range []string{"/tmp/opencode/boxoban/hard100", "/tmp/opencode/boxoban/unf100"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.xsb"))
		worst := time.Duration(0)
		worstName := ""
		bad := 0
		for _, f := range files {
			data, _ := os.ReadFile(f)
			rows := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
			start := time.Now()
			res, ok := SolveBoard(mustLoad(t, rows).Pos())
			el := time.Since(start)
			if el > worst {
				worst, worstName = el, filepath.Base(f)
			}
			if !ok || !replayQuiet(rows, res.Moves) {
				t.Errorf("%s: ok=%v replay=%v", f, ok, replayQuiet(rows, res.Moves))
				bad++
			}
		}
		t.Logf("%s: %d puzzles, worst %s (%s), failures %d", dir, len(files), worst.Round(time.Millisecond), worstName, bad)
	}
}

func replayQuiet(rows []string, moves string) bool {
	b, err := game.Load(rows)
	if err != nil {
		return false
	}
	for i := 0; i < len(moves); i++ {
		d, _ := game.DirOf(moves[i])
		b.Move(d)
	}
	return b.Solved()
}
