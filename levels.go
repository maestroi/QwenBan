package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

// levelsFile is the pinned Boxoban level file (Apache-2.0, LICENSE beside it):
// https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt
//
// It holds 1000 puzzles introduced by "; N" header lines; levels 1-100 are
// puzzles 0-99.
//
//go:embed levels/000.txt
var levelsFile string

// puzzles maps puzzle number (from the "; N" headers) to its 10 board rows.
var puzzles = parsePuzzles(levelsFile)

func parsePuzzles(s string) map[int][]string {
	m := map[int][]string{}
	cur := -1
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, ";") {
			n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
			if err != nil {
				continue // not a "; N" header; ignore
			}
			cur = n
			if _, ok := m[cur]; !ok {
				m[cur] = nil
			}
			continue
		}
		if cur >= 0 && line != "" {
			m[cur] = append(m[cur], line)
		}
	}
	return m
}

// Level returns the text of level n (1-100 = puzzles 0-99), 10 rows
// joined by newlines, or a one-line error for anything else.
func Level(n int) (string, error) {
	if n < 1 || n > 100 {
		return "", fmt.Errorf("invalid level %d: want 1-100", n)
	}
	rows, ok := puzzles[n-1]
	if !ok || len(rows) != 10 {
		return "", fmt.Errorf("level %d: puzzle %d missing or malformed", n, n-1)
	}
	return strings.Join(rows, "\n"), nil
}
