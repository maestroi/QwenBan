package main

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed levels.txt
var levelFS embed.FS

// levelsRaw is the shipped level data: puzzles 0-99 of Boxoban's
// unfiltered/test/000.txt (DeepMind, Apache-2.0), each after its "; N"
// header, row for row as in the file.
var levelsRaw string

// parsedLevels holds the 100 boards, puzzle i as levels[i-1].
var parsedLevels []Board

func init() {
	data, err := levelFS.ReadFile("levels.txt")
	if err != nil {
		panic("levels.txt missing: " + err.Error())
	}
	levelsRaw = string(data)
	var cur []string
	flush := func() {
		if len(cur) == 0 {
			return // header before any rows (start of file) or blank run
		}
		if len(cur) != 10 {
			panic(fmt.Sprintf("level block has %d rows, want 10", len(cur)))
		}
		b, err := Parse(cur)
		if err != nil {
			panic("bad level: " + err.Error())
		}
		parsedLevels = append(parsedLevels, b)
		cur = nil
	}
	for _, line := range strings.Split(levelsRaw, "\n") {
		if strings.HasPrefix(line, "; ") {
			flush()
			continue
		}
		if line == "" {
			continue
		}
		cur = append(cur, line)
	}
	flush()
	if len(parsedLevels) != 100 {
		panic(fmt.Sprintf("levels.txt holds %d puzzles, want 100", len(parsedLevels)))
	}
}

// Level returns the board for level n (1-100; level N is puzzle N-1).
func Level(n int) (Board, error) {
	if n < 1 || n > 100 {
		return Board{}, fmt.Errorf("level %d out of range (want 1-100)", n)
	}
	return parsedLevels[n-1], nil
}
