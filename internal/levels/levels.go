// Package levels embeds the 100 built-in Boxoban puzzles: puzzles 0-99
// of unfiltered/test/000.txt from DeepMind's boxoban-levels at commit
// 78011d8c86ad423bfb2e1005012393b4c3c24409. Level N is puzzle N-1.
// The Apache-2.0 LICENSE is shipped in data/ next to the levels.
package levels

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed data/levels.txt
var data string

// Count is the number of built-in levels.
const Count = 100

// puzzles is parsed once from the embedded file, indexed by puzzle number.
var puzzles [][]string

func init() {
	puzzles = parse(data)
}

// parse splits the embedded file on "; N" headers, returning the rows
// of each puzzle in file order.
func parse(data string) [][]string {
	var puzzles [][]string
	var cur []string
	inPuzzle := false
	for _, line := range strings.Split(data, "\n") {
		if strings.HasPrefix(line, "; ") {
			if inPuzzle && cur != nil {
				puzzles = append(puzzles, cur)
			}
			inPuzzle = true
			cur = nil
			continue
		}
		if !inPuzzle {
			continue
		}
		if line == "" {
			continue
		}
		cur = append(cur, line)
	}
	if inPuzzle && cur != nil {
		puzzles = append(puzzles, cur)
	}
	return puzzles
}

// Load returns the rows of level n (1-100): puzzle n-1 of the source file.
// The returned slice is a copy; callers may mutate it.
func Load(n int) ([]string, error) {
	if n < 1 || n > Count {
		return nil, fmt.Errorf("levels: level %d out of range 1-%d", n, Count)
	}
	if n-1 >= len(puzzles) {
		return nil, fmt.Errorf("levels: level %d not present", n)
	}
	src := puzzles[n-1]
	out := make([]string, len(src))
	copy(out, src)
	return out, nil
}
