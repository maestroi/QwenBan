package main

import (
	"fmt"
	"os"
	"strings"
)

// boardChars are the characters a line must consist of to count as a row of
// a level (Sokoban Wiki level format): '#' wall, '@' player, '+' player on
// goal, '$' box, '*' box on goal, '.' goal, space floor.
const boardChars = "#@$*+. "

// isBoardRow reports whether line is a row of a level: non-empty, every
// character a board character, and at least one cell (a line that is only
// spaces is as good as blank). Lines that are not board rows — titles,
// "; comments, blank runs — separate levels.
func isBoardRow(line string) bool {
	if line == "" {
		return false
	}
	hasCell := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if !strings.ContainsRune(boardChars, rune(c)) {
			return false
		}
		if c != ' ' {
			hasCell = true
		}
	}
	return hasCell
}

// ParseLevelFile reads a standard Sokoban level file (.xsb, .sok, .txt):
// levels are rows of board characters, split by blank lines or by lines
// that are not board rows (titles, "; comments, as in a Boxoban file's
// "; N" headers). Rows may differ in length; shorter rows are padded with
// spaces. Every level must hold exactly one player, the same number of
// boxes and goals, and be closed by walls so the player cannot reach the
// board's border. Each error is one line naming the file and the level; a
// file with no level in it names the file alone.
func ParseLevelFile(path string) ([]Board, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	var (
		levels []Board
		cur    []string
	)
	flush := func() error {
		if len(cur) == 0 {
			return nil // header before any rows (start of file) or a blank run
		}
		b, err := parseLevelRows(path, len(levels)+1, cur)
		cur = nil
		if err != nil {
			return err
		}
		levels = append(levels, b)
		return nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if isBoardRow(line) {
			cur = append(cur, line)
			continue
		}
		if err := flush(); err != nil {
			return nil, err
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if len(levels) == 0 {
		return nil, fmt.Errorf("%s: no levels in file", path)
	}
	return levels, nil
}

// parseLevelRows validates one level's rows: ragged rows are padded to the
// widest, the board must parse, boxes and goals must match in count, and
// the level must be closed by walls.
func parseLevelRows(path string, n int, rows []string) (Board, error) {
	w := 0
	for _, r := range rows {
		if len(r) > w {
			w = len(r)
		}
	}
	padded := make([]string, len(rows))
	for i, r := range rows {
		padded[i] = r + strings.Repeat(" ", w-len(r))
	}
	b, err := Parse(padded)
	if err != nil {
		return b, fmt.Errorf("%s level %d: %v", path, n, err)
	}
	goals := 0
	for _, g := range b.goals {
		if g {
			goals++
		}
	}
	if len(b.boxes) != goals {
		return b, fmt.Errorf("%s level %d: %d boxes, %d goals", path, n, len(b.boxes), goals)
	}
	if !closedByWalls(b) {
		return b, fmt.Errorf("%s level %d: not closed by walls", path, n)
	}
	return b, nil
}

// closedByWalls reports whether the player, walking through floors (boxes
// aside), can never reach the board's border: a flood fill from the player
// over non-wall cells must stay inside.
func closedByWalls(b Board) bool {
	seen := make([]bool, b.w*b.h)
	stack := [][2]int{{b.px, b.py}}
	seen[b.py*b.w+b.px] = true
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := p[0], p[1]
		if x == 0 || y == 0 || x == b.w-1 || y == b.h-1 {
			return false // the player can reach the border
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= b.w || ny >= b.h {
				continue
			}
			i := ny*b.w + nx
			if seen[i] || b.grid[i] == '#' {
				continue
			}
			seen[i] = true
			stack = append(stack, [2]int{nx, ny})
		}
	}
	return true
}
