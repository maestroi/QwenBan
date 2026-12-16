// Package levelset reads standard Sokoban level files (.xsb, .sok, .txt — any
// file given to `qwenban play` or `qwenban solve`) into a set of levels, and
// describes the built-in set the same way. A level file holds one or more
// levels as rows of `#` wall, `@` player, `+` player on goal, `$` box, `*` box
// on goal, `.` goal and space floor; levels are separated by blank lines or by
// lines that are not board rows (titles, `;` comments). Rows may differ in
// length (they are padded to the level's widest row); a level must be closed
// by walls so the player cannot reach its border, and its number of boxes and
// goals must match. Errors name the file and the level.
package levelset

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"qwenban/internal/levels"
	"qwenban/internal/sokoban"
)

// Set is a group of playable levels with a title and a stable identity for
// progress: the built-in set, or one level file.
type Set struct {
	Name   string   // title shown in the level list
	ID     string   // progress store id (stable per level file)
	Levels []string // each level's rows, joined by "\n"
}

// boardChar reports whether ch is one of the standard board characters.
func boardChar(ch byte) bool {
	return strings.IndexByte("#@$*.+ ", ch) >= 0
}

// Parse splits level-file data into levels and validates every one. name is
// the file's name, used in errors. Rows are padded to each level's widest row;
// a level that is not closed by walls, whose boxes and goals differ in number,
// or that the engine cannot parse, is an error naming file and level.
func Parse(data, name string) (*Set, error) {
	var cur []string
	var rowsList [][]string
	flush := func() {
		if len(cur) > 0 {
			rowsList = append(rowsList, cur)
			cur = nil
		}
	}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			flush() // blank line: level boundary
			continue
		}
		board := true
		for i := 0; i < len(line); i++ {
			if !boardChar(line[i]) {
				board = false
				break
			}
		}
		if !board {
			flush() // title, comment or anything else: level boundary
			continue
		}
		cur = append(cur, line)
	}
	flush()
	if len(rowsList) == 0 {
		return nil, fmt.Errorf("%s: no levels in file", name)
	}
	out := make([]string, 0, len(rowsList))
	for i, rows := range rowsList {
		w := 0
		for _, r := range rows {
			if len(r) > w {
				w = len(r)
			}
		}
		padded := make([]string, len(rows))
		for j, r := range rows {
			padded[j] = r + strings.Repeat(" ", w-len(r))
		}
		joined := strings.Join(padded, "\n")
		if err := validate(joined, name, i+1); err != nil {
			return nil, err
		}
		out = append(out, joined)
	}
	return &Set{Levels: out}, nil
}

// validate checks one level: the engine's own rules (standard characters,
// exactly one player, at least one box), equal numbers of boxes and goals, and
// closure by walls (the player's flood fill must not reach the level's border).
func validate(rows, name string, n int) error {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%s: level %d: %s", name, n, fmt.Sprintf(format, a...))
	}
	g, err := sokoban.NewLevel(rows)
	if err != nil {
		return bad("%s", err)
	}
	lines := strings.Split(rows, "\n")
	boxes, goals := 0, 0
	for _, r := range lines {
		for i := 0; i < len(r); i++ {
			switch r[i] {
			case '$', '*':
				boxes++
			case '.':
				goals++
			}
		}
	}
	if boxes != goals {
		return bad("%d boxes, %d goals", boxes, goals)
	}
	// Closed by walls: flood from the player over non-wall squares; touching
	// the rectangle's border means the level is open.
	bd := g.Board()
	start := bd.Player.R*bd.W + bd.Player.C
	seen := make([]bool, bd.H*bd.W)
	queue := []int{start}
	seen[start] = true
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		r, c := i/bd.W, i%bd.W
		if r == 0 || r == bd.H-1 || c == 0 || c == bd.W-1 {
			return bad("not closed by walls")
		}
		for _, j := range []int{i - bd.W, i + bd.W, i - 1, i + 1} {
			if j < 0 || j >= len(seen) || seen[j] || bd.Wall[j] {
				continue
			}
			seen[j] = true
			queue = append(queue, j)
		}
	}
	return nil
}

// LoadFile reads a level file and validates every level up front.
func LoadFile(path string) (*Set, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	set, err := Parse(string(data), filepath.Base(path))
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	sum := sha256.Sum256([]byte(abs))
	set.Name = filepath.Base(path)
	set.ID = "file-" + hex.EncodeToString(sum[:])[:16]
	return set, nil
}

// Builtin is the set the game ships with: the 100 embedded Boxoban puzzles.
func Builtin() *Set {
	return &Set{
		Name:   "Boxoban levels 1-100",
		ID:     "builtin",
		Levels: levels.All(),
	}
}
