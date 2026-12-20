// Package levels ships the 100 built-in levels: puzzles 0-99 of DeepMind's
// Boxoban unfiltered test set (see LICENSE next to the data), embedded in the
// binary. Nothing else.
package levels

import (
	"embed"
	"fmt"
	"strings"
	"sync"
)

//go:embed boxoban000.txt
var data embed.FS

var (
	once   sync.Once
	all    [][]string
	errAll error
)

func load() {
	once.Do(func() {
		b, err := data.ReadFile("boxoban000.txt")
		if err != nil {
			errAll = fmt.Errorf("reading levels: %w", err)
			return
		}
		var cur []string
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimRight(line, "\r")
			if strings.HasPrefix(line, "; ") {
				if len(cur) > 0 {
					all = append(all, cur)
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
			all = append(all, cur)
		}
		if len(all) != 100 {
			errAll = fmt.Errorf("expected 100 levels, got %d", len(all))
			return
		}
		for i, rows := range all {
			if len(rows) != 10 {
				errAll = fmt.Errorf("level %d has %d rows, want 10", i+1, len(rows))
				return
			}
		}
	})
}

// Count returns the number of built-in levels.
func Count() int {
	load()
	return len(all)
}

// Level returns the raw rows of level n (1..100), verbatim as in the Boxoban
// file. It returns an error if n is out of range or the data is malformed.
func Level(n int) ([]string, error) {
	load()
	if errAll != nil {
		return nil, errAll
	}
	if n < 1 || n > len(all) {
		return nil, fmt.Errorf("level %d out of range 1-%d", n, len(all))
	}
	return append([]string(nil), all[n-1]...), nil
}
