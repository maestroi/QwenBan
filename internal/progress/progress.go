// Package progress keeps the best result per solved level, per level
// file, in $XDG_DATA_HOME/qwenban (default ~/.local/share/qwenban): one
// small JSON file per set, level number to fewest moves.
package progress

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Store is the progress of one machine: the data directory and what has
// been read and written so far.
type Store struct {
	dir    string
	loaded map[string]map[int]int // set label -> level -> best moves
	dirty  map[string]bool
}

// Dir returns the progress directory: $XDG_DATA_HOME/qwenban, or
// ~/.local/share/qwenban when XDG_DATA_HOME is unset.
func Dir() string {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "qwenban")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "qwenban")
}

// Load reads the store for a data directory; a missing or unreadable
// file simply starts that set empty (progress must never break play).
func Load(dir string) *Store {
	s := &Store{dir: dir, loaded: map[string]map[int]int{}, dirty: map[string]bool{}}
	return s
}

// Best returns the best move counts per solved level of one set
// (label: the built-in set, or a level file's base name).
func (s *Store) Best(set string) map[int]int {
	if m, ok := s.loaded[set]; ok {
		return m
	}
	m := map[int]int{}
	if s.dir != "" {
		if data, err := os.ReadFile(s.path(set)); err == nil {
			var raw map[string]int
			if json.Unmarshal(data, &raw) == nil {
				for k, v := range raw {
					if n, err := strconv.Atoi(k); err == nil {
						m[n] = v
					}
				}
			}
		}
	}
	s.loaded[set] = m
	return m
}

// Record keeps the better of the stored and the given result for one
// level, and marks the set dirty until Save.
func (s *Store) Record(set string, level, moves int) {
	m := s.Best(set)
	if old, ok := m[level]; !ok || moves < old {
		m[level] = moves
		s.dirty[set] = true
	}
}

// Save writes every set touched since the last Save; errors are
// dropped: losing progress is better than breaking the game.
func (s *Store) Save() {
	if s.dir == "" {
		return
	}
	os.MkdirAll(s.dir, 0o755)
	for set := range s.dirty {
		m := s.loaded[set]
		raw := make(map[string]int, len(m))
		for level, moves := range m {
			raw[strconv.Itoa(level)] = moves
		}
		data, err := json.Marshal(raw)
		if err != nil {
			continue
		}
		os.WriteFile(s.path(set), data, 0o644)
		delete(s.dirty, set)
	}
}

// path is the file one set's progress lives in: the set label with
// anything outside [A-Za-z0-9._-] replaced, so file names cannot escape
// the directory.
func (s *Store) path(set string) string {
	var b strings.Builder
	for _, r := range set {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return filepath.Join(s.dir, b.String())
}
