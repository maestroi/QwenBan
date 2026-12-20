// Package xsb reads standard Sokoban level files (.xsb, .sok, .txt): rows of
// the characters '#' wall, '@' player, '+' player on goal, '$' box, '*' box
// on goal, '.' goal, space floor; levels are separated by blank lines or by
// lines that are not board rows (titles, comments starting with ';'). Rows
// may differ in length (they are padded with spaces). Every level must hold
// one player, equal numbers of boxes and goals, and be closed by walls so the
// player cannot reach the level's border.
package xsb

import (
	"fmt"
	"os"
	"strings"
)

// File is a parsed level file: the path as given and the levels' rows.
type File struct {
	Path   string
	Levels [][]string
}

// Parse reads path and validates every level. Errors are one line naming the
// file (and the level when one is meant): no levels, a level without a
// player, unequal boxes and goals, or a level not closed by walls.
func Parse(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	f := &File{Path: path}
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			f.Levels = append(f.Levels, pad(cur))
			cur = nil
		}
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if isBoardRow(line) {
			cur = append(cur, line)
			continue
		}
		flush() // blank line, title, comment: level boundary
	}
	flush()
	if len(f.Levels) == 0 {
		return nil, fmt.Errorf("%s: no levels", path)
	}
	for i, rows := range f.Levels {
		if err := validate(path, i+1, rows); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// isBoardRow reports whether line is a row of board characters (and not
// blank): board rows are made only of '#', '@', '+', '$', '*', '.', space,
// and hold at least one of them. A whitespace-only line counts as blank.
func isBoardRow(line string) bool {
	if strings.TrimSpace(line) == "" {
		return false
	}
	for _, ch := range line {
		switch ch {
		case '#', '@', '+', '$', '*', '.', ' ':
		default:
			return false
		}
	}
	return true
}

// pad makes rows equal width, padding with spaces on the right.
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

// validate checks one level: one player, boxes == goals, closed by walls.
func validate(path string, n int, rows []string) error {
	player := -1
	w := len(rows[0])
	h := len(rows)
	boxes, goals := 0, 0
	for r, row := range rows {
		for c, ch := range row {
			i := r*w + c
			switch ch {
			case '$':
				boxes++
			case '*':
				boxes++
				goals++
			case '.':
				goals++
			case '@':
				if player >= 0 {
					return fmt.Errorf("%s: level %d: more than one player", path, n)
				}
				player = i
			case '+':
				if player >= 0 {
					return fmt.Errorf("%s: level %d: more than one player", path, n)
				}
				player = i
				goals++
			case '#', ' ':
			default:
				return fmt.Errorf("%s: level %d: invalid character %q", path, n, ch)
			}
		}
	}
	if player < 0 {
		return fmt.Errorf("%s: level %d: no player", path, n)
	}
	if boxes != goals {
		return fmt.Errorf("%s: level %d: %d boxes, %d goals", path, n, boxes, goals)
	}
	// closed by walls: the player cannot walk (through floors) to the border
	seen := make([]bool, h*w)
	seen[player] = true
	queue := []int{player}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		pr, pc := p/w, p%w
		if pr == 0 || pr == h-1 || pc == 0 || pc == w-1 {
			return fmt.Errorf("%s: level %d: not closed by walls", path, n)
		}
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			r, c := pr+d[0], pc+d[1]
			if r < 0 || r >= h || c < 0 || c >= w {
				continue
			}
			i := r*w + c
			if seen[i] || rows[r][c] == '#' {
				continue
			}
			seen[i] = true
			queue = append(queue, i)
		}
	}
	return nil
}
