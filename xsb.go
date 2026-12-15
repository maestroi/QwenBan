package main

import (
	"fmt"
	"os"
	"strings"
)

// ParseLevels reads a level file (Wiki/XSB format: rows of "# .$*@+ ",
// levels separated by blank lines) and returns the level texts, trailing
// padding trimmed. Each level must have equal box and goal counts.
func ParseLevels(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	var levels []string
	var cur []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line == "" {
			if len(cur) > 0 {
				levels = append(levels, strings.Join(cur, "\n"))
				cur = nil
			}
			continue
		}
		cur = append(cur, line)
	}
	if len(cur) > 0 {
		levels = append(levels, strings.Join(cur, "\n"))
	}
	if len(levels) == 0 {
		return nil, fmt.Errorf("%s: no levels", path)
	}
	for i, text := range levels {
		boxes, goals := 0, 0
		for _, c := range text {
			switch c {
			case '$':
				boxes++
			case '.':
				goals++
			case '*':
				boxes++
				goals++
			case '+':
				goals++
			}
		}
		if boxes != goals {
			return nil, fmt.Errorf("%s: level %d: %d boxes, %d goals", path, i+1, boxes, goals)
		}
	}
	return levels, nil
}
