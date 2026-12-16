// Package progress keeps what the player solved, between sessions: one JSON
// file per level set under $XDG_DATA_HOME/qwenban (default
// ~/.local/share/qwenban), holding each solved level's best result (fewest
// moves, then fewest pushes). A missing or unreadable file simply means
// "nothing solved yet"; a set the store cannot write keeps playing without
// marks rather than failing.
package progress

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

// Result is a solved level's best run.
type Result struct {
	Moves  int
	Pushes int
}

// Better reports whether r beats the stored best.
func (r Result) Better(other Result) bool {
	if r.Moves != other.Moves {
		return r.Moves < other.Moves
	}
	return r.Pushes < other.Pushes
}

// Store is the progress directory.
type Store struct {
	Dir string
}

// Default is the store under $XDG_DATA_HOME/qwenban, or
// ~/.local/share/qwenban when XDG_DATA_HOME is unset.
func Default() (*Store, error) {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, ".local", "share")
	}
	return &Store{Dir: filepath.Join(dir, "qwenban")}, nil
}

func (s *Store) path(setID string) string {
	return filepath.Join(s.Dir, setID+".json")
}

// Load returns the set's solved levels: level number → best result. A missing
// or corrupt file reads as empty; a nil store reads as empty too.
func (s *Store) Load(setID string) map[int]Result {
	out := map[int]Result{}
	if s == nil {
		return out
	}
	data, err := os.ReadFile(s.path(setID))
	if err != nil {
		return out
	}
	var raw map[string]Result
	if json.Unmarshal(data, &raw) != nil {
		return out
	}
	for k, v := range raw {
		n, err := strconv.Atoi(k)
		if err != nil || n < 1 {
			continue
		}
		out[n] = v
	}
	return out
}

// Record keeps the level's best result and writes the file back. It returns
// an error when the directory cannot be written; callers keep playing anyway.
func (s *Store) Record(setID string, level int, r Result) error {
	if s == nil {
		return nil
	}
	best := s.Load(setID)
	if cur, ok := best[level]; ok && !r.Better(cur) {
		return nil // already at least as good
	}
	best[level] = r
	raw := make(map[string]Result, len(best))
	for n, v := range best {
		raw[strconv.Itoa(n)] = v
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.path(setID), data, 0o644)
}

// Levels lists the set's solved level numbers, sorted.
func (s *Store) Levels(setID string) []int {
	best := s.Load(setID)
	out := make([]int, 0, len(best))
	for n := range best {
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}
