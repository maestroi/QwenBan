package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// bestResult is a level's best solved result: the fewest moves, with the
// pushes they took.
type bestResult struct {
	Moves  int `json:"moves"`
	Pushes int `json:"pushes"`
}

// progressStore keeps a level source's best results between sessions: one
// JSON file per level file in $XDG_DATA_HOME/qwenban (default
// ~/.local/share/qwenban), the embedded levels under "builtin".
type progressStore struct {
	dir    string
	file   string // the data file for this source; "" when unusable
	levels map[string]bestResult
	dirty  bool
}

// dataDir returns $XDG_DATA_HOME/qwenban, or the default
// ~/.local/share/qwenban.
func dataDir() (string, error) {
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

// openProgress loads the store for a level source: key "builtin" for the
// embedded levels, else the level file's path. A store that cannot be
// read starts empty; the game keeps working, progress just is not kept.
func openProgress(key string) *progressStore {
	s := &progressStore{levels: map[string]bestResult{}}
	dir, err := dataDir()
	if err != nil {
		return s
	}
	s.dir = dir
	s.file = filepath.Join(dir, progressFileName(key)+".json")
	if data, err := os.ReadFile(s.file); err == nil {
		_ = json.Unmarshal(data, &s.levels)
	}
	return s
}

// progressFileName names the store's data file: the file's base name with
// unsafe characters replaced, plus a hash of its absolute path so two
// files of the same name stay apart.
func progressFileName(key string) string {
	if key == "builtin" {
		return "builtin"
	}
	abs, err := filepath.Abs(key)
	if err != nil {
		abs = key
	}
	sum := sha256.Sum256([]byte(abs))
	var sb strings.Builder
	for i := 0; i < len(abs); i++ {
		c := abs[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
			c == '.' || c == '_' || c == '-' {
			sb.WriteByte(c)
		} else {
			sb.WriteByte('-')
		}
	}
	return sb.String() + "-" + hex.EncodeToString(sum[:])[:8]
}

// Best returns the level's best result, if it has one.
func (s *progressStore) Best(level int) (bestResult, bool) {
	r, ok := s.levels[strconv.Itoa(level)]
	return r, ok
}

// Record notes a solved level's result, keeping the best (fewest moves).
func (s *progressStore) Record(level int, r bestResult) {
	key := strconv.Itoa(level)
	if old, ok := s.levels[key]; ok && old.Moves <= r.Moves {
		return
	}
	s.levels[key] = r
	s.dirty = true
}

// Save writes the store when it changed, creating the directory; the write
// goes through a temp file and a rename, so a crash never leaves half a
// store behind.
func (s *progressStore) Save() {
	if !s.dirty || s.file == "" {
		return
	}
	data, err := json.MarshalIndent(s.levels, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return
	}
	tmp := s.file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.file)
	s.dirty = false
}
