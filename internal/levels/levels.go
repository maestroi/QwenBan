// Package levels holds the game's built-in puzzles: the first 100 of the
// Boxoban "unfiltered test" set (puzzles "; 0" to "; 99"), embedded at build
// time. Source: google-deepmind/boxoban-levels at commit
// 78011d8c86ad423bfb2e1005012393b4c3c24409, file unfiltered/test/000.txt,
// Apache-2.0 — the LICENSE ships beside the level data (this directory).
package levels

import (
	_ "embed"
	"fmt"
	"strings"
)

// levels.txt is the first 100 puzzles of the pinned Boxoban file: each block
// is a "; N" header line followed by its 10 rows, blocks separated by blank
// lines, exactly as in the source file.
//
//go:embed levels.txt
var data string

// all is parsed once at init from the embedded data.
var all = parse(data)

func parse(s string) []string {
	var out []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.Join(cur, "\n"))
			cur = nil
		}
	}
	for _, line := range strings.Split(s, "\n") {
		if line == "" || strings.HasPrefix(line, ";") {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	if len(out) != 100 {
		panic(fmt.Sprintf("levels: embedded data has %d puzzles, want 100", len(out)))
	}
	for i, lvl := range out {
		if n := len(strings.Split(lvl, "\n")); n != 10 {
			panic(fmt.Sprintf("levels: puzzle %d has %d rows, want 10", i, n))
		}
	}
	return out
}

// All returns the built-in levels, All()[0] = level 1 … All()[99] = level 100;
// each is the puzzle's 10 rows joined by newlines.
func All() []string { return all }

// Count is the number of built-in levels.
func Count() int { return len(all) }
