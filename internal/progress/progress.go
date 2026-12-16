// Package progress keeps each solved level's best result between sessions:
// one JSON file per level source under $XDG_DATA_HOME/qwenban/ (default
// ~/.local/share/qwenban/). The store is best effort: when the data
// directory cannot be reached it simply holds no marks, and the game keeps
// playing.
package progress

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// Store is the best-moves table of one level source (the built-in levels or
// one level file).
type Store struct {
	path  string
	best  map[int]int // level number → best (fewest) moves
	dirty bool
	ok    bool // false when the store is unusable: no marks, no crash
}

// DataDir returns the directory progress lives in:
// $XDG_DATA_HOME/qwenban/, or ~/.local/share/qwenban/ by default.
func DataDir() (string, error) {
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

// Open loads the store of the source key ("builtin" or an absolute file
// path). A missing or unreadable file simply starts empty.
func Open(key string) *Store {
	s := &Store{best: map[int]int{}, ok: true}
	dir, err := DataDir()
	if err != nil {
		s.ok = false
		return s
	}
	sum := sha256.Sum256([]byte(key))
	s.path = filepath.Join(dir, fmt.Sprintf("%x", sum)[:32]+".json")
	data, err := os.ReadFile(s.path)
	if err == nil {
		var m map[string]int
		if json.Unmarshal(data, &m) == nil {
			for k, v := range m {
				if n, e := strconv.Atoi(k); e == nil {
					s.best[n] = v
				}
			}
		}
	}
	return s
}

// Best returns the best (fewest) moves recorded for the level, if any.
func (s *Store) Best(level int) (int, bool) {
	v, ok := s.best[level]
	return v, ok
}

// Record notes a solve of the level with the given moves, keeping the best.
func (s *Store) Record(level, moves int) {
	if cur, ok := s.best[level]; !ok || moves < cur {
		s.best[level] = moves
		s.dirty = true
	}
}

// Save writes the store when it changed. Errors are the caller's to ignore:
// progress is best effort.
func (s *Store) Save() error {
	if !s.ok || !s.dirty {
		return nil
	}
	m := make(map[string]int, len(s.best))
	for k, v := range s.best {
		m[strconv.Itoa(k)] = v
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}
