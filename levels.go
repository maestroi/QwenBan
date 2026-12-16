package main

import (
	_ "embed"
	"fmt"
	"strings"
)

// levelsFile holds the first 100 puzzles of the Boxoban test set
// (unfiltered/test/000.txt at the pinned commit in REFERENCES.md): one
// "; N" header line followed by the puzzle's 10 rows of 10 characters.
// Level N of the game is puzzle N-1. Apache-2.0, see levels/LICENSE.
//
//go:embed levels/levels.txt
var levelsFile string

const numLevels = 100

// levelBlocks parses the embedded file into one []string of 10 rows per
// puzzle, in file order.
func levelBlocks() [][]string {
	var blocks [][]string
	var cur []string
	for _, line := range strings.Split(levelsFile, "\n") {
		if strings.HasPrefix(line, ";") {
			if len(cur) > 0 {
				blocks = append(blocks, cur)
				cur = nil
			}
			continue
		}
		if line == "" {
			continue
		}
		cur = append(cur, line)
	}
	if len(cur) > 0 {
		blocks = append(blocks, cur)
	}
	return blocks
}

var parsedLevels = levelBlocks()

// LevelRows returns the 10 rows of level n (1..100). It errors for any other
// number, or if the embedded data is malformed.
func LevelRows(n int) ([]string, error) {
	if n < 1 || n > numLevels {
		return nil, fmt.Errorf("level %d out of range 1-%d", n, numLevels)
	}
	if len(parsedLevels) != numLevels {
		return nil, fmt.Errorf("embedded levels: want %d puzzles, got %d", numLevels, len(parsedLevels))
	}
	rows := parsedLevels[n-1]
	if len(rows) != 10 {
		return nil, fmt.Errorf("level %d: want 10 rows, got %d", n, len(rows))
	}
	return rows, nil
}
