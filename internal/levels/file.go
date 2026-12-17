package levels

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// ParseFile reads a standard Sokoban level file (.xsb, .sok or .txt:
// rows of # @ + $ * . and space, levels separated by blank lines or by
// lines that are not board rows, such as titles and ; comments — the
// Boxoban "; N" headers included) and returns its levels, each padded
// to a rectangle and validated: one player, as many boxes as goals, at
// most 64x64 and closed by walls, so the player cannot reach the
// border. The first error names the file and the level.
func ParseFile(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	levels, err := ParseLevels(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return levels, nil
}

// ParseLevels parses Sokoban level text and validates every level as
// ParseFile does. Errors name the level, not the file.
func ParseLevels(text string) ([][]string, error) {
	var levels [][]string
	var rows []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if isBoardRow(line) {
			rows = append(rows, line)
			continue
		}
		if len(rows) > 0 {
			levels = append(levels, rows)
			rows = nil
		}
	}
	if len(rows) > 0 {
		levels = append(levels, rows)
	}
	if len(levels) == 0 {
		return nil, errors.New("no levels in the file")
	}
	for i, rows := range levels {
		padded, err := validateLevel(i+1, rows)
		if err != nil {
			return nil, err
		}
		levels[i] = padded
	}
	return levels, nil
}

// isBoardRow reports whether a line is part of a level: not blank and
// every character one of the Sokoban board characters.
func isBoardRow(line string) bool {
	if strings.TrimSpace(line) == "" {
		return false
	}
	for _, c := range line {
		if !strings.ContainsRune("#@$*.+ ", c) {
			return false
		}
	}
	return true
}

// validateLevel pads the rows to a rectangle and checks the level's
// shape: size, characters, one player, boxes and goals in equal number
// and a wall border the player cannot cross. It returns the padded
// rows.
func validateLevel(n int, rows []string) ([]string, error) {
	w := 0
	for _, row := range rows {
		if len(row) > w {
			w = len(row)
		}
	}
	if len(rows) > 64 || w > 64 {
		return nil, fmt.Errorf("level %d: %d rows of %d columns, max 64x64", n, len(rows), w)
	}
	square := make([]string, len(rows))
	for i, row := range rows {
		square[i] = row + strings.Repeat(" ", w-len(row))
	}
	boxes, goals, players := 0, 0, 0
	playerR, playerC := -1, -1
	for r, row := range square {
		for c := 0; c < w; c++ {
			switch row[c] {
			case '#', ' ':
			case '.':
				goals++
			case '$':
				boxes++
			case '*':
				boxes++
				goals++
			case '@':
				players++
				playerR, playerC = r, c
			case '+':
				players++
				goals++
				playerR, playerC = r, c
			default:
				return nil, fmt.Errorf("level %d: bad character %q in row %d", n, string(row[c]), r+1)
			}
		}
	}
	if players != 1 {
		return nil, fmt.Errorf("level %d: %d players, want 1", n, players)
	}
	if boxes != goals {
		return nil, fmt.Errorf("level %d: %d boxes, %d goals, want equal", n, boxes, goals)
	}
	// Closed by walls: flooding from the player over the free squares
	// must not reach the border.
	seen := make([][]bool, len(square))
	for i := range seen {
		seen[i] = make([]bool, w)
	}
	type pt struct{ r, c int }
	queue := []pt{{playerR, playerC}}
	seen[playerR][playerC] = true
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p.r == 0 || p.r == len(square)-1 || p.c == 0 || p.c == w-1 {
			return nil, fmt.Errorf("level %d: not closed by walls", n)
		}
		for _, d := range [4]pt{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			r, c := p.r+d.r, p.c+d.c
			if r < 0 || r >= len(square) || c < 0 || c >= w || seen[r][c] || square[r][c] == '#' {
				continue
			}
			seen[r][c] = true
			queue = append(queue, pt{r, c})
		}
	}
	return square, nil
}
