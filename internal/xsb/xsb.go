// Package xsb reads standard Sokoban level files (.xsb, .sok and .txt per
// the Sokoban Wiki): a level is a run of consecutive board-row lines; blank
// lines and lines that are not board rows (titles, `; N` comments) separate
// levels. Rows may differ in length and are padded to the widest row of
// their level with floor.
package xsb

import (
	"fmt"
	"os"
	"strings"

	"qwenban/internal/game"
)

// Level is one level parsed from a file: its rows, padded to the widest row.
type Level struct {
	Rows []string
}

// Parse reads the file and returns its levels, in file order. It errors
// when the file cannot be read or holds no level.
func Parse(path string) ([]Level, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var (
		levels []Level
		rows   []string
	)
	flush := func() {
		if len(rows) > 0 {
			levels = append(levels, Level{Rows: pad(rows)})
			rows = nil
		}
	}
	for _, ln := range strings.Split(string(data), "\n") {
		ln = strings.TrimRight(ln, "\r")
		if !boardRow(ln) {
			flush()
			continue
		}
		rows = append(rows, ln)
	}
	flush()
	if len(levels) == 0 {
		return nil, fmt.Errorf("%s: no levels in file", path)
	}
	return levels, nil
}

// boardRow reports whether the line is a board row: not blank and made only
// of the Sokoban characters.
func boardRow(ln string) bool {
	if strings.TrimSpace(ln) == "" {
		return false
	}
	for i := 0; i < len(ln); i++ {
		switch ln[i] {
		case '#', '@', '+', '$', '*', '.', ' ':
		default:
			return false
		}
	}
	return true
}

func pad(rows []string) []string {
	w := 0
	for _, r := range rows {
		if len(r) > w {
			w = len(r)
		}
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r + strings.Repeat(" ", w-len(r))
	}
	return out
}

// BoxesGoals counts the boxes and goals of the level.
func (l Level) BoxesGoals() (boxes, goals int) {
	for _, r := range l.Rows {
		for i := 0; i < len(r); i++ {
			switch r[i] {
			case '$':
				boxes++
			case '*':
				boxes++
				goals++
			case '.':
				goals++
			case '+':
				goals++
			}
		}
	}
	return boxes, goals
}

// Validate checks the level the way qwenban play needs it: the board loads
// (a player is present), the player cannot reach the board's border — the
// level is closed by walls — and the number of boxes and goals is equal. n
// is the 1-based level number used in the error message.
func Validate(path string, n int, l Level) error {
	b, err := game.Load(l.Rows)
	if err != nil {
		return fmt.Errorf("%s: level %d: %v", path, n, err)
	}
	p := b.Pos()
	// Flood from the player over the non-wall squares: reaching a square on
	// the grid's border means the player can walk out, so the level is not
	// closed by walls.
	seen := make([]bool, p.H*p.W)
	seen[p.PR*p.W+p.PC] = true
	queue := []int{p.PR*p.W + p.PC}
	for len(queue) > 0 {
		y := queue[0]
		queue = queue[1:]
		if y/p.W == 0 || y/p.W == p.H-1 || y%p.W == 0 || y%p.W == p.W-1 {
			return fmt.Errorf("%s: level %d is not closed by walls", path, n)
		}
		y, x := y/p.W, y%p.W
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			r, c := y+d[0], x+d[1]
			if r < 0 || r >= p.H || c < 0 || c >= p.W {
				continue
			}
			i := r*p.W + c
			if seen[i] || p.Walls[i] {
				continue
			}
			seen[i] = true
			queue = append(queue, i)
		}
	}
	boxes, goals := l.BoxesGoals()
	if boxes != goals {
		return fmt.Errorf("%s: level %d has %d boxes and %d goals", path, n, boxes, goals)
	}
	return nil
}
