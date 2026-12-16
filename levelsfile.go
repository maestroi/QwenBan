package main

import (
	"fmt"
	"os"
	"strings"
)

// isBoardChar reports whether c is one of the Sokoban characters a level
// row may hold: # wall, @ player, + player on goal, $ box, * box on goal,
// . goal, space floor (Sokoban Wiki level format).
func isBoardChar(c byte) bool {
	return strings.IndexByte("#@+*$ .", c) >= 0
}

// isBoardRow reports whether a line can be part of a level: it holds only
// board characters and is not blank (a run of spaces is treated like a
// blank separator line, as levels are split by blank lines).
func isBoardRow(line string) bool {
	if line == "" {
		return false
	}
	for i := 0; i < len(line); i++ {
		if !isBoardChar(line[i]) {
			return false
		}
	}
	return strings.Trim(line, " ") != ""
}

// ParseLevelFile reads a standard Sokoban level file (.xsb, .sok, .txt)
// into its levels. Levels are runs of consecutive board rows, split by
// blank lines, titles, comments ("; ...") and the Boxoban "; N" headers;
// rows may differ in length and are padded with '#' to the widest row.
// Every level must hold exactly one player, the same number of boxes and
// goals, and be closed by walls (the player cannot reach the border);
// errors name the file and the level. A file with no level is an error.
func ParseLevelFile(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var groups [][]string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			groups = append(groups, cur)
			cur = nil
		}
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if isBoardRow(line) {
			cur = append(cur, line)
		} else {
			flush()
		}
	}
	flush()
	if len(groups) == 0 {
		return nil, fmt.Errorf("%s: no levels in file", path)
	}
	levels := make([][]string, 0, len(groups))
	for n, g := range groups {
		rows, err := normalizeLevel(path, n+1, g)
		if err != nil {
			return nil, err
		}
		levels = append(levels, rows)
	}
	return levels, nil
}

// normalizeLevel pads a level's rows to a rectangle and checks it: one
// player, boxes == goals, closed by walls.
func normalizeLevel(path string, n int, rows []string) ([]string, error) {
	w := 0
	for _, r := range rows {
		if len(r) > w {
			w = len(r)
		}
	}
	out := make([]string, len(rows))
	boxes, goals, players := 0, 0, 0
	for i, r := range rows {
		pad := strings.Repeat("#", w-len(r))
		out[i] = r + pad
		for c := 0; c < len(r); c++ {
			switch r[c] {
			case '$':
				boxes++
			case '*':
				boxes++
				goals++
			case '.':
				goals++
			case '+':
				goals++
				players++
			case '@':
				players++
			}
		}
	}
	if players != 1 {
		return nil, fmt.Errorf("%s: level %d: %d players, want 1", path, n, players)
	}
	if boxes != goals {
		return nil, fmt.Errorf("%s: level %d: %d boxes but %d goals", path, n, boxes, goals)
	}
	if !closedByWalls(out) {
		return nil, fmt.Errorf("%s: level %d: not closed by walls", path, n)
	}
	return out, nil
}

// closedByWalls reports whether the player, walking through floors and
// goals (boxes do not block), cannot reach the border of the board.
func closedByWalls(rows []string) bool {
	h, w := len(rows), len(rows[0])
	start := -1
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			if rows[r][c] == '@' || rows[r][c] == '+' {
				start = r*w + c
			}
		}
	}
	if start < 0 {
		return false
	}
	free := func(i int) bool { return rows[i/w][i%w] != '#' }
	seen := make([]bool, h*w)
	queue := []int{start}
	seen[start] = true
	for len(queue) > 0 {
		i := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		r, c := i/w, i%w
		if r == 0 || r == h-1 || c == 0 || c == w-1 {
			return false // reached the border: the level is open
		}
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			rr, cc := r+d[0], c+d[1]
			if rr < 0 || rr >= h || cc < 0 || cc >= w {
				continue
			}
			j := rr*w + cc
			if !seen[j] && free(j) {
				seen[j] = true
				queue = append(queue, j)
			}
		}
	}
	return true
}
