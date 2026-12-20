// Package progress keeps best results (fewest moves) per level,
// persisted as JSON under $XDG_DATA_HOME/qwenban/ (default
// ~/.local/share/qwenban/), one file per level source. The source
// key is "builtin" for the built-in levels or the absolute path of
// a custom level file, so different files keep separate progress.
package progress

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
)

// Store holds best move counts for one source.
type Store struct {
	dir  string
	file string
	best map[int]int // level number (1-based) -> fewest moves
}

// Dir returns the progress directory for this environment.
func Dir() string {
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "qwenban")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".local", "share", "qwenban")
	}
	return filepath.Join(home, ".local", "share", "qwenban")
}

// Open loads (or starts empty) the store for a source key. A
// missing or corrupt store file is not an error: progress simply
// starts empty.
func Open(source string) *Store {
	sum := sha256.Sum256([]byte(source))
	name := hex.EncodeToString(sum[:]) + ".json"
	s := &Store{dir: Dir(), file: filepath.Join(Dir(), name), best: map[int]int{}}
	if data, err := os.ReadFile(s.file); err == nil {
		var raw map[string]int
		if json.Unmarshal(data, &raw) == nil {
			for k, v := range raw {
				if n, err := strconv.Atoi(k); err == nil && v > 0 {
					s.best[n] = v
				}
			}
		}
	}
	return s
}

// Best returns the recorded best (fewest) moves for a level.
func (s *Store) Best(level int) (int, bool) {
	v, ok := s.best[level]
	return v, ok
}

// Record stores moves for a level if it is better than the
// recorded best, persisting immediately.
func (s *Store) Record(level, moves int) {
	if moves < 0 {
		return
	}
	if cur, ok := s.best[level]; ok && moves >= cur {
		return
	}
	s.best[level] = moves
	s.save()
}

// save writes the store atomically (temp file + rename).
func (s *Store) save() {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return
	}
	raw := make(map[string]int, len(s.best))
	for k, v := range s.best {
		raw[strconv.Itoa(k)] = v
	}
	data, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return
	}
	tmp := s.file + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.file)
}
