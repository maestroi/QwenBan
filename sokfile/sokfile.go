// Package sokfile reads standard Sokoban level files (.xsb, .sok, .txt):
// one or more levels as rows of the characters '#' wall, '@' player,
// '+' player on goal, '$' box, '*' box on goal, '.' goal, space floor.
// Levels are separated by blank lines or by lines that are not board
// rows (titles, comments starting with ';'); rows may differ in length
// and are padded to the level's width. Every level is validated: the
// number of boxes must equal the number of goals and the level must be
// closed by walls so the player cannot reach its border.
package sokfile

import (
	"fmt"
	"strings"

	"qwenban/game"
)

// isBoardRow reports whether line is a row of board characters: it has
// at least one character and every character is one of the seven board
// characters (space counts).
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

// Parse reads every level of text, in order, numbered from 1. It
// returns an error naming the offending level when the file holds no
// level, when a level's boxes and goals differ in number or when a
// level is not closed by walls.
func Parse(text string) ([]game.Level, error) {
	lvs, err := parse(text, 0)
	if err != nil {
		return nil, err
	}
	if len(lvs) == 0 {
		return nil, fmt.Errorf("no levels")
	}
	return lvs, nil
}

// ParseFirst reads the first level of text only (what `qwenban solve`
// works on) and validates it; the rest of the file is not read.
func ParseFirst(text string) (game.Level, error) {
	lvs, err := parse(text, 1)
	if err != nil {
		return game.Level{}, err
	}
	if len(lvs) == 0 {
		return game.Level{}, fmt.Errorf("no levels")
	}
	return lvs[0], nil
}

// parse collects up to max levels (0 = all): runs of consecutive board
// rows are one level, separated by blank lines or non-board rows.
func parse(text string, max int) ([]game.Level, error) {
	var out []game.Level
	var board []string
	flush := func() error {
		if len(board) == 0 {
			return nil
		}
		w := 0
		for _, r := range board {
			if len(r) > w {
				w = len(r)
			}
		}
		padded := make([]string, len(board))
		for i, r := range board {
			padded[i] = r + strings.Repeat(" ", w-len(r))
		}
		lv, err := game.ParseLevel(strings.Join(padded, "\n"))
		if err != nil {
			return fmt.Errorf("level %d: %w", len(out)+1, err)
		}
		if lv.BoxCount() != lv.GoalCount() {
			return fmt.Errorf("level %d: %d boxes, %d goals", len(out)+1, lv.BoxCount(), lv.GoalCount())
		}
		if !lv.Closed() {
			return fmt.Errorf("level %d: not closed by walls", len(out)+1)
		}
		out = append(out, lv)
		board = nil
		return nil
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if isBoardRow(line) {
			board = append(board, line)
			continue
		}
		if err := flush(); err != nil {
			return nil, err
		}
		if max > 0 && len(out) >= max {
			return out, nil
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return out, nil
}
