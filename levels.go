package main

import (
	"embed"
	"fmt"
	"strings"
	"sync"
)

// boxobanSource is the pinned DeepMind Boxoban file
// unfiltered/test/000.txt at commit 78011d8c86ad423bfb2e1005012393b4c3c24409
// (see REFERENCES.md), Apache-2.0, shipped as the first 100 puzzles only.
//
//go:embed levels/boxoban000.txt
var levelFiles embed.FS

var (
	levelOnce sync.Once
	levelErr  error
	levelRows map[int][]string // puzzle number (0-based) -> rows
)

func loadLevels() {
	levelOnce.Do(func() {
		data, err := levelFiles.ReadFile("levels/boxoban000.txt")
		if err != nil {
			levelErr = err
			return
		}
		levelRows = make(map[int][]string)
		current := -1
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimRight(line, "\r")
			if strings.HasPrefix(line, ";") {
				var n int
				if _, err := fmt.Sscanf(strings.TrimSpace(line), "; %d", &n); err != nil {
					levelErr = fmt.Errorf("bad header %q: %w", line, err)
					return
				}
				current = n
				levelRows[n] = nil
				continue
			}
			if current < 0 || line == "" {
				continue
			}
			levelRows[current] = append(levelRows[current], line)
			if len(levelRows[current]) == 10 {
				current = -1
			}
		}
		if levelErr == nil && len(levelRows) != 100 {
			levelErr = fmt.Errorf("expected 100 puzzles, got %d", len(levelRows))
		}
	})
}

// Level returns the 10 rows of level n (1..100), where level n is puzzle
// n-1 of the pinned Boxoban file.
func Level(n int) ([]string, error) {
	loadLevels()
	if levelErr != nil {
		return nil, levelErr
	}
	if n < 1 || n > 100 {
		return nil, fmt.Errorf("level %d out of range 1-100", n)
	}
	rows := levelRows[n-1]
	if len(rows) != 10 {
		return nil, fmt.Errorf("level %d is malformed", n)
	}
	return append([]string(nil), rows...), nil
}
