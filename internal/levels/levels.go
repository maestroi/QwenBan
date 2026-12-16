// Package levels serves the 100 built-in levels: the first 100 puzzles of
// DeepMind's Boxoban set, unfiltered/test/000.txt at commit
// 78011d8c86ad423bfb2e1005012393b4c3c24409 (Apache-2.0; see the LICENSE
// file next to levels.txt). Level N is puzzle N-1 of that file.
//
// levels.txt was generated once from the pinned URL in REFERENCES.md:
//
//	curl -fsS <pinned>/unfiltered/test/000.txt | grep -v '^;' | grep -v '^$' | head -1000
//
// giving 100 puzzles of 10 rows of 10 characters, then committed.
package levels

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed levels.txt
var data string

// puzzles holds the built-in levels, 10 rows each.
var puzzles = parse()

func parse() [][]string {
	lines := strings.Split(strings.TrimRight(data, "\n"), "\n")
	if len(lines) == 0 || lines[0] == "" || len(lines)%10 != 0 {
		return nil
	}
	out := make([][]string, 0, len(lines)/10)
	for i := 0; i < len(lines); i += 10 {
		out = append(out, lines[i:i+10])
	}
	return out
}

// Count returns the number of built-in levels.
func Count() int { return len(puzzles) }

// Get returns the 10 rows of level n, where n is 1..Count(). Level n is
// puzzle n-1 of the pinned Boxoban file.
func Get(n int) ([]string, error) {
	if n < 1 || n > len(puzzles) {
		return nil, fmt.Errorf("level %d out of range 1..%d", n, len(puzzles))
	}
	return puzzles[n-1], nil
}
