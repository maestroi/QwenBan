package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
)

// progress keeps the best result per level of one level set (a level file
// or the built-in levels), stored under $XDG_DATA_HOME/qwenban/ (by
// default ~/.local/share/qwenban/), one JSON file per level set.
type progress struct {
	Path string         `json:"path"` // the level file this belongs to, for people
	Best map[string]int `json:"best"` // level number (as a string) -> best moves
}

// progressKey names a level set: the absolute path of its file, or
// "builtin" for the embedded levels.
func progressKey(path string) string {
	if path == "" {
		return "builtin"
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

// progressDir is the directory progress files live in.
func progressDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "qwenban"), nil
}

// progressFile is the JSON file storing one level set's progress. The file
// is named after a hash of the level set's key, so different files never
// collide and paths with odd characters are safe.
func progressFile(key string) (string, error) {
	dir, err := progressDir()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(dir, hex.EncodeToString(sum[:])+".json"), nil
}

// loadProgress reads the progress of a level set; a missing or broken file
// simply means no progress yet.
func loadProgress(key string) *progress {
	p := &progress{Path: key, Best: map[string]int{}}
	file, err := progressFile(key)
	if err != nil {
		return p
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return p
	}
	var stored progress
	if json.Unmarshal(data, &stored) != nil {
		return p
	}
	if stored.Best == nil {
		stored.Best = map[string]int{}
	}
	return &stored
}

// best returns the best (fewest) moves recorded for a level, 0 when the
// level was never solved.
func (p *progress) best(level int) int {
	return p.Best[strconv.Itoa(level)]
}

// record stores a solved level's result when it is a new best, and reports
// whether the stored progress changed.
func (p *progress) record(level, moves int) bool {
	if p.Best == nil {
		p.Best = map[string]int{}
	}
	key := strconv.Itoa(level)
	if old, ok := p.Best[key]; ok && old <= moves {
		return false
	}
	p.Best[key] = moves
	return true
}

// save writes the progress to its file, creating the directory when needed.
func (p *progress) save(key string) error {
	file, err := progressFile(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}
