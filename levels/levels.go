// Package levels ships the first 100 puzzles of DeepMind's Boxoban
// test set (unfiltered/test/000.txt at commit 78011d8c86ad423bfb2e1005012393b4c3c24409,
// Apache-2.0; see LICENSE next to the data) as levels 1-100.
package levels

import (
	"embed"
	"fmt"
	"strings"
	"sync"

	"qwenban/game"
)

//go:embed boxoban000.txt LICENSE
var data embed.FS

// Count is the number of built-in levels.
const Count = 100

var (
	once   sync.Once
	parsed []game.Level
	err    error
)

func load() {
	once.Do(func() {
		text, e := data.ReadFile("boxoban000.txt")
		if e != nil {
			err = e
			return
		}
		parsed, err = parseAll(string(text), Count)
	})
}

// parseAll reads a Boxoban file: puzzles introduced by a "; N" header
// (N from 0) followed by 10 rows, blank lines ignored. It returns the
// puzzles in order and checks each header number against its position.
func parseAll(text string, want int) ([]game.Level, error) {
	lines := strings.Split(text, "\n")
	var out []game.Level
	i := 0
	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		i++
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, ";") {
			return nil, fmt.Errorf("line %d: expected a '; N' header, got %q", i, line)
		}
		var n int
		if _, e := fmt.Sscanf(line, "; %d", &n); e != nil {
			return nil, fmt.Errorf("line %d: bad header %q", i, line)
		}
		if len(out) < want {
			if n != len(out) {
				return nil, fmt.Errorf("puzzle %d: header says ; %d", len(out), n)
			}
			if i+10 > len(lines) {
				return nil, fmt.Errorf("puzzle %d: file ends early", n)
			}
			lv, e := game.ParseLevel(strings.Join(lines[i:i+10], "\n"))
			if e != nil {
				return nil, fmt.Errorf("puzzle %d: %w", n, e)
			}
			out = append(out, lv)
		}
		i += 10
	}
	if len(out) != want {
		return nil, fmt.Errorf("file holds %d puzzles, want %d", len(out), want)
	}
	return out, nil
}

// Get returns the level numbered n (1-100); level N is Boxoban puzzle N-1.
func Get(n int) (game.Level, error) {
	load()
	if err != nil {
		return game.Level{}, err
	}
	if n < 1 || n > Count {
		return game.Level{}, fmt.Errorf("level %d out of range 1-%d", n, Count)
	}
	return parsed[n-1], nil
}
