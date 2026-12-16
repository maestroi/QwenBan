// Package levels embeds the first 100 Boxoban puzzles (google-deepmind/
// boxoban-levels, unfiltered/test/000.txt at the pinned commit, Apache-
// 2.0 — see data/LICENSE) as the game's levels 1 to 100.
package levels

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

// Count is how many puzzles the game ships.
const Count = 100

// file is the Boxoban source, embedded so the binary works offline.
//
//go:embed data/000.txt
var file string

// All returns the 100 built-in levels, level 1 first, each 10 rows of
// 10 characters.
func All() [][]string {
	ls, err := parse(file, Count)
	if err != nil {
		// The embedded file is committed and tested; this cannot happen
		// for a built binary.
		panic("levels: embedded data broken: " + err.Error())
	}
	return ls
}

// Level returns the rows of level n (1..Count).
func Level(n int) ([]string, error) {
	if n < 1 || n > Count {
		return nil, fmt.Errorf("level %d out of range 1-%d", n, Count)
	}
	return All()[n-1], nil
}

// parse reads the first n puzzles of the Boxoban file: puzzles follow
// their "; N" header (N from 0) with 10 rows of 10 characters, blank
// lines ignored.
func parse(data string, n int) ([][]string, error) {
	var out [][]string
	var cur []string
	next := 0
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(line, ";") {
			if len(cur) != 0 {
				return nil, fmt.Errorf("puzzle %d: %d rows before the next header", next-1, len(cur))
			}
			f := strings.Fields(line)
			if len(f) != 2 {
				return nil, fmt.Errorf("bad header %q", line)
			}
			id, err := strconv.Atoi(f[1])
			if err != nil {
				return nil, fmt.Errorf("bad header %q", line)
			}
			if id != next {
				return nil, fmt.Errorf("header %q out of order, want %d", line, next)
			}
			next++
			continue
		}
		if len(line) != 10 {
			return nil, fmt.Errorf("puzzle %d row %d: %d characters, want 10", next-1, len(cur), len(line))
		}
		cur = append(cur, line)
		if len(cur) == 10 {
			out = append(out, cur)
			cur = nil
			if len(out) == n {
				return out, nil
			}
		}
	}
	if len(out) < n {
		return nil, fmt.Errorf("file holds %d puzzles, want %d", len(out), n)
	}
	return out, nil
}
