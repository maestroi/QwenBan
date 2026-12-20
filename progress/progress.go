// Package progress keeps what a player has solved, between sessions: the
// best result per level of one level file (or of the built-in levels), saved
// as JSON in $XDG_DATA_HOME/qwenban/ (default ~/.local/share/qwenban/), one
// file per level file.
package progress

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Dir returns the data directory: $XDG_DATA_HOME/qwenban, or
// ~/.local/share/qwenban when XDG_DATA_HOME is unset.
func Dir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("no data home: %w", err)
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "qwenban"), nil
}

// Best is one level's best result: moves and pushes.
type Best struct {
	Moves  int
	Pushes int
}

// Store is one level file's progress: level number (1-based) to best result.
type Store struct {
	path string
	best map[int]Best
}

// Open loads the progress file for a level file (name is its path) or for
// the built-in levels (name "builtin"). A missing or unreadable file starts
// empty; the file is written back only by Record.
func Open(name string) (*Store, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	s := &Store{best: map[int]Best{}}
	if name == "builtin" {
		s.path = filepath.Join(dir, "builtin.json")
	} else {
		abs, err := filepath.Abs(name)
		if err != nil {
			abs = name
		}
		sum := sha256.Sum256([]byte(abs))
		s.path = filepath.Join(dir, fileName(name)+"-"+hex.EncodeToString(sum[:])[:8]+".json")
	}
	b, err := os.ReadFile(s.path)
	if err != nil {
		return s, nil // no file yet: empty progress
	}
	var raw map[string]Best
	if json.Unmarshal(b, &raw) == nil {
		for k, v := range raw {
			var n int
			if _, err := fmt.Sscanf(k, "%d", &n); err == nil && n >= 1 {
				s.best[n] = v
			}
		}
	}
	return s, nil
}

// fileName makes a level file's base name safe as a file name.
func fileName(name string) string {
	base := filepath.Base(name)
	var sb strings.Builder
	for _, ch := range base {
		switch {
		case ch >= 'a' && ch <= 'z', ch >= 'A' && ch <= 'Z', ch >= '0' && ch <= '9':
			sb.WriteRune(ch)
		case ch == '.' || ch == '-' || ch == '_':
			sb.WriteRune(ch)
		default:
			sb.WriteRune('_')
		}
	}
	if sb.Len() == 0 {
		return "level"
	}
	return sb.String()
}

// Best returns the best result for level n (1-based) and whether one exists.
func (s *Store) Best(n int) (Best, bool) {
	b, ok := s.best[n]
	return b, ok
}

// Record saves level n's result when it is a new best (fewest moves); it
// reports whether anything was saved. Save failures are reported, not hidden:
// the caller decides whether the game may continue without progress.
func (s *Store) Record(n, moves, pushes int) (bool, error) {
	if old, ok := s.best[n]; ok && old.Moves <= moves {
		return false, nil
	}
	s.best[n] = Best{Moves: moves, Pushes: pushes}
	raw := make(map[string]Best, len(s.best))
	for k, v := range s.best {
		raw[fmt.Sprint(k)] = v
	}
	b, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return false, err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return false, err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return false, err
	}
	return true, nil
}
