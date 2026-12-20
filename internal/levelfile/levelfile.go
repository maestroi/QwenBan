// Package levelfile parses standard Sokoban level files (.xsb, .sok,
// .txt): one or more levels of rows using the standard characters,
// separated by blank lines or by lines that are not board rows
// (titles, ';' comments). Rows may be ragged. A parsed level is
// validated: it must be usable by the game, have as many goals as
// boxes, and be closed by walls so the player cannot reach the
// border.
package levelfile

import (
	"fmt"
	"os"
	"strings"

	"github.com/openloop/qwenban/internal/game"
)

// isBoardRow reports whether line consists only of standard board
// characters and contains at least one non-space character.
func isBoardRow(line string) bool {
	has := false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '#', '@', '+', '$', '*', '.':
			has = true
		case ' ':
		default:
			return false
		}
	}
	return has
}

// Parse splits data into levels. It returns an error naming the file
// and the (1-based) level when no level is present or a level is
// invalid.
func Parse(filename string, data []byte) ([][]string, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var levels [][]string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			levels = append(levels, cur)
			cur = nil
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if line == "" || !isBoardRow(line) {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	if len(levels) == 0 {
		return nil, fmt.Errorf("%s: level 1: no levels in file", filename)
	}
	for i, rows := range levels {
		if err := Validate(filename, i+1, rows); err != nil {
			return nil, err
		}
	}
	return levels, nil
}

// Load reads and parses a level file.
func Load(filename string) ([][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("%s: level 1: cannot read file: %v", filename, err)
	}
	return Parse(filename, data)
}

// Validate checks one level (1-based index n) from filename: it must
// parse as a game, have equal numbers of boxes and goals, and be
// closed by walls (the player cannot reach any border cell through
// non-wall cells, boxes ignored for this reachability check).
func Validate(filename string, n int, rows []string) error {
	wrap := func(format string, args ...any) error {
		return fmt.Errorf("%s: level %d: %s", filename, n, fmt.Sprintf(format, args...))
	}
	if len(rows) == 0 {
		return wrap("empty level")
	}
	if _, err := game.Parse(rows); err != nil {
		// Drop the internal "game: " prefix; keep the reason.
		msg := strings.TrimPrefix(err.Error(), "game: ")
		return wrap("%s", msg)
	}
	boxes, goals := 0, 0
	width := 0
	for _, row := range rows {
		if len(row) > width {
			width = len(row)
		}
		for i := 0; i < len(row); i++ {
			switch row[i] {
			case '$', '*':
				boxes++
			}
			if row[i] == '.' || row[i] == '*' || row[i] == '+' {
				goals++
			}
		}
	}
	if boxes != goals {
		return wrap("%d boxes but %d goals", boxes, goals)
	}
	if !closed(rows, width) {
		return wrap("level is not closed by walls: the player can reach the border")
	}
	return nil
}

// closed reports whether flood-filling from the player over non-wall
// cells (boxes treated as passable) never reaches a border cell.
func closed(rows []string, width int) bool {
	height := len(rows)
	isWall := func(x, y int) bool {
		if x < 0 || y < 0 || x >= width || y >= height {
			return true
		}
		if x >= len(rows[y]) {
			return false // ragged row: missing cells are floor
		}
		return rows[y][x] == '#'
	}
	var startX, startY int
	found := false
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			if row[x] == '@' || row[x] == '+' {
				startX, startY, found = x, y, true
			}
		}
	}
	if !found {
		return false
	}
	seen := make([][]bool, height)
	for i := range seen {
		seen[i] = make([]bool, width)
	}
	queue := []struct{ x, y int }{{startX, startY}}
	seen[startY][startX] = true
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if c.x == 0 || c.y == 0 || c.x == width-1 || c.y == height-1 {
			return false
		}
		for _, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
			nx, ny := c.x+d[0], c.y+d[1]
			if nx < 0 || ny < 0 || nx >= width || ny >= height || seen[ny][nx] || isWall(nx, ny) {
				continue
			}
			seen[ny][nx] = true
			queue = append(queue, struct{ x, y int }{nx, ny})
		}
	}
	return true
}
