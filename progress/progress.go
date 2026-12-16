// Package progress keeps the best result of every solved level, in one
// JSON file under $XDG_DATA_HOME/qwenban (default ~/.local/share/
// qwenban), per level source: the built-in levels and every level file
// by its absolute path.
package progress

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Key names the progress of one level source: "builtin" for the built-
// in levels, the absolute path for a level file.
func Key(path string) string {
	if path == "" {
		return "builtin"
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

// Best is the best result of one level: the fewest moves, and the
// pushes they took.
type Best struct {
	Moves  int `json:"moves"`
	Pushes int `json:"pushes"`
}

// Store holds every best result. Saving is best effort: a store that
// cannot be read starts empty and a store that cannot be written keeps
// working.
type Store struct {
	path string
	data map[string]map[int]Best
}

// Open reads the store from $XDG_DATA_HOME/qwenban/progress.json
// (default ~/.local/share/qwenban/progress.json); a missing or broken
// file starts empty.
func Open() *Store {
	s := &Store{data: map[string]map[int]Best{}}
	dir, err := dir()
	if err != nil {
		return s
	}
	s.path = filepath.Join(dir, "progress.json")
	b, err := os.ReadFile(s.path)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(b, &s.data); err != nil || s.data == nil {
		s.data = map[string]map[int]Best{}
	}
	return s
}

// Best returns the best result of level n of source key, and whether
// it is solved at all.
func (s *Store) Best(key string, level int) (Best, bool) {
	b, ok := s.data[key][level]
	return b, ok
}

// Record keeps the best result of level n of source key: fewest moves
// wins, and the store is saved back.
func (s *Store) Record(key string, level, moves, pushes int) {
	if old, ok := s.data[key][level]; ok && old.Moves <= moves {
		return
	}
	if s.data[key] == nil {
		s.data[key] = map[int]Best{}
	}
	s.data[key][level] = Best{Moves: moves, Pushes: pushes}
	s.save()
}

// save writes the store back; errors are ignored (best effort).
func (s *Store) save() {
	if s.path == "" {
		return
	}
	b, err := json.Marshal(s.data)
	if err != nil {
		return
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	os.WriteFile(s.path, b, 0o644)
}

// dir is $XDG_DATA_HOME/qwenban, or ~/.local/share/qwenban.
func dir() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "qwenban"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "qwenban"), nil
}
