// Package progress keeps the best result per level between sessions:
// the data lives in $XDG_DATA_HOME/qwenban (default
// ~/.local/share/qwenban), one JSON file per level source (the built-in
// set or one level file).
package progress

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Best is one recorded result for a level.
type Best struct {
	Moves  int `json:"moves"`
	Pushes int `json:"pushes"`
}

// Store is the best-result table of one level source.
type Store struct {
	path string
	best map[int]Best
}

type fileFormat struct {
	Source string       `json:"source,omitempty"`
	Best   map[int]Best `json:"best"`
}

// Dir returns the data directory: $XDG_DATA_HOME/qwenban when the
// variable is set, ~/.local/share/qwenban otherwise.
func Dir() (string, error) {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "qwenban"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "qwenban"), nil
}

// KeyForFile returns the store name for a level file: its base name
// (sanitised) plus a short hash of its absolute path, so two files with
// the same name in different directories keep separate progress.
func KeyForFile(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(abs))
	base := filepath.Base(abs)
	var safe strings.Builder
	for i := 0; i < len(base); i++ {
		c := base[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '-' {
			safe.WriteByte(c)
		} else {
			safe.WriteByte('_')
		}
	}
	name := safe.String()
	if name == "" || name == "." || name == ".." {
		name = "levels"
	}
	return name + "-" + hex.EncodeToString(sum[:])[:8], nil
}

// Open loads the store for key from Dir, creating the directory when
// needed; a store that does not exist yet opens empty.
func Open(key string) (*Store, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, key+".json"), best: map[int]Best{}}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	var f fileFormat
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.Best != nil {
		s.best = f.Best
	}
	return s, nil
}

// Path returns the store's file.
func (s *Store) Path() string { return s.path }

// Best returns the best result recorded for level n (1-based).
func (s *Store) Best(n int) (Best, bool) {
	b, ok := s.best[n]
	return b, ok
}

// Record notes a result for level n and returns true when it is a new
// best: fewer moves, or the same moves and fewer pushes.
func (s *Store) Record(n int, b Best) bool {
	old, ok := s.best[n]
	if ok && (old.Moves < b.Moves || (old.Moves == b.Moves && old.Pushes <= b.Pushes)) {
		return false
	}
	s.best[n] = b
	return true
}

// Save writes the store to its file (temp file plus rename, so a crash
// never leaves half a file).
func (s *Store) Save() error {
	data, err := json.Marshal(fileFormat{Best: s.best})
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
