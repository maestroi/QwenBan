// Package levels embeds the first 100 puzzles of Boxoban's
// unfiltered/test/000.txt at the pinned commit (see REFERENCES.md) and parses
// them into 10x10 levels.
package levels

import (
	"embed"
	"fmt"
	"strings"
	"sync"
)

//go:embed 000.txt
var embedded embed.FS

// Level is one 10x10 Sokoban board: 10 rows of 10 standard characters
// (# wall, @ player, + player on goal, $ box, * box on goal, . goal, space
// floor).
type Level [10]string

var (
	once    sync.Once
	parsed  []Level
	loadErr error
)

func all() ([]Level, error) {
	once.Do(func() {
		data, err := embedded.ReadFile("000.txt")
		if err != nil {
			loadErr = fmt.Errorf("levels: reading embedded 000.txt: %v", err)
			return
		}
		parsed, loadErr = Parse(string(data))
	})
	return parsed, loadErr
}

// Parse parses Boxoban text: puzzles introduced by a `; N` header line and
// followed by 10 rows of 10 characters. Blank lines between puzzles are
// ignored.
func Parse(text string) ([]Level, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")

	var out []Level
	i := 0
	for i < len(lines) {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			i++
			continue
		}
		if !strings.HasPrefix(line, ";") {
			return nil, fmt.Errorf("levels: expected a '; N' puzzle header, got %q", line)
		}
		header := strings.TrimSpace(strings.TrimPrefix(line, ";"))
		if header == "" {
			return nil, fmt.Errorf("levels: puzzle %d has an empty header", len(out))
		}
		i++
		var lv Level
		for row := 0; row < 10; row++ {
			if i >= len(lines) {
				return nil, fmt.Errorf("levels: puzzle %d has %d rows, want 10", len(out), row)
			}
			r := lines[i]
			i++
			if len(r) != 10 {
				return nil, fmt.Errorf("levels: puzzle %d row %d has %d characters, want 10", len(out), row, len(r))
			}
			for j := 0; j < len(r); j++ {
				if !strings.ContainsRune("#@+$*. ", rune(r[j])) {
					return nil, fmt.Errorf("levels: puzzle %d row %d has invalid character %q", len(out), row, string(r[j]))
				}
			}
			lv[row] = r
		}
		out = append(out, lv)
	}
	return out, nil
}

// Get returns level n (1..100). Anything else is an error.
func Get(n int) (Level, error) {
	ls, err := all()
	if err != nil {
		return Level{}, err
	}
	if n < 1 || n > len(ls) || n > 100 {
		return Level{}, fmt.Errorf("level %d out of range: must be 1 to 100", n)
	}
	return ls[n-1], nil
}

// Count returns the number of built-in levels.
func Count() int {
	ls, err := all()
	if err != nil {
		return 0
	}
	return len(ls)
}
