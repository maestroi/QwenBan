package main

import (
	"fmt"
	"os"
	"strings"
)

// ParseLevels reads a level file (Wiki/XSB format: rows of "# .$*@+ ",
// levels separated by blank lines or by rows that are not board rows —
// titles and "; N" comments — per GOAL's level-file rules) and returns the
// level texts, trailing padding trimmed. Each level must be closed by walls
// and have equal box and goal counts; every error is one line naming the
// file and the level.
func ParseLevels(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	var levels []string
	var cur []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line == "" || !isBoardLine(line) {
			if len(cur) > 0 {
				levels = append(levels, strings.Join(cur, "\n"))
				cur = nil
			}
			continue
		}
		cur = append(cur, line)
	}
	if len(cur) > 0 {
		levels = append(levels, strings.Join(cur, "\n"))
	}
	if len(levels) == 0 {
		return nil, fmt.Errorf("%s: level 1: empty file, no levels", path)
	}
	for i, text := range levels {
		if !closedByWalls(text) {
			return nil, fmt.Errorf("%s: level %d: level is not closed by walls", path, i+1)
		}
		boxes, goals := 0, 0
		for _, c := range text {
			switch c {
			case '$':
				boxes++
			case '.':
				goals++
			case '*':
				boxes++
				goals++
			case '+':
				goals++
			}
		}
		if boxes != goals {
			return nil, fmt.Errorf("%s: level %d: %d boxes, %d goals", path, i+1, boxes, goals)
		}
	}
	return levels, nil
}

// isBoardLine reports whether line is a board row: non-empty and made only
// of the board characters "# .$*@+ " (GOAL's level-file rules). Anything
// else — a title, a "; N" comment — is a level separator, never a board row.
func isBoardLine(line string) bool {
	if line == "" {
		return false
	}
	for _, c := range line {
		if !strings.ContainsRune("#.$*@+ ", c) {
			return false
		}
	}
	return true
}

// closedByWalls reports whether every cell reachable from the player is
// enclosed: a flood fill that steps off the grid or lands on a border cell
// (which is never a wall, being reachable floor) means the level is open.
func closedByWalls(text string) bool {
	rows := strings.Split(text, "\n")
	px, py := -1, -1
	for y, row := range rows {
		for x, c := range row {
			if c == '@' || c == '+' {
				px, py = x, y
			}
		}
	}
	if px < 0 {
		return false // no player: nothing is enclosed
	}
	type pt struct{ x, y int }
	stack := []pt{{px, py}}
	visited := map[pt]bool{{px, py}: true}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if p.y == 0 || p.y == len(rows)-1 || p.x == 0 || p.x == len(rows[p.y])-1 {
			return false // reachable border cell: the level is open here
		}
		for _, d := range [4]pt{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := pt{p.x + d.x, p.y + d.y}
			if q.y < 0 || q.y >= len(rows) || q.x < 0 || q.x >= len(rows[q.y]) {
				return false // stepped off the grid
			}
			if visited[q] || rows[q.y][q.x] == '#' {
				continue
			}
			visited[q] = true
			stack = append(stack, q)
		}
	}
	return true
}
