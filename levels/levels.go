// Package levels holds the game's built-in levels: puzzles 0–99 of
// DeepMind's Boxoban test set, unfiltered/test/000.txt at commit
// 78011d8c86ad423bfb2e1005012393b4c3c24409, embedded in the binary.
// The file is Apache-2.0 licensed; its LICENSE ships next to it.
package levels

import (
	"embed"
	"fmt"
	"strings"

	"qwenban/game"
)

// Count is the number of built-in levels: 1–Count.
const Count = 100

//go:embed boxoban000.txt
var embedded embed.FS

var (
	parsed  []game.Level
	loadErr error
)

func init() {
	data, err := embedded.ReadFile("boxoban000.txt")
	if err != nil {
		loadErr = err
		return
	}
	parsed, loadErr = parse(string(data))
}

// parse splits the Boxoban file into levels: every run of board rows
// between "; N" headers (and blank lines) is one 10×10 puzzle.
func parse(text string) ([]game.Level, error) {
	var out []game.Level
	var board []string
	flush := func() error {
		if len(board) == 0 {
			return nil
		}
		if len(board) != 10 {
			return fmt.Errorf("puzzle %d: %d rows, want 10", len(out)+1, len(board))
		}
		lv, err := game.ParseLevel(strings.Join(board, "\n"))
		if err != nil {
			return fmt.Errorf("puzzle %d: %w", len(out)+1, err)
		}
		out = append(out, lv)
		board = nil
		return nil
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, ";") {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}
		board = append(board, line)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if len(out) != Count {
		return nil, fmt.Errorf("%d levels parsed, want %d", len(out), Count)
	}
	return out, nil
}

// Get returns level n (1-based) of the built-in set.
func Get(n int) (game.Level, error) {
	if loadErr != nil {
		return game.Level{}, loadErr
	}
	if n < 1 || n > Count {
		return game.Level{}, fmt.Errorf("level %d out of range 1-%d", n, Count)
	}
	return parsed[n-1], nil
}
