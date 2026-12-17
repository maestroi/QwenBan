// Package levels provides the built-in Boxoban levels.
//
// Levels are the first 100 puzzles (0-99) of DeepMind's Boxoban
// unfiltered/test/000.txt (pinned commit 78011d8, Apache-2.0), embedded
// at build time from data/levels/boxoban.txt. Level N (1-based) is
// puzzle N-1 of that file.
package levels

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed boxoban.txt
var embedded embed.FS

const count = 100 // levels shipped: puzzles 0-99

// Levels returns the parsed levels from the embedded file, in order.
// Panics only if the shipped data is malformed (a build error, caught by
// the tests in levels_test.go).
func Levels() [][]string {
	data, err := embedded.ReadFile("boxoban.txt")
	if err != nil {
		panic("qwenban: reading embedded levels: " + err.Error())
	}
	return parse(string(data), count)
}

// Level returns the rows of level n (1-based, 1-100), as in the Boxoban
// file: 10 rows of 10 characters using # @ + $ * . and space.
func Level(n int) ([]string, error) {
	if n < 1 || n > count {
		return nil, fmt.Errorf("level %d out of range (1-%d)", n, count)
	}
	return Levels()[n-1], nil
}

// Count is the number of built-in levels.
func Count() int { return count }

// parse splits a Boxoban file into puzzles: each starts with a "; N"
// header line, followed by rows until the next header or the blank line
// that ends the puzzle. Only blank lines between puzzles are skipped;
// puzzle rows are kept verbatim (trailing spaces included). At most
// limit puzzles are returned.
func parse(text string, limit int) [][]string {
	var levels [][]string
	var rows []string
	started := false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, ";") {
			if started && len(rows) > 0 {
				levels = append(levels, rows)
			}
			rows = nil
			started = true
			continue
		}
		if !started {
			continue // leading blank lines before the first header
		}
		if line == "" {
			if len(rows) > 0 {
				levels = append(levels, rows)
				rows = nil
			}
			continue
		}
		rows = append(rows, line)
		if len(levels) >= limit {
			break
		}
	}
	if started && len(rows) > 0 && len(levels) < limit {
		levels = append(levels, rows)
	}
	for i, rows := range levels {
		if len(rows) != 10 {
			panic(fmt.Sprintf("qwenban: level %d has %d rows, want 10", i+1, len(rows)))
		}
		for _, r := range rows {
			if len(r) != 10 {
				panic(fmt.Sprintf("qwenban: level %d row %q has %d chars, want 10", i+1, r, len(r)))
			}
		}
	}
	return levels
}
