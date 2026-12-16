package levels

import (
	"fmt"
	"os"
	"strings"
)

// ParseFile reads a standard Sokoban level file (.xsb, .sok, .txt):
// rows of # @ + $ * . and space; levels are separated by blank lines or
// by lines that are not board rows (titles, ";" comments, Boxoban
// "; N" headers). Rows may differ in length and are padded to a
// rectangle. Every level must hold one player, as many boxes as goals,
// and be closed by walls so the player cannot reach its border.
// Errors name the file and the level, one line each.
func ParseFile(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ls := SplitLevels(string(data))
	if len(ls) == 0 {
		return nil, fmt.Errorf("%s: level 1: file holds no levels", path)
	}
	for i, rows := range ls {
		if err := validate(path, i+1, rows); err != nil {
			return nil, err
		}
	}
	return ls, nil
}

// SplitLevels cuts the file text into levels: runs of board rows,
// padded to the widest row of the run.
func SplitLevels(data string) [][]string {
	var out [][]string
	var cur []string
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimRight(line, "\r")
		if isBoardRow(line) {
			cur = append(cur, line)
			continue
		}
		if len(cur) > 0 {
			out = append(out, pad(cur))
			cur = nil
		}
	}
	if len(cur) > 0 {
		out = append(out, pad(cur))
	}
	return out
}

// isBoardRow reports whether the line is a board row: not empty and
// only # @ + $ * . and space.
func isBoardRow(line string) bool {
	if line == "" {
		return false
	}
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '#', '@', '+', '$', '*', '.', ' ':
		default:
			return false
		}
	}
	return true
}

// pad stretches every row to the widest one.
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

// validate checks one level: one player, boxes equal goals, closed by
// walls (flood over the cells that are not "#", boxes included; no
// border cell of the rectangle may be reached).
func validate(path string, n int, rows []string) error {
	h, w := len(rows), len(rows[0])
	player, boxes, goals := -1, 0, 0
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			switch rows[r][c] {
			case '@':
				player = r*w + c
			case '+':
				player = r*w + c
				goals++
			case '$':
				boxes++
			case '*':
				boxes++
				goals++
			case '.':
				goals++
			}
		}
	}
	if player < 0 {
		return fmt.Errorf("%s: level %d: no player", path, n)
	}
	if boxes != goals {
		return fmt.Errorf("%s: level %d: %d boxes, %d goals", path, n, boxes, goals)
	}
	seen := make([]bool, h*w)
	q := []int{player}
	seen[player] = true
	for len(q) > 0 {
		x := q[0]
		q = q[1:]
		r, c := x/w, x%w
		if r == 0 || r == h-1 || c == 0 || c == w-1 {
			return fmt.Errorf("%s: level %d: not closed by walls", path, n)
		}
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			rr, cc := r+d[0], c+d[1]
			if rr < 0 || rr >= h || cc < 0 || cc >= w {
				continue
			}
			y := rr*w + cc
			if rows[rr][cc] != '#' && !seen[y] {
				seen[y] = true
				q = append(q, y)
			}
		}
	}
	return nil
}
