// Package levels serves the 100 built-in Sokoban puzzles.
//
// The puzzles are the first 100 of DeepMind's Boxoban set, file
// unfiltered/test/000.txt at pinned commit
// 78011d8c86ad423bfb2e1005012393b4c3c24409 (Apache-2.0; see the LICENSE
// next to 000.txt). Level N is puzzle N-1, verbatim.
package levels

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed 000.txt
var embedded embed.FS

// Count is the number of built-in levels.
const Count = 100

var (
	puzzles []string
	initErr error
)

func init() {
	data, err := embedded.ReadFile("000.txt")
	if err != nil {
		initErr = err
		return
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	var cur []string
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], ";") {
			continue
		}
		if cur != nil {
			puzzles = append(puzzles, strings.Join(cur, "\n"))
			cur = nil
		}
		if i+10 >= len(lines) {
			initErr = fmt.Errorf("levels: truncated data after %s", lines[i])
			return
		}
		cur = append(cur, lines[i+1:i+11]...)
		i += 10
	}
	if cur != nil {
		puzzles = append(puzzles, strings.Join(cur, "\n"))
	}
	if initErr == nil && len(puzzles) != Count {
		initErr = fmt.Errorf("levels: want %d puzzles, got %d", Count, len(puzzles))
	}
}

// Rows returns the 10 rows of level n (1..100) as in the Boxoban file.
// It returns an error for n outside 1..100.
func Rows(n int) ([]string, error) {
	if initErr != nil {
		return nil, initErr
	}
	if n < 1 || n > Count {
		return nil, fmt.Errorf("level %d out of range 1-%d", n, Count)
	}
	return strings.Split(puzzles[n-1], "\n"), nil
}
